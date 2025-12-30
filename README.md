# File Sorter

A high-performance, robust CLI tool to organize your files automatically based on configurable rules. Built with **TypeScript** and **Bun**.

## Features

- 🚀 **High Performance**: Uses Bun and worker threads for fast file processing.
- 🛠 **Configurable**: Define custom sorting rules via JSON (extensions, filename patterns).
- ⏪ **Undo Support**: Crash-safe undo feature using a write-ahead transaction log.
- 🧪 **Dry Run**: Preview changes before moving any files.
- 🛡 **Safe**: Conflict detection and "safety first" design.
- 📦 **Zero-config defaults**: Comes with a sensible default configuration.

## Requirements

- [Bun](https://bun.sh) runtime (v1.0.0 or later)
- Linux / macOS / Windows (WSL recommended)

## Installation

Clone the repository and install dependencies:

```bash
git clone git@github.com:akhilsuresh212/file-sorter.git
cd file-sorter
bun install
```

## Usage

Run the sorter using `bun run src/index.ts` (or `bun start` if configured).

```bash
# Sort files in the current directory
bun run src/index.ts

# Sort files in a specific target directory
bun run src/index.ts -t ~/Downloads

# Preview changes without moving files (Dry Run)
bun run src/index.ts -t ~/Downloads --dry-run
```

### Options

| Flag                  | Description                                                |
| --------------------- | ---------------------------------------------------------- |
| `-t, --target <dir>`  | Directory to sort (default: current working directory).    |
| `-c, --config <file>` | Path to a custom config file.                              |
| `-d, --dry-run`       | Simulate operations and print logs without moving files.   |
| `--undo [id]`         | Undo the last transaction, or a specific transaction ID.   |
| `--init`              | Generate a default `config.json` in the current directory. |
| `-h, --help`          | Show help message.                                         |

## Undo Feature

The File Sorter includes a robust, database-like undo system.

- Every sort operation creates a **transaction log** in `.file-sorter/transactions/`.
- If the tool crashes or is interrupted, the log remains on disk.
- You can undo operations safely at any time.

```bash
# Undo the most recent sort
bun run src/index.ts --undo

# Undo a specific transaction
bun run src/index.ts --undo 2025-12-30T13-15_ABC123

# Preview what an undo will do
bun run src/index.ts --undo --dry-run
```

**Note**: If a file at the original location already exists during restoration, the sorter will append `_restored` to the filename to prevent data loss.

## Configuration

The sorting behavior is controlled by `config.json`. The tool looks for this file in the following order:
1. Path specified by `--config`
2. `config.json` in the current working directory
3. Internal default configuration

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
bun run src/index.ts --dry-run
```

## Scripts

The project includes several built-in scripts to help with development and building:

| Script   | Command                                                                                | Description                                                                   |
| -------- | -------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------- |
| `test`   | `bun test`                                                                             | Run the test suite.                                                           |
| `build`  | `bun build src/index.ts --outfile dist/index.js --target bun`                          | Build the project for the Bun runtime.                                        |
| `export` | `bun build dist/index.js --compile --target=bun-windows-x64 --outfile dist/sorter.exe` | compile the project to a standalone executable (Windows x64 example).         |
| `start`  | `bun src/index.ts`                                                                     | Run the application directly.                                                 |
| `dev`    | `bun --watch src/index.ts`                                                             | Run the application in watch mode for development (restarts on file changes). |

### Building and Exporting

To create a standalone executable that can run without installing Bun:

1. **Build the bundle**:
   ```bash
   bun run build
   ```

2. **Export to executable**:
   ```bash
   bun run export
   ```
   *Note: The current `export` script targets `bun-windows-x64`. Modify `package.json` to target other platforms like `bun-linux-x64` or `bun-darwin-arm64`.*

## License

MIT
