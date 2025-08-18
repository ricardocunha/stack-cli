# stack-cli

A command-line interface (CLI) tool to scan project directories, identify the technologies and frameworks in use, and generate comprehensive reports.

## Features

- Scans a specified directory (or current directory by default).
- Identifies programming languages and calculates their percentage in the codebase.
- Detects frameworks, databases, cloud services, Infrastructure as Code (IaC) tools, storage, queue, monitoring, and hosting services.
- Generates reports in JSON or Markdown format.
- Utilizes Go routines for efficient concurrent scanning.

## Installation

To install `stack-cli`, make sure you have Go installed (Go 1.16 or higher is recommended).

1.  **Clone the repository:**

    ```bash
    git clone https://github.com/stack-cli/stack-cli.git
    cd stack-cli
    ```

2.  **Build the executable:**

    ```sh
    go build -o stack-cli ./cmd/stack-cli
    ```

3.  **Move the executable to your PATH (optional, but recommended):**

    ```bash
    sudo mv stack-cli /usr/local/bin/
    ```

    This will allow you to run `stack-cli` from any directory.

## Usage

The primary command is `scan`.

### Scan Current Directory (Default)

To scan the current directory and generate a JSON report (default output type):

```bash
stack-cli scan
```

### Scan a Specific Path

To scan a specific directory, provide the path as an argument:

```bash
stack-cli scan /path/to/your/project
```

Or using the `-p` or `--path` flag:

```bash
stack-cli scan --path /path/to/your/project
```

### Generate Markdown Report

To generate a Markdown report, use the `-o` or `--output` flag:

```bash
stack-cli scan --output markdown
```

This will create a `tech_stack_report.md` file in the directory where you run the command.

### Generate JSON Report

To explicitly generate a JSON report (this is the default):

```bash
stack-cli scan --output json
```

This will create a `tech_stack_report.json` file.

### Example

```bash
stack-cli scan -p ~/my-go-project -o markdown
```

This command will scan the `~/my-go-project` directory and output a Markdown report named `tech_stack_report.md`.

## Report Structure

### JSON Report Example

```json
{
  "languages": [
    {
      "name": "Go",
      "percentage": 85.5,
      "files": []
    },
    {
      "name": "JavaScript",
      "percentage": 14.5,
      "files": []
    }
  ],
  "databases": [
    {
      "name": "PostgreSQL",
      "type": "",
      "files": [
        "/path/to/project/db/schema.sql"
      ]
    }
  ],
  "cloud": [
    {
      "name": "AWS",
      "service": "S3",
      "files": [
        "/path/to/project/main.go"
      ]
    }
  ],
  "iac": [
    {
      "name": "Terraform",
      "files": [
        "/path/to/project/terraform/main.tf"
      ]
    }
  ],
  "storage": [],
  "queue": [],
  "monitoring": [],
  "hosting": [],
  "frameworks": [
    {
      "name": "Gin",
      "language": "Go",
      "files": [
        "/path/to/project/main.go"
      ]
    }
  ],
  "otherDetected": [
    "Containerized App"
  ]
}
```

### Markdown Report Example

```markdown
# Project Tech Stack Report

**Generated On:** 2025-08-07 10:30:00

## Languages

- **Go**: 85.50%
- **JavaScript**: 14.50%

## Frameworks

- **Gin** (Go)

## Databases

- **PostgreSQL** (Type: )

## Cloud Services

- **AWS** (S3)

## Infrastructure as Code (IaC)

- **Terraform**

## Storage

No storage services detected.

## Queue

No queue services detected.

## Monitoring

No monitoring tools detected.

## Hosting

No hosting services detected.

## Other Detected Technologies

- Containerized App
```

## Contributing

Contributions are welcome! Please feel free to open issues or submit pull requests.

## License

This project is licensed under the Apache-2.0 License.
