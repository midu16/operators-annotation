package reporter

import (
	"fmt"
	"sort"
	"strings"

	"github.com/fatih/color"
	"github.com/midu16/prega/annotate-operators/pkg/types"
)

// Reporter handles output formatting and reporting
type Reporter struct {
	stats      *types.Statistics
	indexPath  string
	backupPath string
}

// NewReporter creates a new reporter
func NewReporter(stats *types.Statistics, indexPath, backupPath string) *Reporter {
	return &Reporter{
		stats:      stats,
		indexPath:  indexPath,
		backupPath: backupPath,
	}
}

// Define color functions
var (
	cyan    = color.New(color.FgCyan).SprintFunc()
	blue    = color.New(color.FgBlue).SprintFunc()
	green   = color.New(color.FgGreen).SprintFunc()
	yellow  = color.New(color.FgYellow).SprintFunc()
	red     = color.New(color.FgRed).SprintFunc()
	bold    = color.New(color.Bold).SprintFunc()
)

// PrintBanner prints the application banner
func PrintBanner(version string) {
	fmt.Println(cyan("═══════════════════════════════════════════════════════════════"))
	fmt.Println(cyan(fmt.Sprintf("     Operator Index Annotation Tool - Version %s", version)))
	fmt.Println(cyan("═══════════════════════════════════════════════════════════════"))
	fmt.Println()
}

// LogInfo prints an info message
func LogInfo(message string) {
	fmt.Printf("%s %s\n", blue("[INFO]"), message)
}

// LogSuccess prints a success message
func LogSuccess(message string) {
	fmt.Printf("%s %s\n", green("[SUCCESS]"), message)
}

// LogWarning prints a warning message
func LogWarning(message string) {
	fmt.Printf("%s %s\n", yellow("[WARNING]"), message)
}

// LogError prints an error message
func LogError(message string) {
	fmt.Printf("%s %s\n", red("[ERROR]"), message)
}

// LogStep prints a step header
func LogStep(message string) {
	fmt.Printf("\n%s %s\n", cyan("▶"), message)
}

// PrintSummary prints the final summary report
func (r *Reporter) PrintSummary() error {
	LogStep("Summary Report")
	
	fmt.Println()
	fmt.Println(cyan("═══════════════════════════════════════════════════════════════"))
	fmt.Println(cyan("                    ANNOTATION SUMMARY"))
	fmt.Println(cyan("═══════════════════════════════════════════════════════════════"))
	fmt.Println()
	
	// Basic statistics
	fmt.Printf("%s %s\n", blue("Index File:"), r.indexPath)
	fmt.Printf("%s %d\n", blue("Total Packages in Index:"), r.stats.TotalPackages)
	fmt.Printf("%s %d\n", blue("Total Bundles in Index:"), r.stats.TotalBundles)
	fmt.Println()
	
	fmt.Printf("%s %d\n", green("✅ Successfully Annotated:"), r.stats.AnnotatedCount)
	fmt.Printf("%s %d\n", yellow("⏭️  Already Annotated:"), r.stats.AlreadyAnnotatedCount)
	fmt.Printf("%s %d\n", yellow("⊘  Skipped:"), r.stats.SkippedCount)
	fmt.Printf("%s %d\n", red("❌ Errors:"), r.stats.ErrorCount)
	fmt.Println()
	
	// Detailed breakdowns
	r.printPackagesByStatus(types.StatusAnnotated, "Newly Annotated Operators")
	r.printPackagesByStatus(types.StatusAlreadyAnnotated, "Already Annotated Operators")
	r.printPackagesByStatus(types.StatusNotFound, "Skipped Operators (Not Found)")
	r.printPackagesByStatus(types.StatusNoBundles, "Skipped Operators (No Bundles)")
	r.printPackagesByStatus(types.StatusProcessingError, "Operators with Processing Errors")
	r.printPackagesByStatus(types.StatusValidationError, "Operators with Validation Errors")
	
	// File information
	fmt.Println(blue("Output Files:"))
	fmt.Printf("  📄 Modified index: %s\n", r.indexPath)
	fmt.Printf("  💾 Backup created: %s\n", r.backupPath)
	fmt.Println()
	
	fmt.Println(cyan("═══════════════════════════════════════════════════════════════"))
	
	// Final status
	if r.stats.ErrorCount > 0 {
		LogError("Completed with errors")
		return fmt.Errorf("processing completed with %d errors", r.stats.ErrorCount)
	} else if r.stats.AnnotatedCount == 0 && r.stats.AlreadyAnnotatedCount == 0 {
		LogWarning("No operators were annotated")
		return fmt.Errorf("no operators were annotated")
	} else {
		LogSuccess("Processing completed successfully")
		return nil
	}
}

// printPackagesByStatus prints packages with a specific status
func (r *Reporter) printPackagesByStatus(status types.Status, title string) {
	packages := r.getPackagesByStatus(status)
	if len(packages) == 0 {
		return
	}
	
	var color func(...interface{}) string
	var symbol string
	
	switch status {
	case types.StatusAnnotated:
		color = green
		symbol = "✓"
	case types.StatusAlreadyAnnotated:
		color = yellow
		symbol = "⏭"
	case types.StatusNotFound, types.StatusNoBundles:
		color = yellow
		symbol = "⊘"
	default:
		color = red
		symbol = "✗"
	}
	
	fmt.Printf("%s (%d):\n", color(title), len(packages))
	
	sort.Strings(packages)
	for _, pkg := range packages {
		pkgInfo := r.stats.Packages[pkg]
		if pkgInfo.BundleCount > 0 {
			fmt.Printf("  %s %s (%d bundle(s))\n", symbol, pkg, pkgInfo.BundleCount)
		} else {
			fmt.Printf("  %s %s (Reason: %s)\n", symbol, pkg, pkgInfo.Status)
		}
	}
	fmt.Println()
}

// getPackagesByStatus returns package names with a specific status
func (r *Reporter) getPackagesByStatus(status types.Status) []string {
	var packages []string
	for name, info := range r.stats.Packages {
		if info.Status == status {
			packages = append(packages, name)
		}
	}
	return packages
}

// PrintPackageList prints available packages for interactive selection
func PrintPackageList(packages []string, packageInfo map[string]*types.PackageInfo) {
	fmt.Println()
	fmt.Println("Available operators in index:")
	fmt.Println(strings.Repeat("─", 65))
	
	sort.Strings(packages)
	for i, pkg := range packages {
		bundleCount := 0
		if info, exists := packageInfo[pkg]; exists {
			bundleCount = info.BundleCount
		}
		fmt.Printf("%3d. %-40s (%d bundles)\n", i+1, pkg, bundleCount)
	}
	
	fmt.Println(strings.Repeat("─", 65))
	fmt.Println()
}

// PrintProgress prints progress for a specific operator
func PrintProgress(current, total int, operatorName string) {
	fmt.Printf("\n%s [%d/%d] %s\n", blue("▶"), current, total, strings.Repeat("─", 40))
	LogInfo(fmt.Sprintf("Processing operator: %s", operatorName))
}

