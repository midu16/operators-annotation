package types

// Schema represents the OLM object schema type
type Schema string

const (
	SchemaPackage Schema = "olm.package"
	SchemaChannel Schema = "olm.channel"
	SchemaBundle  Schema = "olm.bundle"
)

// IndexObject represents a generic OLM index object
type IndexObject struct {
	Schema     Schema                 `json:"schema"`
	Name       string                 `json:"name,omitempty"`
	Package    string                 `json:"package,omitempty"`
	Image      string                 `json:"image,omitempty"`
	Properties []Property             `json:"properties,omitempty"`
	Entries    []Entry                `json:"entries,omitempty"`
	RawData    map[string]interface{} `json:"-"`
}

// Property represents an OLM property
type Property struct {
	Type  string      `json:"type"`
	Value interface{} `json:"value"`
}

// Entry represents a channel entry
type Entry struct {
	Name      string `json:"name"`
	SkipRange string `json:"skipRange,omitempty"`
}

// CSVMetadata represents CSV metadata
type CSVMetadata struct {
	Annotations map[string]string `json:"annotations"`
}

// PackageInfo holds information about a package
type PackageInfo struct {
	Name         string
	BundleCount  int
	Status       Status
	BundleNames  []string
}

// Status represents the processing status of a package
type Status string

const (
	StatusAnnotated        Status = "ANNOTATED"
	StatusAlreadyAnnotated Status = "ALREADY_ANNOTATED"
	StatusNotFound         Status = "NOT_FOUND"
	StatusNoBundles        Status = "NO_BUNDLES"
	StatusProcessingError  Status = "PROCESSING_ERROR"
	StatusValidationError  Status = "VALIDATION_ERROR"
)

// Statistics holds processing statistics
type Statistics struct {
	TotalPackages         int
	TotalBundles          int
	AnnotatedCount        int
	SkippedCount          int
	AlreadyAnnotatedCount int
	ErrorCount            int
	Packages              map[string]*PackageInfo
}

// NewStatistics creates a new Statistics instance
func NewStatistics() *Statistics {
	return &Statistics{
		Packages: make(map[string]*PackageInfo),
	}
}

