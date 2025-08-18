package scanner

import (
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/stack-cli/stack-cli/internal/config"
	"github.com/stack-cli/stack-cli/internal/model"
)

// ScanResult holds the results of the file system scan.
type ScanResult struct {
	Files        []string
	Directories  []string
	FileContents map[string][]byte
	LanguageBytes map[string]int64 // Bytes per language
}

// ScanProject scans the given path for files and directories.
func ScanProject(projectPath string) (*ScanResult, error) {
	scanResult := &ScanResult{
		FileContents: make(map[string][]byte),
		LanguageBytes: make(map[string]int64),
	}

	var mu sync.Mutex // Mutex to protect scanResult during concurrent writes

	err := filepath.Walk(projectPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Ignore hidden directories and files (e.g., .git, .idea, .DS_Store)
		if strings.HasPrefix(info.Name(), ".") && info.Name() != "." {
			if info.IsDir() {
				return filepath.SkipDir
			} else {
				return nil
			}
		}

		// Ignore directories listed in IgnoredExtensions (e.g., node_modules)
		if info.IsDir() && config.IgnoredExtensions[info.Name()] {
			return filepath.SkipDir
		}

		// If it's a directory, add it to the list
		if info.IsDir() {
			mu.Lock()
			scanResult.Directories = append(scanResult.Directories, path)
			mu.Unlock()
			return nil
		}

		// If it's a file, process it
		ext := filepath.Ext(path)
		if config.IgnoredExtensions[ext] {
			return nil // Ignore files based on extension
		}

		// Read file content
		content, readErr := ioutil.ReadFile(path)
		if readErr != nil {
			// Log the error but continue scanning other files
			// fmt.Printf("Warning: could not read file %s: %v\n", path, readErr)
			return nil
		}

		mu.Lock()
		scanResult.Files = append(scanResult.Files, path)
		scanResult.FileContents[path] = content

		// Calculate language bytes
		if lang, ok := config.LanguageExtensions[ext]; ok {
			scanResult.LanguageBytes[lang] += int64(len(content))
		}
		mu.Unlock()

		return nil
	})

	if err != nil {
		return nil, err
	}

	return scanResult, nil
}

