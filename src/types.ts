export interface SortOption {
    directory: string;
    include?: {
        extensions?: string[];
        filename?: string[];
    };
    exclude?: {
        extensions?: string[];
        filename?: string[];
    };
}

export interface Config {
    sortOptions: SortOption[];
    global?: {
        exclude?: {
            extensions?: string[];
            filename?: string[];
        };
    };
}
export interface WorkerData {
    files: string[];
    config: Config;
    targetDir: string;
    dryRun: boolean;
}

export interface WorkerResult {
    moves: FileMove[];
    logs: string[];
    errors: string[];
}

export interface FileMove {
    from: string;
    to: string;
    originalName?: string; // Helpful for logs
    status: "pending" | "done" | "failed";
    error?: string;
}

export interface TransactionLog {
    id: string;
    version: 1;
    target: string;
    createdAt: string;
    moves: FileMove[];
}
