package report

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/stack-cli/stack-cli/internal/model"
)

// GenerateMarkdownReport generates a Markdown report of the tech stack.
func GenerateMarkdownReport(techStack *model.TechStack, outputPath string) error {
	var sb strings.Builder

	sb.WriteString("# Project Tech Stack Report\n\n")
	sb.WriteString(fmt.Sprintf("**Generated On:** %s\n\n", time.Now().Format("2006-01-02 15:04:05")))

	sb.WriteString("## Languages\n\n")
	if len(techStack.Languages) == 0 {
		sb.WriteString("No programming languages detected.\n\n")
	} else {
		for _, lang := range techStack.Languages {
			sb.WriteString(fmt.Sprintf("- **%s**: %.2f%%\n", lang.Name, lang.Percentage))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("## Frameworks\n\n")
	if len(techStack.Frameworks) == 0 {
		sb.WriteString("No frameworks detected.\n\n")
	} else {
		for _, fw := range techStack.Frameworks {
			sb.WriteString(fmt.Sprintf("- **%s** (%s)\n", fw.Name, fw.Language))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("## Databases\n\n")
	if len(techStack.Databases) == 0 {
		sb.WriteString("No databases detected.\n\n")
	} else {
		for _, db := range techStack.Databases {
			sb.WriteString(fmt.Sprintf("- **%s** (Type: %s)\n", db.Name, db.Type))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("## Cloud Services\n\n")
	if len(techStack.Cloud) == 0 {
		sb.WriteString("No cloud services detected.\n\n")
	} else {
		for _, cs := range techStack.Cloud {
			if cs.Service != "" {
				sb.WriteString(fmt.Sprintf("- **%s** (%s)\n", cs.Name, cs.Service))
			} else {
				sb.WriteString(fmt.Sprintf("- **%s**\n", cs.Name))
			}
		}
		sb.WriteString("\n")
	}

	sb.WriteString("## Infrastructure as Code (IaC)\n\n")
	if len(techStack.IaC) == 0 {
		sb.WriteString("No IaC tools detected.\n\n")
	} else {
		for _, iac := range techStack.IaC {
			sb.WriteString(fmt.Sprintf("- **%s**\n", iac.Name))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("## Storage\n\n")
	if len(techStack.Storage) == 0 {
		sb.WriteString("No storage services detected.\n\n")
	} else {
		for _, s := range techStack.Storage {
			sb.WriteString(fmt.Sprintf("- **%s**\n", s.Name))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("## Queue\n\n")
	if len(techStack.Queue) == 0 {
		sb.WriteString("No queue services detected.\n\n")
	} else {
		for _, q := range techStack.Queue {
			sb.WriteString(fmt.Sprintf("- **%s**\n", q.Name))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("## Monitoring\n\n")
	if len(techStack.Monitoring) == 0 {
		sb.WriteString("No monitoring tools detected.\n\n")
	} else {
		for _, m := range techStack.Monitoring {
			sb.WriteString(fmt.Sprintf("- **%s**\n", m.Name))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("## Hosting\n\n")
	if len(techStack.Hosting) == 0 {
		sb.WriteString("No hosting services detected.\n\n")
	} else {
		for _, h := range techStack.Hosting {
			sb.WriteString(fmt.Sprintf("- **%s**\n", h.Name))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("## Other Detected Technologies\n\n")
	if len(techStack.OtherDetected) == 0 {
		sb.WriteString("No other specific technologies detected.\n\n")
	} else {
		for _, other := range techStack.OtherDetected {
			sb.WriteString(fmt.Sprintf("- %s\n", other))
		}
		sb.WriteString("\n")
	}

	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("error creating Markdown output file: %w", err)
	}
	defer file.Close()

	_, err = file.WriteString(sb.String())
	if err != nil {
		return fmt.Errorf("error writing Markdown to file: %w", err)
	}

	fmt.Printf("Markdown report generated at: %s\n", outputPath)
	return nil
}
