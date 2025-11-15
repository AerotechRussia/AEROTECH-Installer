# AEROTECHRUSSIA CLI 

This CLI tool allows you to easily install all public and private AEROTECHRUSSIA repositories.

## Installation

1. Clone this repository:
   ```bash
   git clone https://github.com/AEROTECHRUSSIA/aerotech-cli.git
   cd aerotech-cli
   ```

2. Build the executable:
   ```bash
   go build
   ```

## Usage

To use the CLI, you need to provide a GitHub personal access token (PAT) with the `repo` scope.

```bash
./aerotech-cli -token YOUR_GITHUB_TOKEN
```

### Cross-compilation

You can build the executable for different platforms:

**For Windows:**
```bash
GOOS=windows GOARCH=amd64 go build -o aerotech-cli.exe
```

**For macOS (Intel):**
```bash
GOOS=darwin GOARCH=amd64 go build -o aerotech-cli-macos
```

**For Linux:**
```bash
GOOS=linux GOARCH=amd64 go build -o aerotech-cli-linux
```
