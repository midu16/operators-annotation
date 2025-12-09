package index

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/midu16/prega/annotate-operators/internal/validator"
	"github.com/midu16/prega/annotate-operators/pkg/types"
)

const (
	AnnotationKey   = "operators.openshift.io/prega"
	AnnotationValue = "true"
	CSVMetadataType = "olm.csv.metadata"
)

// Processor handles index file processing
type Processor struct {
	indexPath  string
	backupPath string
	stats      *types.Statistics
}

// NewProcessor creates a new index processor
func NewProcessor(indexPath string) *Processor {
	timestamp := time.Now().Format("20060102-150405")
	backupPath := fmt.Sprintf("%s.backup-%s", indexPath, timestamp)
	
	return &Processor{
		indexPath:  indexPath,
		backupPath: backupPath,
		stats:      types.NewStatistics(),
	}
}

// ValidateFile checks if the index file exists and is readable
func (p *Processor) ValidateFile() error {
	info, err := os.Stat(p.indexPath)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("file not found: %s", p.indexPath)
		}
		return fmt.Errorf("cannot access file: %w", err)
	}
	
	if info.IsDir() {
		return fmt.Errorf("path is a directory, not a file: %s", p.indexPath)
	}
	
	// Try to open the file
	file, err := os.Open(p.indexPath)
	if err != nil {
		return fmt.Errorf("file not readable: %w", err)
	}
	defer file.Close()
	
	return nil
}

// CreateBackup creates a backup of the index file
func (p *Processor) CreateBackup() error {
	source, err := os.Open(p.indexPath)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer source.Close()
	
	destination, err := os.Create(p.backupPath)
	if err != nil {
		return fmt.Errorf("failed to create backup file: %w", err)
	}
	defer destination.Close()
	
	_, err = io.Copy(destination, source)
	if err != nil {
		return fmt.Errorf("failed to copy file: %w", err)
	}
	
	return nil
}

// GetBackupPath returns the backup file path
func (p *Processor) GetBackupPath() string {
	return p.backupPath
}

// readJSONObjects reads JSON objects from a file (handles both NDJSON and pretty-printed JSON)
func readJSONObjects(file *os.File, callback func([]byte) error) error {
	scanner := bufio.NewScanner(file)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 10*1024*1024)
	
	var jsonBuffer []byte
	objectDepth := 0
	
	for scanner.Scan() {
		line := scanner.Bytes()
		
		// Count braces to track object boundaries
		for _, b := range line {
			jsonBuffer = append(jsonBuffer, b)
			if b == '{' {
				objectDepth++
			} else if b == '}' {
				objectDepth--
				
				// Complete object found
				if objectDepth == 0 && len(jsonBuffer) > 0 {
					// Process the complete JSON object
					if err := callback(jsonBuffer); err != nil {
						return err
					}
					// Reset buffer for next object
					jsonBuffer = jsonBuffer[:0]
				}
			}
		}
		
		// Add newline for multi-line objects (preserve formatting)
		if objectDepth > 0 {
			jsonBuffer = append(jsonBuffer, '\n')
		}
	}
	
	return scanner.Err()
}

// AnalyzeIndex scans the index and collects statistics
func (p *Processor) AnalyzeIndex() error {
	file, err := os.Open(p.indexPath)
	if err != nil {
		return fmt.Errorf("failed to open index: %w", err)
	}
	defer file.Close()
	
	return readJSONObjects(file, func(objBytes []byte) error {
		var obj types.IndexObject
		if err := json.Unmarshal(objBytes, &obj); err != nil {
			return fmt.Errorf("invalid JSON object: %w", err)
		}
		
		switch obj.Schema {
		case types.SchemaPackage:
			if _, exists := p.stats.Packages[obj.Name]; !exists {
				p.stats.Packages[obj.Name] = &types.PackageInfo{
					Name:        obj.Name,
					BundleCount: 0,
					BundleNames: []string{},
				}
			}
			p.stats.TotalPackages++
			
		case types.SchemaChannel:
			// Extract package name from channel object
			if obj.Package != "" {
				if _, exists := p.stats.Packages[obj.Package]; !exists {
					p.stats.Packages[obj.Package] = &types.PackageInfo{
						Name:        obj.Package,
						BundleCount: 0,
						BundleNames: []string{},
					}
					p.stats.TotalPackages++
				}
			}
			
		case types.SchemaBundle:
			if pkg, exists := p.stats.Packages[obj.Package]; exists {
				pkg.BundleCount++
				pkg.BundleNames = append(pkg.BundleNames, obj.Name)
			} else {
				// Package not seen yet, create entry
				p.stats.Packages[obj.Package] = &types.PackageInfo{
					Name:        obj.Package,
					BundleCount: 1,
					BundleNames: []string{obj.Name},
				}
			}
			p.stats.TotalBundles++
		}
		
		return nil
	})
}