// AnalyzeTechStack analyzes the scanned files and directories to identify the tech stack.
func AnalyzeTechStack(scanResult *ScanResult) *model.TechStack {
	techStack := &model.TechStack{}

	// Use maps to avoid duplicate entries
	detectedFrameworks := make(map[string]model.Framework)
	detectedDatabases := make(map[string]model.Database)
	detectedCloudServices := make(map[string]model.CloudService)
	detectedIaCTools := make(map[string]model.IaCTool)
	detectedStorage := make(map[string]model.Storage)
	detectedQueue := make(map[string]model.Queue)
	detectedMonitoring := make(map[string]model.Monitoring)
	detectedHosting := make(map[string]model.Hosting)
	detectedOther := make(map[string]bool)

	// Analyze key files and their content
	for _, file := range scanResult.Files {
		fileName := filepath.Base(file)

		// Safely get file content
		fileContentBytes, ok := scanResult.FileContents[file]
		if !ok {
			// Content not found for this file, skip content-based analysis for it
			continue
		}
		fileContent := string(fileContentBytes)

		// Check for general key files
		if tech, ok := config.KeyFiles[fileName]; ok {
			if !detectedOther[tech] {
				techStack.OtherDetected = append(techStack.OtherDetected, tech)
				detectedOther[tech] = true
			}
		}

		// Analyze for frameworks
		for lang, frameworks := range config.Frameworks {
			for keyword, frameworkName := range frameworks {
				if strings.Contains(fileContent, keyword) || strings.Contains(fileName, keyword) {
					if _, ok := detectedFrameworks[frameworkName]; !ok {
						detectedFrameworks[frameworkName] = model.Framework{Name: frameworkName, Language: lang, Files: []string{file}}
					} else {
						fw := detectedFrameworks[frameworkName]
						fw.Files = append(fw.Files, file)
						detectedFrameworks[frameworkName] = fw
					}
				}
			}
		}

		// Analyze for databases
		for keyword, dbName := range config.Databases {
			if strings.Contains(fileContent, keyword) || strings.Contains(fileName, keyword) {
				if _, ok := detectedDatabases[dbName]; !ok {
					detectedDatabases[dbName] = model.Database{Name: dbName, Files: []string{file}}
				} else {
					db := detectedDatabases[dbName]
					db.Files = append(db.Files, file)
					detectedDatabases[dbName] = db
				}
			}
		}

		// Analyze for cloud services
		for keyword, cloudName := range config.CloudServices {
			if strings.Contains(fileContent, keyword) || strings.Contains(fileName, keyword) {
				if _, ok := detectedCloudServices[cloudName]; !ok {
					detectedCloudServices[cloudName] = model.CloudService{Name: cloudName, Files: []string{file}}
				} else {
					cs := detectedCloudServices[cloudName]
					cs.Files = append(cs.Files, file)
					detectedCloudServices[cloudName] = cs
				}
			}
		}

		// Analyze for IaC tools
		for keyword, iacName := range config.IaCTools {
			if strings.Contains(fileContent, keyword) || strings.Contains(fileName, keyword) {
				if _, ok := detectedIaCTools[iacName]; !ok {
					detectedIaCTools[iacName] = model.IaCTool{Name: iacName, Files: []string{file}}
				} else {
					iac := detectedIaCTools[iacName]
					iac.Files = append(iac.Files, file)
					detectedIaCTools[iacName] = iac
				}
			}
		}

		// Analyze for storage services
		for keyword, storageName := range config.StorageServices {
			if strings.Contains(fileContent, keyword) || strings.Contains(fileName, keyword) {
				if _, ok := detectedStorage[storageName]; !ok {
					detectedStorage[storageName] = model.Storage{Name: storageName, Files: []string{file}}
				} else {
					s := detectedStorage[storageName]
					s.Files = append(s.Files, file)
					detectedStorage[storageName] = s
				}
			}
		}

		// Analyze for queue services
		for keyword, queueName := range config.QueueServices {
			if strings.Contains(fileContent, keyword) || strings.Contains(fileName, keyword) {
				if _, ok := detectedQueue[queueName]; !ok {
					detectedQueue[queueName] = model.Queue{Name: queueName, Files: []string{file}}
				} else {
					q := detectedQueue[queueName]
					q.Files = append(q.Files, file)
					detectedQueue[queueName] = q
				}
			}
		}

		// Analyze for monitoring tools
		for keyword, monitoringName := range config.MonitoringTools {
			if strings.Contains(fileContent, keyword) || strings.Contains(fileName, keyword) {
				if _, ok := detectedMonitoring[monitoringName]; !ok {
					detectedMonitoring[monitoringName] = model.Monitoring{Name: monitoringName, Files: []string{file}}
				} else {
					m := detectedMonitoring[monitoringName]
					m.Files = append(m.Files, file)
					detectedMonitoring[monitoringName] = m
				}
			}
		}

		// Analyze for hosting services
		for keyword, hostingName := range config.HostingServices {
			if strings.Contains(fileContent, keyword) || strings.Contains(fileName, keyword) {
				if _, ok := detectedHosting[hostingName]; !ok {
					detectedHosting[hostingName] = model.Hosting{Name: hostingName, Files: []string{file}}
				} else {
					h := detectedHosting[hostingName]
					h.Files = append(h.Files, file)
					detectedHosting[hostingName] = h
				}
			}
		}
	}

	// Analyze key directories
	for _, dir := range scanResult.Directories {
		dirName := filepath.Base(dir)
		if tech, ok := config.KeyDirectories[dirName]; ok {
			if !detectedOther[tech] {
				techStack.OtherDetected = append(techStack.OtherDetected, tech)
				detectedOther[tech] = true
			}
		}
	}

	// Populate the techStack from the maps
	for _, fw := range detectedFrameworks {
		techStack.Frameworks = append(techStack.Frameworks, fw)
	}
	for _, db := range detectedDatabases {
		techStack.Databases = append(techStack.Databases, db)
	}
	for _, cs := range detectedCloudServices {
		techStack.Cloud = append(techStack.Cloud, cs)
	}
	for _, iac := range detectedIaCTools {
		techStack.IaC = append(techStack.IaC, iac)
	}
	for _, s := range detectedStorage {
		techStack.Storage = append(techStack.Storage, s)
	}
	for _, q := range detectedQueue {
		techStack.Queue = append(techStack.Queue, q)
	}
	for _, m := range detectedMonitoring {
		techStack.Monitoring = append(techStack.Monitoring, m)
	}
	for _, h := range detectedHosting {
		techStack.Hosting = append(techStack.Hosting, h)
	}

	// Calculate language percentages
	totalBytes := int64(0)
	for _, bytes := range scanResult.LanguageBytes {
		totalBytes += bytes
	}

	for lang, bytes := range scanResult.LanguageBytes {
		percentage := float64(bytes) / float64(totalBytes) * 100
		techStack.Languages = append(techStack.Languages, model.Language{
			Name:       lang,
			Percentage: percentage,
		})
	}

	return techStack
}
