package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/stack-cli/stack-cli/internal/report"
	"github.com/stack-cli/stack-cli/internal/scanner"
)

var (
	scanPath   string
	outputType string
)

func init() {
	scanCmd.Flags().StringVarP(&scanPath, "path", "p", ".", "Path to scan (default is current directory)")
	scanCmd.Flags().StringVarP(&outputType, "output", "o", "json", "Output type (json or markdown)")
	rootCmd.AddCommand(scanCmd)
}

var scanCmd = &cobra.Command{
	Use:   "scan [path]",
	Short: "Scan a directory for tech stack",
	Long:  "Scan a specified directory (or current directory by default) to identify the technologies and frameworks used in the project.",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) > 0 {
			scanPath = args[0]
		}

		// Resolve the absolute path
		absolutePath, err := filepath.Abs(scanPath)
		if err != nil {
			fmt.Printf("Error resolving absolute path: %v\n", err)
			return
		}

		fmt.Printf("Scanning path: %s\n", absolutePath)
		fmt.Printf("Output type: %s\n", outputType)

		scanResult, err := scanner.ScanProject(absolutePath)
		if err != nil {
			fmt.Printf("Error scanning project: %v\n", err)
			return
		}

		techStack := scanner.AnalyzeTechStack(scanResult)

		outPath := "tech_stack_report."
		switch outputType {
		case "json":
			outPath += "json"
			err = report.GenerateJSONReport(techStack, outPath)
		case "markdown":
			outPath += "md"
			err = report.GenerateMarkdownReport(techStack, outPath)
		default:
			fmt.Printf("Unsupported output type: %s. Supported types are 'json' and 'markdown'.\n", outputType)
			return
		}

		if err != nil {
			fmt.Printf("Error generating report: %v\n", err)
			return
		}

		fmt.Println("Scan and report generation complete.")
	},
}
