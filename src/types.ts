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
    moves: Record<string, string[]>;
    logs: string[];
    errors: string[];
}
