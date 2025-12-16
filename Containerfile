# Containerfile for Operator Index Annotation Tool
# Multi-stage build for minimal image size
#
# Usage Examples:
# ---------------
# 1. Build the container:
#    podman build -t annotate-operators:latest -f Containerfile .
#
# 2. Run with mounted volumes (non-interactive):
#    podman run --rm \
#      -v /path/to/replacer-operator-index:/data/input:Z \
#      -v /path/to/output:/data/output:Z \
#      annotate-operators:latest \
#      -f /data/input/index.json odf-operator local-storage-operator
#
# 3. Copy output back to host (the tool modifies in-place, so output = modified input):
#    The index.json will be modified in-place at the mounted location
#
# 4. Run in interactive mode (requires -it):
#    podman run --rm -it \
#      -v /path/to/replacer-operator-index:/data/input:Z \
#      annotate-operators:latest \
#      -i -f /data/input/index.json

# ============================================
# Stage 1: Build the Go binary
# ============================================
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git make

# Set working directory
WORKDIR /app

# Copy go.mod and go.sum first for better layer caching
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the binary with optimizations for both amd64 and arm64
ARG VERSION=1.0.0
ARG GIT_COMMIT=unknown
ARG BUILD_TIME=unknown
ARG TARGETARCH=amd64

RUN CGO_ENABLED=0 GOOS=linux GOARCH=${TARGETARCH} go build \
    -ldflags="-w -s -X main.Version=${VERSION} -X main.GitCommit=${GIT_COMMIT} -X main.BuildTime=${BUILD_TIME}" \
    -o /app/bin/annotate \
    ./cmd/annotate/main.go

# ============================================
# Stage 2: Create minimal runtime image
# ============================================
FROM alpine:3.19

# Add labels for container metadata
LABEL maintainer="midu16" \
      description="Operator Index Annotation Tool - Adds PreGA annotations to OLM index.json files" \
      version="1.0.0" \
      org.opencontainers.image.source="https://github.com/midu16/prega" \
      org.opencontainers.image.title="Operator Index Annotation Tool"

# Install minimal runtime dependencies
RUN apk add --no-cache ca-certificates tzdata

# Create non-root user for security
RUN addgroup -S annotate && adduser -S annotate -G annotate

# Create directories for input/output with proper permissions
RUN mkdir -p /data/input /data/output && \
    chown -R annotate:annotate /data

# Set working directory
WORKDIR /data

# Copy the binary from builder stage
COPY --from=builder /app/bin/annotate /usr/local/bin/annotate

# Make binary executable
RUN chmod +x /usr/local/bin/annotate

# Switch to non-root user
USER annotate

# Volume mount points documentation:
# ----------------------------------
# /data/input  - Mount your index.json directory here (e.g., replacer-operator-index/)
#                The tool will modify index.json in-place
# /data/output - Optional: Mount if you want to copy results elsewhere
#                (Note: The tool modifies files in-place, backups are created in same dir)
VOLUME ["/data/input", "/data/output"]

# Entrypoint - the annotate binary
ENTRYPOINT ["/usr/local/bin/annotate"]

# Default command - expects the mounted index.json file
# Override with specific operators: podman run ... image odf-operator metallb-operator
CMD ["-f", "/data/input/index.json"]

