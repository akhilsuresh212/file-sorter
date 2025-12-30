import fs from 'node:fs/promises';
import path from 'node:path';
import { Config, WorkerData, WorkerResult } from './types';

export async function sortFiles(config: Config, targetDir: string = process.cwd(), dryRun: boolean = false): Promise<void> {
    const allFiles = await fs.readdir(targetDir);

    // Filter system files in main thread to avoid unnecessary passing
    const destDirs = config.sortOptions.map(opt => opt.directory);
    const skipList = new Set(['sorter.exe', 'config.json', 'package.json', 'package-lock.json', 'tsconfig.json', '.git', 'node_modules', 'dist', '.hist', ...destDirs]);

    const filesToSort = allFiles.filter(file => !skipList.has(file) && !file.startsWith('.'));

    if (filesToSort.length === 0) {
        if (dryRun) console.log("No files to sort.");
        return;
    }

    const cpuCount = navigator.hardwareConcurrency || 4;
    // Don't spawn more workers than files
    const workerCount = Math.min(cpuCount, filesToSort.length);
    const chunkSize = Math.ceil(filesToSort.length / workerCount);

    const workers: Promise<WorkerResult>[] = [];

    const workerUrl = new URL('./worker.ts', import.meta.url).href;

    for (let i = 0; i < workerCount; i++) {
        const chunk = filesToSort.slice(i * chunkSize, (i + 1) * chunkSize);
        if (chunk.length === 0) continue;

        workers.push(new Promise((resolve, reject) => {
            const worker = new Worker(workerUrl);

            const workerData: WorkerData = {
                files: chunk,
                config,
                targetDir,
                dryRun
            };

            worker.postMessage(workerData);

            worker.onmessage = (event) => {
                resolve(event.data);
                worker.terminate();
            };

            worker.onerror = (err) => {
                reject(err);
                worker.terminate();
            };
        }));
    }

    const results = await Promise.all(workers);

    // Aggregation
    const finalMoves: Record<string, string[]> = {};
    const finalLogs: string[] = [];

    for (const res of results) {
        // Merge moves
        for (const [dir, fileList] of Object.entries(res.moves)) {
            if (!finalMoves[dir]) finalMoves[dir] = [];
            finalMoves[dir].push(...fileList);
        }
        // Merge logs
        finalLogs.push(...res.logs);
        // Errors are already logged in worker stderr, but if we returned them:
        if (res.errors.length > 0) {
            // console.error(res.errors.join('\n')); 
        }
    }

    // Sort logs for deterministic output if needed, or just print
    if (!dryRun) {
        finalLogs.forEach(log => console.log(log));
    }

    if (dryRun) {
        console.log("Dry Run Results:");
        console.log("----------------");
        // Sort keys for display consistency
        const sortedDirs = Object.keys(finalMoves).sort();
        for (const dir of sortedDirs) {
            console.log(`└── ${dir}/`);
            finalMoves[dir].forEach(f => console.log(`    ├── ${f}`));
        }
        if (sortedDirs.length === 0) {
            console.log("No files to sort.");
        }
    }
}
