import { parentPort, workerData } from 'worker_threads'; // Bun supports this or the Web Worker API. Let's stick to standard Web Worker API for Bun if possible, but Bun also supports node:worker_threads.
// Actually, for Bun, `declare var self: Worker` is the standard way for separate files.
// However, since we are using TypeScript and potentially sharing code, let's use the Bun specific `Bun.file` and imports.

import fs from 'node:fs/promises';
import path from 'node:path';
import { Config, SortOption, WorkerData, WorkerResult } from './types';

// Depending on how we spawn the worker, we might get data via `message` event.
declare var self: Worker;

async function processFiles(data: WorkerData): Promise<WorkerResult> {
    const { files, config, targetDir, dryRun } = data;
    const moves: Record<string, string[]> = {};
    const logs: string[] = [];
    const errors: string[] = [];

    for (const file of files) {
        const filePath = path.join(targetDir, file);

        // 1. Check Global Exclude
        if (await shouldExclude(filePath, config.global?.exclude)) {
            if (!dryRun) {
                logs.push(`Skipping global excluded file: ${file}`);
            }
            continue;
        }

        // 2. Iterate Sort Options
        for (const option of config.sortOptions) {
            if (await shouldSort(filePath, option)) {
                if (dryRun) {
                    if (!moves[option.directory]) {
                        moves[option.directory] = [];
                    }
                    moves[option.directory].push(file);
                } else {
                    const destDir = path.join(targetDir, option.directory);
                    try {
                        await fs.mkdir(destDir, { recursive: true });
                        const destPath = path.join(destDir, file);
                        await fs.rename(filePath, destPath);
                        logs.push(`Moved ${file} to ${option.directory}`);
                    } catch (err) {
                        const msg = `Failed to move ${file}: ${(err as Error).message}`;
                        console.error(msg); // Keep stderr for errors
                        errors.push(msg);
                    }
                }
                break; // File sorted
            }
        }
    }

    return { moves, logs, errors };
}

async function shouldExclude(filename: string, excludeRule?: { extensions?: string[]; filename?: string[] }): Promise<boolean> {
    if (!excludeRule) return false;
    return await matchesRule(filename, excludeRule);
}

async function shouldSort(filename: string, option: SortOption): Promise<boolean> {
    // Check local exclude first
    if (option.exclude && await matchesRule(filename, option.exclude)) {
        return false;
    }

    // Check include
    if (option.include) {
        return await matchesRule(filename, option.include);
    }

    return false;
}

async function matchesRule(fullPath: string, rule: { extensions?: string[]; filename?: string[] }): Promise<boolean> {
    const filename = path.basename(fullPath);
    const file = Bun.file(fullPath);
    // Optimization: If file doesn't exist (race condition?), return false
    if (!(await file.exists())) return false;

    const isDir = (await file.stat()).isDirectory();

    const ext = filename.includes('.') ? path.extname(filename).toLowerCase() : '';

    // Check extensions (only for files)
    if (!isDir && rule.extensions && rule.extensions.some(e => e.toLowerCase() === ext)) {
        return true;
    }

    // Check filename substring (for both files and directories)
    if (rule.filename && rule.filename.some(pattern => filename.includes(pattern))) {
        return true;
    }

    return false;
}

// Listen for messages from the main thread
self.onmessage = async (event: MessageEvent) => {
    const data = event.data as WorkerData;
    const result = await processFiles(data);
    postMessage(result);
};
