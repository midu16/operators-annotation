package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/midu16/prega/annotate-operators/internal/config"
	"github.com/midu16/prega/annotate-operators/internal/validator"
	"github.com/midu16/prega/annotate-operators/pkg/index"
	"github.com/midu16/prega/annotate-operators/pkg/reporter"
	"github.com/spf13/cobra"
)

const version = "1.0.0"

func main() {
	cfg := config.NewConfig()
	cfg.Version = version

	var rootCmd = &cobra.Command{
		Use:     "annotate [index-file] [operators...]",
		Short:   "Add PreGA annotations to operators in an OLM index.json file",
		Long:    getLongDescription(),
		Example: getExamples(),
		Args:    cobra.MinimumNArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runAnnotate(cfg, args)
		},
	}

	rootCmd.Flags().BoolVarP(&cfg.Interactive, "interactive", "i", false, "Interactive mode for operator selection")
	rootCmd.Flags().StringVarP(&cfg.IndexFile, "file", "f", cfg.IndexFile, "Path to the index.json file")

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func runAnnotate(cfg *config.Config, args []string) error {
	// Print banner
	reporter.PrintBanner(cfg.Version)

	// Parse arguments
	// If --file flag was used, all args are operator names
	// If --file flag was NOT used, first arg is file path, rest are operators
	cmd := os.Args[0]
	usedFileFlag := false
	for i, arg := range os.Args {
		if arg == "-f" || arg == "--file" {
			usedFileFlag = true
			break
		}
		// Check if it's in the format --file=value
		if strings.HasPrefix(arg, "-f=") || strings.HasPrefix(arg, "--file=") {
			usedFileFlag = true
			break
		}
		_ = i
	}
	
	if usedFileFlag {
		// All args are operator names
		cfg.Operators = args
	} else {
		// First arg might be file path, rest are operators
		if len(args) > 0 && args[0] != "" {
			cfg.IndexFile = args[0]
		}
		if len(args) > 1 {
			cfg.Operators = args[1:]
		}
	}
	
	_ = cmd

	// Validate file
	reporter.LogStep("Validating input file...")
	if err := validator.ValidateFile(cfg.IndexFile); err != nil {
		reporter.LogError(err.Error())
		return fmt.Errorf("file validation failed: %w", err)
	}
	reporter.LogInfo(fmt.Sprintf("File exists and is readable: %s", cfg.IndexFile))

	// Validate JSON syntax
	reporter.LogInfo("Validating JSON syntax...")
	if err := validator.ValidateJSONFile(cfg.IndexFile); err != nil {
		reporter.LogError(fmt.Sprintf("Invalid JSON syntax: %v", err))
		return fmt.Errorf("JSON validation failed: %w", err)
	}
	reporter.LogSuccess("JSON syntax is valid")

	// Create processor
	processor := index.NewProcessor(cfg.IndexFile)

	// Create backup
	reporter.LogStep("Creating backup...")
	if err := processor.CreateBackup(); err != nil {
		reporter.LogError(fmt.Sprintf("Failed to create backup: %v", err))
		return err
	}
	reporter.LogSuccess(fmt.Sprintf("Backup created: %s", processor.GetBackupPath()))

	// Analyze index
	reporter.LogStep("Analyzing index...")
	if err := processor.AnalyzeIndex(); err != nil {
		reporter.LogError(fmt.Sprintf("Failed to analyze index: %v", err))
		return err
	}

	stats := processor.GetStatistics()
	reporter.LogSuccess(fmt.Sprintf("Found %d unique packages", stats.TotalPackages))
	reporter.LogSuccess(fmt.Sprintf("Total bundles across all packages: %d", stats.TotalBundles))

	// Interactive mode or command line args
	if len(cfg.Operators) == 0 && !cfg.Interactive {
		// Enter interactive mode if no operators specified
		cfg.Interactive = true
	}

	if cfg.Interactive {
		packages := processor.GetAllPackages()
		sort.Strings(packages)
		
		reporter.PrintPackageList(packages, stats.Packages)
		
		fmt.Println("Enter operator names to annotate (space-separated), or 'all' for all operators:")
		fmt.Println("Examples:")
		fmt.Println("  - Single: odf-operator")
		fmt.Println("  - Multiple: odf-operator local-storage-operator cluster-logging")
		fmt.Println("  - All: all")
		fmt.Println()
		
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("Operators to annotate: ")
		input, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("failed to read input: %w", err)
		}
		
		input = strings.TrimSpace(input)
		if input == "" {
			reporter.LogWarning("No operators selected, exiting")
			return nil
		}
		
		if input == "all" {
			cfg.Operators = packages
			reporter.LogInfo(fmt.Sprintf("Selected all %d operators", len(cfg.Operators)))
		} else {
			cfg.Operators = strings.Fields(input)
			reporter.LogInfo(fmt.Sprintf("Selected %d operator(s)", len(cfg.Operators)))
		}
	}

	// Process operators
	reporter.LogStep(fmt.Sprintf("Processing %d operator(s)...", len(cfg.Operators)))
	fmt.Println()

	for i, operatorName := range cfg.Operators {
		reporter.PrintProgress(i+1, len(cfg.Operators), operatorName)
		
		pkgInfo, exists := stats.Packages[operatorName]
		if exists && pkgInfo.BundleCount > 0 {
			reporter.LogInfo(fmt.Sprintf("Found %d bundle(s) for %s", pkgInfo.BundleCount, operatorName))
		}
		
		if err := processor.AnnotatePackage(operatorName); err != nil {
			reporter.LogWarning(err.Error())
			continue
		}
		
		// Check status after annotation
		if pkgInfo != nil {
			switch pkgInfo.Status {
			case "ANNOTATED":
				reporter.LogSuccess(fmt.Sprintf("Successfully annotated package: %s", operatorName))
			case "ALREADY_ANNOTATED":
				reporter.LogInfo(fmt.Sprintf("Package already annotated: %s", operatorName))
			}
		}
	}

	// Validate final JSON
	reporter.LogStep("Validating final JSON...")
	if err := validator.ValidateJSONFile(cfg.IndexFile); err != nil {
		reporter.LogError("Final JSON validation failed!")
		reporter.LogInfo("Restoring from backup...")
		if restoreErr := processor.RestoreBackup(); restoreErr != nil {
			reporter.LogError(fmt.Sprintf("Failed to restore backup: %v", restoreErr))
			return fmt.Errorf("validation failed and restore failed: %w", restoreErr)
		}
		return fmt.Errorf("JSON validation failed: %w", err)
	}
	reporter.LogSuccess("Final JSON validation passed")

	// Print summary
	rep := reporter.NewReporter(stats, cfg.IndexFile, processor.GetBackupPath())
	if err := rep.PrintSummary(); err != nil {
		return err
	}

	return nil
}

func getLongDescription() string {
	return `Operator Index Annotation Tool

Add PreGA annotations to specific operators in an OLM index.json file.

The tool adds the following annotation to matching operators:
  "operators.openshift.io/prega": "true"

Features:
  ✓ Validates JSON syntax before and after processing
  ✓ Creates backup of original file
  ✓ Tracks and reports all changes
  ✓ Comprehensive error handling
  ✓ Detailed summary report
  ✓ Skips already annotated operators
  ✓ Interactive and command-line modes`
}

func getExamples() string {
	return `  # Interactive mode (will prompt for operators)
  annotate

  # Annotate specific operators
  annotate custom-operator-index/index.json odf-operator local-storage-operator

  # Use default index file with specific operators
  annotate -f custom-operator-index/index.json odf-operator

  # Interactive mode with custom file
  annotate -i -f custom-operator-index/index.json`
}

