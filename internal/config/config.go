package config

// Config holds application configuration
type Config struct {
	IndexFile      string
	AnnotationKey  string
	AnnotationValue string
	Interactive    bool
	Operators      []string
	Version        string
}

// NewConfig creates a new configuration with defaults
func NewConfig() *Config {
	return &Config{
		IndexFile:       "custom-operator-index/index.json",
		AnnotationKey:   "operators.openshift.io/prega",
		AnnotationValue: "true",
		Interactive:     false,
		Operators:       []string{},
		Version:         "1.0.0",
	}
}

