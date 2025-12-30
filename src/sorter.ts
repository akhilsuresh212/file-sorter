
import chalk from 'chalk';
import fs from 'node:fs/promises';
import { Config, WorkerData, WorkerResult, FileMove } from './types';
import { acquireLock, releaseLock, createTransaction, updateTransactionStatus } from './transaction';

export async function sortFiles(config: Config, targetDir: string = process.cwd(), dryRun: boolean = false): Promise<void> {

    // Acquire Lock
    try {
        await acquireLock(targetDir);
    } catch (e) {
        console.error(chalk.red((e as Error).message));
        if (process.env.NODE_ENV !== 'test') process.exit(1); // Allow tests to catch error
        return;
    }

    try {
        const allFiles = await fs.readdir(targetDir);

        // Filter system files in main thread to avoid unnecessary passing
        const destDirs = config.sortOptions.map(opt => opt.directory);
        const skipList = new Set(['sorter.exe', 'config.json', 'package.json', 'package-lock.json', 'tsconfig.json', '.git', 'node_modules', 'dist', '.hist', '.file-sorter', ...destDirs]);

        const filesToSort = allFiles.filter(file => !skipList.has(file) && !file.startsWith('.'));

        if (filesToSort.length === 0) {
            console.log(chalk.yellow("No files to sort."));
            return;
        }

        const cpuCount = navigator.hardwareConcurrency || 4;
        const workerCount = Math.min(cpuCount, filesToSort.length);
        const chunkSize = Math.ceil(filesToSort.length / workerCount);

        const workers: Promise<WorkerResult>[] = [];
        const workerUrl = new URL('./worker.ts', import.meta.url).href;

        // --- Phase 1: Planning ---
        if (!dryRun) console.log(chalk.cyan("Phase 1: Planning moves..."));

        for (let i = 0; i < workerCount; i++) {
            const chunk = filesToSort.slice(i * chunkSize, (i + 1) * chunkSize);
            if (chunk.length === 0) continue;

            workers.push(new Promise((resolve, reject) => {
                const worker = new Worker(workerUrl);
                const workerData: WorkerData = {
                    files: chunk,
                    config,
                    targetDir,
                    dryRun // Worker always behaves 'safely' now, but dryRun flag helps it decide on logging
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

        // Aggregate Moves
        const allMoves: FileMove[] = [];
        const finalLogs: string[] = [];

        for (const res of results) {
            allMoves.push(...res.moves);
            finalLogs.push(...res.logs);
            if (res.errors.length > 0) {
                //   res.errors.forEach(e => console.error(e));
            }
        }

        // Print logs (e.g. skips)
        finalLogs.forEach(log => console.log(log));

        if (allMoves.length === 0) {
            console.log(chalk.yellow("No matching files to sort."));
            return;
        }

        // --- Phase 2: Transaction & Execution ---

        if (dryRun) {
            console.log(chalk.bold("\nDry Run Results:"));
            console.log(chalk.gray("----------------"));

            // Group by destination for display
            const changes: Record<string, string[]> = {};
            for (const move of allMoves) {
                const dir = move.to.substring(0, move.to.lastIndexOf('/')); // approximate
                // Better: find which sort option it matches? Or just print rel path
                // config.sortOptions... but specific move doesn't store dir name easy? 
                // move.to is full path.
                const relTo = move.to.replace(targetDir + '/', '');
                // Assume first part is dir
                const parts = relTo.split('/');
                const dirName = parts[0];

                if (!changes[dirName]) changes[dirName] = [];
                changes[dirName].push(move.originalName || 'unknown');
            }

            for (const [dir, files] of Object.entries(changes)) {
                console.log(`└── ${chalk.blue.bold(dir)}/`);
                files.forEach(f => console.log(`    ├── ${f}`));
            }
            return;
        }

        console.log(chalk.cyan("Phase 2: Recording transaction..."));
        const transaction = await createTransaction(targetDir, allMoves);
        console.log(chalk.dim(`Transaction ID: ${transaction.id}`));

        console.log(chalk.cyan(`Phase 3: Executing ${allMoves.length} moves...`));
        const startTime = performance.now();

        let successCount = 0;
        let failCount = 0;

        for (let i = 0; i < allMoves.length; i++) {
            const move = allMoves[i];

            // Ensure dest dir exists
            const destDir = move.to.substring(0, move.to.lastIndexOf('/')); // Node's path.dirname preferred but simple string ops work in tight loop if consistent
            // Actually, destDir creation can be optimized (cache known existing dirs), but keeping it simple for safety

            try {
                // Check if directory exists; if not, create it
                // Bun.file(dir).exists() checks file, but let's use fs.mkdir recursive
                await fs.mkdir(destDir, { recursive: true });

                await fs.rename(move.from, move.to);

                // Success: Update Transaction
                await updateTransactionStatus(targetDir, transaction, i, 'done');
                console.log(chalk.green(`Moved ${move.originalName}`));
                successCount++;

            } catch (error: any) {
                const msg = (error as Error).message;
                console.error(chalk.red(`Failed to move ${move.originalName}: ${msg}`));
                await updateTransactionStatus(targetDir, transaction, i, 'failed', msg);
                failCount++;
            }
        }

        const duration = (performance.now() - startTime).toFixed(3);
        console.log(chalk.green(`\nCompleted in ${duration}ms`));
        console.log(`Success: ${chalk.green(successCount)}, Failed: ${chalk.red(failCount)}`);

    } finally {
        await releaseLock(targetDir);
    }
}
