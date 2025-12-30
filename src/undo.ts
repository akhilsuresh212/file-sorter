
import chalk from 'chalk';
import fs from 'node:fs/promises';
import path from 'path';
import { acquireLock, releaseLock, loadTransaction, getRecentTransaction } from './transaction';
import { TransactionLog, FileMove } from './types';

export async function undo(targetDir: string, transactionId?: string, dryRun: boolean = false): Promise<void> {
    try {
        await acquireLock(targetDir);

        let transaction: TransactionLog | null = null;
        if (transactionId) {
            transaction = await loadTransaction(targetDir, transactionId);
        } else {
            transaction = await getRecentTransaction(targetDir);
        }

        if (!transaction) {
            console.error(chalk.red("No transaction found to undo."));
            return;
        }

        console.log(chalk.cyan(`Undoing transaction ${transaction.id} (${transaction.createdAt})...`));
        if (dryRun) console.log(chalk.yellow("DRY RUN: No files will be moved."));

        // Reverse moves
        const movesToUndo = [...transaction.moves].reverse();
        let successCount = 0;
        let failCount = 0;
        let skipCount = 0;

        for (const move of movesToUndo) {
            // Only undo if it was done
            if (move.status !== 'done') {
                continue;
            }

            // Undo: move from 'to' back to 'from'
            const source = move.to;     // Current location
            const dest = move.from;     // Original location
            const fileName = path.basename(move.originalName || source);

            if (dryRun) {
                console.log(chalk.dim(`Value reset: ${source} -> ${dest}`));
                continue;
            }

            try {
                // Check if source file (current location) exists
                if (!(await exists(source))) {
                    console.warn(chalk.yellow(`Warning: File missing, cannot undo: ${source}`));
                    failCount++;
                    continue;
                }

                // Check if destination (original location) is occupied
                let finalDest = dest;
                if (await exists(dest)) {
                    // Conflict resolution: append suffix
                    const ext = path.extname(dest);
                    const base = path.basename(dest, ext);
                    const dir = path.dirname(dest);
                    finalDest = path.join(dir, `${base}_restored${ext}`);
                    console.warn(chalk.yellow(`Conflict: ${dest} exists. Restoring to ${finalDest}`));
                }

                // Ensure dest dir exists (in case user deleted original source folders?)
                await fs.mkdir(path.dirname(finalDest), { recursive: true });

                await fs.rename(source, finalDest);
                console.log(chalk.green(`Restored: ${fileName}`));
                successCount++;

            } catch (error) {
                console.error(chalk.red(`Failed to restore ${fileName}: ${(error as Error).message}`));
                failCount++;
            }
        }

        if (!dryRun) {
            console.log(chalk.green(`\nUndo completed.`));
            console.log(`Restored: ${chalk.green(successCount)}, Failed/Missing: ${chalk.red(failCount)}`);
        } else {
            console.log(chalk.green("\nDry run completed."));
        }

    } catch (e) {
        console.error(chalk.red((e as Error).message));
    } finally {
        await releaseLock(targetDir);
    }
}

async function exists(path: string): Promise<boolean> {
    try {
        await fs.access(path);
        return true;
    } catch {
        return false;
    }
}
