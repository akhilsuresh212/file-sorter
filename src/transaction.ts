
import path from 'path';
import fs from 'node:fs/promises';
import { nanoid } from 'nanoid';
import { TransactionLog, FileMove } from './types';
import chalk from 'chalk';

const BASE_DIR = '.file-sorter';
const TRANS_DIR = 'transactions';
const LOCK_FILE = 'lock';

/**
 * Ensures the transaction directory exists.
 */
async function ensureDirs(targetDir: string) {
    const base = path.join(targetDir, BASE_DIR);
    const trans = path.join(base, TRANS_DIR);
    await fs.mkdir(trans, { recursive: true });
    return { base, trans };
}

/**
 * Acquires a lock for the target directory.
 * Throws if locked.
 */
export async function acquireLock(targetDir: string): Promise<void> {
    const { base } = await ensureDirs(targetDir);
    const lockPath = path.join(base, LOCK_FILE);

    try {
        // 'wx' flag fails if path exists
        await fs.writeFile(lockPath, new Date().toISOString(), { flag: 'wx' });
    } catch (error: any) {
        if (error.code === 'EEXIST') {
            throw new Error(`Directory is locked by another process. Lock file: ${lockPath}`);
        }
        throw error;
    }
}

/**
 * Releases the lock.
 */
export async function releaseLock(targetDir: string): Promise<void> {
    const lockPath = path.join(targetDir, BASE_DIR, LOCK_FILE);
    try {
        await fs.unlink(lockPath);
    } catch (e) {
        // Ignore if missing
    }
}

/**
 * Creates a new transaction and saves it to disk properly.
 */
export async function createTransaction(targetDir: string, moves: FileMove[]): Promise<TransactionLog> {
    const { trans } = await ensureDirs(targetDir);
    const id = new Date().toISOString().replace(/[:.]/g, '-') + '_' + nanoid(6);

    const transaction: TransactionLog = {
        id,
        version: 1,
        target: targetDir,
        createdAt: new Date().toISOString(),
        moves
    };

    await saveTransaction(targetDir, transaction);
    return transaction;
}

/**
 * Overwrites the transaction file with current state.
 */
export async function saveTransaction(targetDir: string, transaction: TransactionLog): Promise<void> {
    const transPath = path.join(targetDir, BASE_DIR, TRANS_DIR, `${transaction.id}.json`);
    const tempPath = `${transPath}.tmp`;

    // Write to temp then rename for atomic write
    await fs.writeFile(tempPath, JSON.stringify(transaction, null, 2));
    await fs.rename(tempPath, transPath);
}

/**
 * Updates the status of a specific move index and saves immediately.
 */
export async function updateTransactionStatus(
    targetDir: string,
    transaction: TransactionLog,
    index: number,
    status: FileMove['status'],
    error?: string
): Promise<void> {
    if (transaction.moves[index]) {
        transaction.moves[index].status = status;
        if (error) transaction.moves[index].error = error;
        await saveTransaction(targetDir, transaction);
    }
}

/**
 * Loads a transaction by ID.
 */
export async function loadTransaction(targetDir: string, id: string): Promise<TransactionLog> {
    const transPath = path.join(targetDir, BASE_DIR, TRANS_DIR, `${id}.json`);
    try {
        const content = await fs.readFile(transPath, 'utf-8');
        return JSON.parse(content) as TransactionLog;
    } catch (e) {
        throw new Error(`Failed to load transaction ${id}: ${(e as Error).message}`);
    }
}

/**
 * Finds the most recent transaction.
 */
export async function getRecentTransaction(targetDir: string): Promise<TransactionLog | null> {
    const { trans } = await ensureDirs(targetDir);
    try {
        const files = await fs.readdir(trans);
        const jsonFiles = files.filter(f => f.endsWith('.json')).sort();

        if (jsonFiles.length === 0) return null;

        const lastFile = jsonFiles[jsonFiles.length - 1];
        // Strip .json
        const id = lastFile.slice(0, -5);
        return loadTransaction(targetDir, id);
    } catch (e) {
        return null;
    }
}
