package tests

import (
	"io/ioutil"
	os "os"
	"path/filepath"
	"testing"

	"github.com/stack-cli/stack-cli/internal/model"
	"github.com/stack-cli/stack-cli/internal/scanner"
	"github.com/stretchr/testify/assert"
)

func TestScanProject(t *testing.T) {
	// Create a temporary directory for testing
	testDir, err := ioutil.TempDir("", "test_project")
	assert.NoError(t, err)
	defer os.RemoveAll(testDir) // Clean up after the test

	// Create some dummy files and directories
	// Go files
	assert.NoError(t, ioutil.WriteFile(filepath.Join(testDir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0644))
	assert.NoError(t, os.MkdirAll(filepath.Join(testDir, "internal"), 0755))
	assert.NoError(t, ioutil.WriteFile(filepath.Join(testDir, "internal", "app.go"), []byte("package internal\n"), 0644))

	// Python files
	assert.NoError(t, os.MkdirAll(filepath.Join(testDir, "backend"), 0755))
	assert.NoError(t, ioutil.WriteFile(filepath.Join(testDir, "backend", "app.py"), []byte("print('Hello')\n"), 0644))
	assert.NoError(t, ioutil.WriteFile(filepath.Join(testDir, "requirements.txt"), []byte("django==3.2\nflask==2.0\n"), 0644))

	// JavaScript files
	assert.NoError(t, os.MkdirAll(filepath.Join(testDir, "frontend"), 0755))
	assert.NoError(t, ioutil.WriteFile(filepath.Join(testDir, "frontend", "index.js"), []byte("console.log('Hello');\n"), 0644))
	assert.NoError(t, ioutil.WriteFile(filepath.Join(testDir, "package.json"), []byte("{ \"name\": \"test\" }\n"), 0644))

	// Dockerfile
	assert.NoError(t, ioutil.WriteFile(filepath.Join(testDir, "Dockerfile"), []byte("FROM alpine\n"), 0644))

	// Ignored file
	assert.NoError(t, ioutil.WriteFile(filepath.Join(testDir, "temp.log"), []byte("log data\n"), 0644))

	// Ignored directory
	assert.NoError(t, os.MkdirAll(filepath.Join(testDir, "node_modules"), 0755))
	assert.NoError(t, ioutil.WriteFile(filepath.Join(testDir, "node_modules", "some_lib.js"), []byte("// library code\n"), 0644))

	scanResult, err := scanner.ScanProject(testDir)
	assert.NoError(t, err)
	assert.NotNil(t, scanResult)

	// Check if files are scanned correctly (excluding ignored ones)
	assert.Contains(t, scanResult.Files, filepath.Join(testDir, "main.go"))
	assert.Contains(t, scanResult.Files, filepath.Join(testDir, "backend", "app.py"))
	assert.NotContains(t, scanResult.Files, filepath.Join(testDir, "temp.log"))
	assert.NotContains(t, scanResult.Files, filepath.Join(testDir, "node_modules", "some_lib.js"))

	// Check language bytes
	assert.True(t, scanResult.LanguageBytes["Go"] > 0)
	assert.True(t, scanResult.LanguageBytes["Python"] > 0)
	assert.True(t, scanResult.LanguageBytes["JavaScript"] > 0)
	assert.NotContains(t, scanResult.LanguageBytes, "Log") // temp.log should be ignored
}

func TestAnalyzeTechStack(t *testing.T) {
	// Create a mock ScanResult
	scanResult := &scanner.ScanResult{
		Files: []string{
			"/project/main.go",
			"/project/backend/app.py",
			"/project/frontend/index.js",
			"/project/requirements.txt",
			"/project/package.json",
			"/project/Dockerfile",
			"/project/terraform/main.tf",
			"/project/db/schema.sql",
		},
		FileContents: map[string][]byte{
			"/project/main.go":         []byte("package main\n\nimport \"github.com/gin-gonic/gin\"\n"),
			"/project/backend/app.py":  []byte("import django\n"),
			"/project/frontend/index.js": []byte("import React from 'react';\n"),
			"/project/requirements.txt":  []byte("django==3.2\nflask==2.0\n"),
			"/project/package.json":    []byte("{ \"dependencies\": { \"express\": \"^4.17.1\" } }\n"),
			"/project/Dockerfile":      []byte("FROM alpine\n"),
			"/project/terraform/main.tf": []byte("resource \"aws_s3_bucket\" \"my_bucket\" {}\n"),
			"/project/db/schema.sql":    []byte("CREATE DATABASE mydatabase;\n"),
		},
		LanguageBytes: map[string]int64{
			"Go":         100,
			"Python":     50,
			"JavaScript": 75,
			"SQL":        25,
		},
		Directories: []string{
			"/project/terraform",
			"/project/db",
			"/project/frontend",
			"/project/backend",
		},
	}

	techStack := scanner.AnalyzeTechStack(scanResult)

	assert.NotNil(t, techStack)

	// Check Languages
	assert.Len(t, techStack.Languages, 4)
	assert.Contains(t, techStack.Languages, model.Language{Name: "Go", Percentage: 40, Files: []string{}})}
	assert.Contains(t, techStack.Languages, model.Language{Name: "Python", Percentage: 20, Files: []string{}})}
	assert.Contains(t, techStack.Languages, model.Language{Name: "JavaScript", Percentage: 30, Files: []string{}})}
	assert.Contains(t, techStack.Languages, model.Language{Name: "SQL", Percentage: 10, Files: []string{}})}

	// Check Frameworks
	assert.Len(t, techStack.Frameworks, 3)
	assert.Contains(t, techStack.Frameworks, model.Framework{Name: "Gin", Language: "Go", Files: []string{"/project/main.go"}})}
	assert.Contains(t, techStack.Frameworks, model.Framework{Name: "Django", Language: "Python", Files: []string{"/project/backend/app.py"}})}
	assert.Contains(t, techStack.Frameworks, model.Framework{Name: "React", Language: "JavaScript", Files: []string{"/project/frontend/index.js"}})}

	// Check Databases
	assert.Len(t, techStack.Databases, 1)
	assert.Contains(t, techStack.Databases, model.Database{Name: "SQL Script", Type: "", Files: []string{"/project/db/schema.sql"}})}

	// Check Cloud Services
	assert.Len(t, techStack.Cloud, 1)
	assert.Contains(t, techStack.Cloud, model.CloudService{Name: "AWS S3", Service: "", Files: []string{"/project/terraform/main.tf"}})}

	// Check IaC Tools
	assert.Len(t, techStack.IaC, 1)
	assert.Contains(t, techStack.IaC, model.IaCTool{Name: "Terraform", Files: []string{"/project/terraform/main.tf"}})}

	// Check Other Detected
	assert.Contains(t, techStack.OtherDetected, "Containerized App")
	assert.Contains(t, techStack.OtherDetected, "Python")
	assert.Contains(t, techStack.OtherDetected, "Node.js (JavaScript/TypeScript)")
	assert.Contains(t, techStack.OtherDetected, "Backend/Source Code")
	assert.Contains(t, techStack.OtherDetected, "Frontend")
	assert.Contains(t, techStack.OtherDetected, "Database Migrations")
}