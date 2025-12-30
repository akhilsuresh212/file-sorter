#!/usr/bin/env node
import path from 'path';
import minimist from 'minimist';
import { loadConfig } from './config';
import { sortFiles } from './sorter';

const CONFIG_FILENAME = 'config.json';

function printHelp() {
    console.log(`
File Sorter - Organize your files automatically.

Usage: file-sorter [options]

Options:
  --target, -t <dir>    Target directory to sort (default: current directory)
  --config, -c <file>   Custom configuration file path
  --dry-run, -d         Preview changes without actually moving files
  --override, -o        Override default configuration with custom configuration
  --help, -h            Show this help message

Configuration Template (config.json):
  {
    "sortOptions": [
      {
        "directory": "Images",
        "include": {
          "extensions": [".jpg", ".png"],
          "filename": ["screenshot"]
        },
        "exclude": {
          "filename": ["temp"]
        }
      }
    ],
    "global": {
      "exclude": {
        "extensions": [".tmp"],
        "filename": ["node_modules"]
      }
    }
  }
`);
}

async function main() {
    const args = minimist(process.argv.slice(2), {
        string: ['target', 'config'],
        boolean: ['dry-run', 'override', 'help'],
        alias: {
            t: 'target',
            c: 'config',
            d: 'dry-run',
            o: 'override',
            h: 'help'
        }
    });

    if (args.help) {
        printHelp();
        return;
    }

    const cwd = process.cwd();
    const targetDir = args.target ? path.resolve(cwd, args.target) : cwd;
    const defaultConfigPath = path.join(cwd, CONFIG_FILENAME);
    const customConfigPath = args.config ? path.resolve(cwd, args.config) : undefined;

    // Check if target directory exists
    try {
        if (!(await Bun.file(targetDir).exists()) && !(await isDirectory(targetDir))) {
            console.error(`Error: Target directory does not exist: ${targetDir}`);
            process.exit(1);
        }
    } catch (e) {
        // ignore
    }

    try {
        console.log(`Loading config...`);
        // If args.override is true, loadConfig handles the logic.
        const config = await loadConfig(defaultConfigPath, customConfigPath, args.override);

        const mode = args['dry-run'] ? ' (DRY RUN)' : '';
        console.log(`Starting file sorting in ${targetDir}${mode}...`);

        const startTime = performance.now();
        await sortFiles(config, targetDir, args['dry-run']);
        const endTime = performance.now();
        const duration = (endTime - startTime).toFixed(3);

        if (!args['dry-run']) {
            console.log(`File sorting completed in ${duration}ms.`);
        } else {
            console.log(`Dry run completed in ${duration}ms. No files were moved.`);
        }
    } catch (error) {
        console.error('Error:', (error as Error).message);
        process.exit(1);
    }
}

async function isDirectory(path: string): Promise<boolean> {
    try {
        const stat = await Bun.file(path).stat();
        return stat.isDirectory();
    } catch {
        return false;
    }
}

main();
