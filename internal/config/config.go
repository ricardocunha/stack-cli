package config

// KeyFiles maps filenames to the technology they indicate.
var KeyFiles = map[string]string{
	"package.json":    "Node.js (JavaScript/TypeScript)",
	"requirements.txt":  "Python",
	"pyproject.toml":  "Python",
	"Gemfile":         "Ruby",
	"composer.json":   "PHP",
	"pom.xml":         "Java",
	"build.gradle":    "Java",
	"Cargo.toml":      "Rust",
	"go.mod":          "Go",
	"Dockerfile":      "Containerized App",
	".dockerignore":  "Containerized App",
	".gitlab-ci.yml":  "GitLab CI/CD",
	"tsconfig.json":   "TypeScript",
	".env":            "Runtime Environment Config",
	"Makefile":        "Build Automation",
	// C#/.NET
	".csproj":          "C#/.NET", // This will need more specific handling as it's a pattern
	".sln":            "C#/.NET", // This will need more specific handling as it's a pattern
	"webpack.config.js": "JavaScript Bundler (Webpack)",
	"vite.config.js":    "JavaScript Bundler (Vite)",
}

// KeyDirectories maps directory names to the technology they indicate.
var KeyDirectories = map[string]string{
	"src":       "Backend/Source Code",
	"lib":       "Backend/Library Code",
	"api":       "Backend/API Services",
	"app":       "Backend/Application Code",
	"frontend":  "Frontend",
	"client":    "Frontend",
	"public":    "Frontend/Static Assets",
	"views":     "Frontend/Views",
	"migrations": "Database Migrations",
	"models":    "Database Models",
	"terraform": "Terraform (IaC)",
	"k8s":       "Kubernetes (Hosting)",
	"kubernetes": "Kubernetes (Hosting)",
	"helm":      "Helm (IaC)",
	"aws":       "AWS Cloud",
	"gcp":       "GCP Cloud",
	"azure":     "Azure Cloud",
}

// LanguageExtensions maps file extensions to programming languages.
var LanguageExtensions = map[string]string{
	".go":   "Go",
	".js":   "JavaScript",
	".ts":   "TypeScript",
	".py":   "Python",
	".java": "Java",
	".rb":   "Ruby",
	".php":  "PHP",
	".rs":   "Rust",
	".cs":   "C#",
	".c":    "C",
	".cpp":  "C++",
	".h":    "C/C++ Header",
	".hpp":  "C++ Header",
	".html": "HTML",
	".css":  "CSS",
	".scss": "SCSS",
	".vue":  "Vue",
	".jsx":  "React (JSX)",
	".tsx":  "React (TSX)",
	".json": "JSON",
	".xml":  "XML",
	".yaml": "YAML",
	".yml":  "YAML",
	".md":   "Markdown",
	".sql":  "SQL",
	".sh":   "Bash",
	".bat":  "Batch",
	".ps1":  "PowerShell",
}

// IgnoredExtensions are file extensions that should not be considered for language analysis.
var IgnoredExtensions = map[string]bool{
	".html": true,
	".xml":  true,
	".json": true,
	".yaml": true,
	".yml":  true,
	".md":   true,
	".txt":  true,
	".log":  true,
	
	".DS_Store": true,
	".iml":  true, // IntelliJ IDEA files
	".idea": true, // IntelliJ IDEA directories
	".vscode": true, // VS Code directories
	".swp":  true, // Vim swap files
	".swo":  true, // Vim swap files
	".bak":  true, // Backup files
	".tmp":  true, // Temporary files
	".temp": true, // Temporary files
	".zip":  true,
	".tar":  true,
	".gz":   true,
	".rar":  true,
	".7z":   true,
	".exe":  true,
	".dll":  true,
	".so":   true,
	".dylib": true,
	".o":    true,
	".a":    true,
	".obj":  true,
	".class": true,
	".jar":  true,
	".war":  true,
	".ear":  true,
	".png":  true,
	".jpg":  true,
	".jpeg": true,
	".gif":  true,
	".bmp":  true,
	".ico":  true,
	".svg":  true,
	".webp": true,
	".pdf":  true,
	".doc":  true,
	".docx": true,
	".xls":  true,
	".xlsx": true,
	".ppt":  true,
	".pptx": true,
	// Common ignored directories
	"node_modules": true,
	"vendor":       true,
	"build":        true,
	"dist":         true,
	"target":       true,
	"out":          true,
	".svn":         true,
	".hg":          true,
}

