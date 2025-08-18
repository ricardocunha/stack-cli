package model

// TechStack represents the overall technology stack of a project.
type TechStack struct {
	Languages     []Language     `json:"languages"`
	Databases     []Database     `json:"databases"`
	Cloud         []CloudService `json:"cloud"`
	IaC           []IaCTool      `json:"iac"`
	Storage       []Storage      `json:"storage"`
	Queue         []Queue        `json:"queue"`
	Monitoring    []Monitoring   `json:"monitoring"`
	Hosting       []Hosting      `json:"hosting"`
	Frameworks    []Framework    `json:"frameworks"`
	OtherDetected []string       `json:"otherDetected"`
}

// Language represents a programming language detected in the project.
type Language struct {
	Name       string  `json:"name"`
	Percentage float64 `json:"percentage"`
	Files      []string `json:"files"`
}

// Framework represents a framework detected for a specific language.
type Framework struct {
	Name     string `json:"name"`
	Language string `json:"language"`
	Files    []string `json:"files"`
}

// Database represents a database detected.
type Database struct {
	Name  string `json:"name"`
	Type  string `json:"type"` // e.g., SQL, NoSQL
	Files []string `json:"files"`
}

// CloudService represents a cloud provider or specific service.
type CloudService struct {
	Name    string `json:"name"`
	Service string `json:"service,omitempty"` // e.g., S3, RDS for AWS
	Files   []string `json:"files"`
}

// IaCTool represents an Infrastructure as Code tool.
type IaCTool struct {
	Name  string `json:"name"`
	Files []string `json:"files"`
}

// Storage represents a storage service.
type Storage struct {
	Name  string `json:"name"`
	Files []string `json:"files"`
}

// Queue represents a message queue service.
type Queue struct {
	Name  string `json:"name"`
	Files []string `json:"files"`
}

// Monitoring represents a monitoring tool.
type Monitoring struct {
	Name  string `json:"name"`
	Files []string `json:"files"`
}

// Hosting represents a hosting service.
type Hosting struct {
	Name  string `json:"name"`
	Files []string `json:"files"`
}
