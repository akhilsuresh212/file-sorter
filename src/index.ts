#!/usr/bin/env node
import chalk from 'chalk';
import path from 'path';
import minimist from 'minimist';
import { loadConfig } from './config';
import { sortFiles } from './sorter';

import { initConfig } from './init';
import { undo } from './undo';

const CONFIG_FILENAME = 'config.json';

export function printHelp() {
  const title = chalk.bold.cyan("File Sorter");
  const description = chalk.gray("Organize your files automatically using configurable rules.");

  console.log(`
${title}
${description}

${chalk.bold("Usage")}
  ${chalk.green("file-sorter")} [options]

${chalk.bold("Options")}
  ${chalk.yellow("-t, --target <dir>")}     Target directory to sort
                          ${chalk.gray("(default: current directory)")}
  ${chalk.yellow("-c, --config <file>")}    Path to custom configuration file
  ${chalk.yellow("-d, --dry-run")}           Preview changes without moving files
  ${chalk.yellow("-o, --override")}          Override default config with custom config
  ${chalk.yellow("--undo [id]")}             Undo last transaction or specific ID
  ${chalk.yellow("-h, --help")}              Show this help message

${chalk.bold("Examples")}
  ${chalk.green("file-sorter")}
      Sort files in the current directory

  ${chalk.green("file-sorter -t ~/Downloads")}
      Sort files inside Downloads folder

  ${chalk.green("file-sorter -c config.json --dry-run")}
      Preview sorting using a custom config

${chalk.bold("Configuration")}
  Config files are written in ${chalk.cyan("JSON")} and define how files are categorized.

  Minimal example:

  ${chalk.gray(`{
    "sortOptions": [
      {
        "directory": "Images",
        "include": {
          "extensions": [".jpg", ".png"],
          "filename": ["screenshot"]
        }
      }
    ],
    "global": {
      "exclude": {
        "extensions": [".tmp"],
        "filename": ["node_modules"]
      }
    }
  }`)}

${chalk.dim("Tip:")} Run ${chalk.green("file-sorter --init")} to generate a default configuration.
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
      h: 'help',
      i: 'init'
    }
  });

  if (args.help) {
    printHelp();
    return;
  }

  if (args.init) {
    console.log(chalk.cyan(`Initializing default config...`));
    initConfig();
    return;
  }

  const cwd = process.cwd();
  const targetDir = args.target ? path.resolve(cwd, args.target) : cwd;

  if (args.undo) {
    const transactionId = typeof args.undo === 'string' && args.undo.trim() !== '' ? args.undo : undefined;
    await undo(targetDir, transactionId, args['dry-run']);
    return;
  }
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
    console.log(chalk.cyan(`Loading config...`));
    // If args.override is true, loadConfig handles the logic.
    const config = await loadConfig(defaultConfigPath, customConfigPath, args.override);

    const mode = args['dry-run'] ? chalk.yellow(' (DRY RUN)') : '';
    console.log(chalk.cyan(`Starting file sorting in ${targetDir}${mode}...`));

    const startTime = performance.now();
    await sortFiles(config, targetDir, args['dry-run']);
    const endTime = performance.now();
    const duration = (endTime - startTime).toFixed(3);

    if (!args['dry-run']) {
      console.log(chalk.green(`File sorting completed in ${duration}ms.`));
    } else {
      console.log(chalk.green(`Dry run completed in ${duration}ms. No files were moved.`));
    }
  } catch (error) {
    console.error(chalk.red('Error:', (error as Error).message));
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
