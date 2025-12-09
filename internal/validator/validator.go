package validator

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
)

// ValidateJSONFile validates that a file contains valid NDJSON or multi-line JSON objects
func ValidateJSONFile(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()
	
	scanner := bufio.NewScanner(file)
	// Increase buffer size for large lines
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 10*1024*1024) // 10MB max token size
	
	var jsonBuffer []byte
	objectDepth := 0
	lineNum := 0
	
	for scanner.Scan() {
		lineNum++
		line := scanner.Bytes()
		
		// Skip empty lines when not inside an object
		if len(line) == 0 && objectDepth == 0 {
			continue
		}
		
		// Count braces to track object boundaries
		for _, b := range line {
			jsonBuffer = append(jsonBuffer, b)
			if b == '{' {
				objectDepth++
			} else if b == '}' {
				objectDepth--
				
				// Complete object found
				if objectDepth == 0 && len(jsonBuffer) > 0 {
					// Validate the complete JSON object
					var obj map[string]interface{}
					if err := json.Unmarshal(jsonBuffer, &obj); err != nil {
						return fmt.Errorf("invalid JSON at line %d: %w", lineNum, err)
					}
					// Reset buffer for next object
					jsonBuffer = jsonBuffer[:0]
				}
			}
		}
		
		// Add newline for multi-line objects
		if objectDepth > 0 {
			jsonBuffer = append(jsonBuffer, '\n')
		}
	}
	
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading file: %w", err)
	}
	
	// Check for unclosed objects
	if objectDepth != 0 {
		return fmt.Errorf("unclosed JSON object in file")
	}
	
	return nil
}

// ValidateFile checks if file exists and is readable
func ValidateFile(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("file not found: %s", path)
		}
		return fmt.Errorf("cannot access file: %w", err)
	}
	
	if info.IsDir() {
		return fmt.Errorf("path is a directory, not a file: %s", path)
	}
	
	// Try to open the file
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("file not readable: %w", err)
	}
	defer file.Close()
	
	return nil
}

