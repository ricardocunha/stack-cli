package report

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/stack-cli/stack-cli/internal/model"
)

// GenerateJSONReport generates a JSON report of the tech stack.
func GenerateJSONReport(techStack *model.TechStack, outputPath string) error {
	jsonData, err := json.MarshalIndent(techStack, "", "  ")
		if err != nil {
			return fmt.Errorf("error marshalling JSON: %w", err)
		}

		file, err := os.Create(outputPath)
		if err != nil {
			return fmt.Errorf("error creating JSON output file: %w", err)
		}
		defer file.Close()

		_, err = file.Write(jsonData)
		if err != nil {
			return fmt.Errorf("error writing JSON to file: %w", err)
		}

		fmt.Printf("JSON report generated at: %s\n", outputPath)
		return nil
}