// IsAlreadyAnnotated checks if a package already has the annotation
func (p *Processor) IsAlreadyAnnotated(packageName string) (bool, error) {
	file, err := os.Open(p.indexPath)
	if err != nil {
		return false, fmt.Errorf("failed to open index: %w", err)
	}
	defer file.Close()
	
	found := false
	err = readJSONObjects(file, func(objBytes []byte) error {
		var obj types.IndexObject
		if err := json.Unmarshal(objBytes, &obj); err != nil {
			return nil // Skip invalid objects
		}
		
		if obj.Schema == types.SchemaBundle && obj.Package == packageName {
			// Check properties for annotation
			for _, prop := range obj.Properties {
				if prop.Type == CSVMetadataType {
					// Try to extract annotations
					if metadata, ok := prop.Value.(map[string]interface{}); ok {
						if annotations, ok := metadata["annotations"].(map[string]interface{}); ok {
							if val, exists := annotations[AnnotationKey]; exists && val == AnnotationValue {
								found = true
								return fmt.Errorf("stop") // Use error to break early
							}
						}
					}
				}
			}
		}
		return nil
	})
	
	if err != nil && err.Error() == "stop" {
		return true, nil
	}
	
	return found, err
}

// AnnotatePackage adds annotation to all bundles of a package
func (p *Processor) AnnotatePackage(packageName string) error {
	// Check if package exists
	pkgInfo, exists := p.stats.Packages[packageName]
	if !exists {
		pkgInfo = &types.PackageInfo{
			Name:   packageName,
			Status: types.StatusNotFound,
		}
		p.stats.Packages[packageName] = pkgInfo
		p.stats.SkippedCount++
		return fmt.Errorf("package not found: %s", packageName)
	}
	
	// Check if already annotated
	alreadyAnnotated, err := p.IsAlreadyAnnotated(packageName)
	if err != nil {
		return fmt.Errorf("failed to check annotation status: %w", err)
	}
	
	if alreadyAnnotated {
		pkgInfo.Status = types.StatusAlreadyAnnotated
		p.stats.AlreadyAnnotatedCount++
		return nil
	}
	
	// Check if package has bundles
	if pkgInfo.BundleCount == 0 {
		pkgInfo.Status = types.StatusNoBundles
		p.stats.SkippedCount++
		return fmt.Errorf("no bundles found for package: %s", packageName)
	}
	
	// Process the file and add annotations
	tempFile, err := os.CreateTemp(filepath.Dir(p.indexPath), "annotate-*.json")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	tempPath := tempFile.Name()
	defer os.Remove(tempPath)
	
	sourceFile, err := os.Open(p.indexPath)
	if err != nil {
		tempFile.Close()
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer sourceFile.Close()
	
	writer := bufio.NewWriter(tempFile)
	defer writer.Flush()
	
	annotatedBundles := 0
	firstObject := true
	
	err = readJSONObjects(sourceFile, func(objBytes []byte) error {
		var obj map[string]interface{}
		if err := json.Unmarshal(objBytes, &obj); err != nil {
			// Write original bytes if we can't parse
			writer.Write(objBytes)
			writer.WriteByte('\n')
			return nil
		}
		
		// Check if this is a bundle for our package
		schema, _ := obj["schema"].(string)
		pkg, _ := obj["package"].(string)
		
		if schema == string(types.SchemaBundle) && pkg == packageName {
			// Add annotation
			if props, ok := obj["properties"].([]interface{}); ok {
				for i, prop := range props {
					if propMap, ok := prop.(map[string]interface{}); ok {
						if propMap["type"] == CSVMetadataType {
							if value, ok := propMap["value"].(map[string]interface{}); ok {
								if annotations, ok := value["annotations"].(map[string]interface{}); ok {
									annotations[AnnotationKey] = AnnotationValue
								} else {
									// Create annotations if they don't exist
									value["annotations"] = map[string]interface{}{
										AnnotationKey: AnnotationValue,
									}
								}
								propMap["value"] = value
								props[i] = propMap
							}
						}
					}
				}
				obj["properties"] = props
			}
			annotatedBundles++
		}
		
		// Write the (possibly modified) object with pretty-print to match input format
		output, err := json.MarshalIndent(obj, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal object: %w", err)
		}
		
		if !firstObject {
			writer.WriteByte('\n')
		}
		firstObject = false
		
		writer.Write(output)
		writer.WriteByte('\n')
		
		return nil
	})
	
	if err != nil {
		tempFile.Close()
		return fmt.Errorf("error processing file: %w", err)
	}
	
	writer.Flush()
	tempFile.Close()
	
	// Validate the temp file using the validator package
	if err := validator.ValidateJSONFile(tempPath); err != nil {
		return fmt.Errorf("validation failed after annotation: %w", err)
	}
	
	// Replace original with temp file
	if err := os.Rename(tempPath, p.indexPath); err != nil {
		return fmt.Errorf("failed to replace original file: %w", err)
	}
	
	pkgInfo.Status = types.StatusAnnotated
	p.stats.AnnotatedCount++
	
	return nil
}

// GetStatistics returns the current statistics
func (p *Processor) GetStatistics() *types.Statistics {
	return p.stats
}

// GetAllPackages returns a list of all package names
func (p *Processor) GetAllPackages() []string {
	packages := make([]string, 0, len(p.stats.Packages))
	for name := range p.stats.Packages {
		packages = append(packages, name)
	}
	return packages
}

// RestoreBackup restores the index from backup
func (p *Processor) RestoreBackup() error {
	return os.Rename(p.backupPath, p.indexPath)
}

