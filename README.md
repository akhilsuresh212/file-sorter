# File Sorter

A high-performance, robust CLI tool to organize your files automatically based on configurable rules. Built with **Go**.

## Features

- 🚀 **High Performance**: Compiled Go binary for fast execution.
- 🛠 **Configurable**: Define custom sorting rules via JSON (extensions, filename patterns).
- ⏪ **Undo Support**: Crash-safe undo feature using a transaction log.
- 🧪 **Dry Run**: Preview changes before moving any files.
- 🛡 **Safe**: Conflict detection and "safety first" design.
- 📦 **Zero-config defaults**: Comes with a sensible default configuration.

## Requirements

- [Go](https://go.dev) 1.21 or later (if building from source)
- Linux / macOS / Windows 

## Installation

Clone the repository and build the tool:

```bash
git clone git@github.com:akhilsuresh212/file-sorter.git
cd file-sorter
go build -o file-sorter main.go
```

## Usage

Run the sorter using the compiled binary or via `go run main.go`.

```bash
# Sort files in the current directory
./file-sorter

# Sort files in a specific target directory
./file-sorter -t ~/Downloads

# Preview changes without moving files (Dry Run)
./file-sorter -t ~/Downloads -d
```

### Options

| Flag                   | Shorthand | Description                                                |
| ---------------------- | --------- | ---------------------------------------------------------- |
| `--target <dir>`       | `-t`      | Target directory to sort (default: current directory).     |
| `--config <file>`      | `-c`      | Path to a custom config file.                              |
| `--dry-run`            | `-d`      | Simulate operations and print logs without moving files.   |
| `--override`           | `-o`      | Override default config with custom config.                |
| `--undo [id]`          | `-u`      | Undo the last transaction, or a specific transaction ID.   |
| `--list`               | `-l`      | List all previous transactions in a table format.          |
| `--init`               | `-i`      | Generate a default `config.json` in the current directory. |
| `--help`               | `-h`      | Show help message.                                         |

## Undo Feature

The File Sorter includes a robust, database-like undo system.

- Every sort operation creates a transaction log in `.file-sorter/transactions/`.
- If the tool crashes or is interrupted, the log remains on disk.
- You can undo operations safely at any time.

```bash
# List all transactions
./file-sorter -l

# Undo the most recent sort
./file-sorter -u

# Undo a specific transaction
./file-sorter -u 2026-03-20T08-00-00_abcdef

# Preview what an undo will do
./file-sorter -u -d
```

**Note**: If a file at the original location already exists during restoration, the sorter will append `_restored` to the filename to prevent data loss.

## Configuration

The sorting behavior is controlled by internal defaults, or by a custom configuration provided via the `-config` flag. To generate a customizable default configuration file, run:

```bash
./file-sorter -init
```

### Example `config.json`

```json
{
  "sortOptions": [
    {
      "directory": "Images",
      "include": {
        "extensions": [".jpg", ".png", ".gif"],
        "filename": ["screenshot", "photo"]
      }
    },
    {
      "directory": "Project-Docs",
      "include": {
        "extensions": [".pdf", ".docx"],
        "filename": ["spec", "requirements"]
      },
      "exclude": {
        "filename": ["draft"]
      }
    }
  ],
  "global": {
    "exclude": {
      "extensions": [".tmp"],
      "filename": ["node_modules", ".git"]
    }
  }
}
```

## Development

```bash
# Run in development mode
go run main.go -dry-run
```

## Building

To create a standalone executable that can run without installing Go:

```bash
# Build for current OS/Architecture
go build -o file-sorter main.go

# Cross-compile for Windows
GOOS=windows GOARCH=amd64 go build -o file-sorter.exe main.go

# Cross-compile for Linux
GOOS=linux GOARCH=amd64 go build -o file-sorter-linux main.go
```

## License

MIT. See [licence.md](licence.md) for details.