// Frameworks maps language to a map of keywords/filenames to framework names.
var Frameworks = map[string]map[string]string{
	"Java": {
		"spring-boot": "Spring Boot",
		"quarkus":     "Quarkus",
		"micronaut":   "Micronaut",
		"pom.xml":     "Maven",
		"build.gradle": "Gradle",
	},
	"Python": {
		"django":    "Django",
		"flask":     "Flask",
		"fastapi":   "FastAPI",
		"requirements.txt": "Python (Dependencies)",
		"pyproject.toml":   "Python (Dependencies)",
	},
	"JavaScript": {
		"react":     "React",
		"angular":   "Angular",
		"vue":       "Vue.js",
		"express":   "Express.js",
		"next":      "Next.js",
		"package.json": "Node.js (Dependencies)",
	},
	"TypeScript": {
		"react":     "React",
		"angular":   "Angular",
		"vue":       "Vue.js",
		"express":   "Express.js",
		"next":      "Next.js",
		"package.json": "Node.js (Dependencies)",
		"tsconfig.json": "TypeScript (Config)",
	},
	"Go": {
		"gin":       "Gin",
		"echo":      "Echo",
		"fiber":     "Fiber",
		"go.mod":    "Go Modules",
	},
	"Ruby": {
		"rails":     "Ruby on Rails",
		"sinatra":   "Sinatra",
		"Gemfile":   "RubyGems",
	},
	"PHP": {
		"laravel":   "Laravel",
		"symfony":   "Symfony",
		"composer.json": "Composer",
	},
	"Rust": {
		"actix-web": "Actix Web",
		"tokio":     "Tokio",
		"Cargo.toml": "Cargo",
	},
	"C#": {
		"asp.net":   "ASP.NET",
		".csproj":    "C# Project",
		".sln":      "Visual Studio Solution",
	},
}

// Databases maps keywords/filenames to database names.
var Databases = map[string]string{
	"postgresql": "PostgreSQL",
	"postgres":   "PostgreSQL",
	"mysql":      "MySQL",
	"mariadb":    "MariaDB",
	"mongodb":    "MongoDB",
	"redis":      "Redis",
	"cassandra":  "Cassandra",
	"sqlite":     "SQLite",
	"sqlserver":  "SQL Server",
	"oracle":     "Oracle Database",
	".sql":       "SQL Script",
}

// CloudServices maps keywords/filenames to cloud service names.
var CloudServices = map[string]string{
	"aws":       "AWS",
	"amazon":    "AWS",
	"gcp":       "GCP",
	"google":    "GCP",
	"azure":     "Azure",
	"microsoft": "Azure",
	"s3":        "AWS S3",
	"rds":       "AWS RDS",
	"ec2":       "AWS EC2",
	"lambda":    "AWS Lambda",
	"sqs":       "AWS SQS",
	"sns":       "AWS SNS",
	"dynamodb":  "AWS DynamoDB",
	"cloudfront": "AWS CloudFront",
	"ecs":       "AWS ECS",
	"eks":       "AWS EKS",
	"gcs":       "GCP Cloud Storage",
	"pubsub":    "GCP Pub/Sub",
	"bigquery":  "GCP BigQuery",
	"datastore": "GCP Datastore",
	"blob":      "Azure Blob Storage",
	"cosmosdb":  "Azure Cosmos DB",
}

// IaCTools maps keywords/filenames to IaC tool names.
var IaCTools = map[string]string{
	"terraform": "Terraform",
	"cloudformation": "AWS CloudFormation",
	"helm":      "Helm",
	"pulumi":    "Pulumi",
	"ansible":   "Ansible",
	"chef":      "Chef",
	"puppet":    "Puppet",
}

// HostingServices maps keywords/filenames to hosting service names.
var HostingServices = map[string]string{
	"vercel":    "Vercel",
	"netlify":   "Netlify",
	"github.io": "GitHub Pages",
	"kubernetes": "Kubernetes",
	"heroku":    "Heroku",
	"firebase":  "Firebase",
}

// MonitoringTools maps keywords/filenames to monitoring tool names.
var MonitoringTools = map[string]string{
	"prometheus":   "Prometheus",
	"grafana":      "Grafana",
	"sentry":       "Sentry",
	"opentelemetry": "OpenTelemetry",
	"datadog":      "Datadog",
	"newrelic":     "New Relic",
	"cloudwatch":   "AWS CloudWatch",
}

// QueueServices maps keywords/filenames to queue service names.
var QueueServices = map[string]string{
	"rabbitmq": "RabbitMQ",
	"kafka":    "Apache Kafka",
	"celery":   "Celery",
	"nats":     "NATS",
	"sqs":      "AWS SQS",
	"pubsub":   "GCP Pub/Sub",
}

// StorageServices maps keywords/filenames to storage service names.
var StorageServices = map[string]string{
	"s3":        "AWS S3",
	"gcs":       "GCP Cloud Storage",
	"azureblob": "Azure Blob Storage",
	"minio":     "MinIO",
}