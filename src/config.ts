import fs from 'fs';
import path from 'path';
import { Config, SortOption } from './types';
import defaultConfig from '../config.json';

async function readConfig(filePath: string): Promise<Config> {
    const file = Bun.file(filePath);
    if (!(await file.exists())) {
        throw new Error(`Config file not found at: ${filePath}`);
    }
    try {
        const config = await file.json();
        // Basic validation
        if (!config.sortOptions || !Array.isArray(config.sortOptions)) {
            throw new Error(`Invalid configuration in ${filePath}: 'sortOptions' is missing or not an array.`);
        }
        return config;
    } catch (error) {
        throw new Error(`Failed to parse config file ${filePath}: ${(error as Error).message}`);
    }
}

function mergeConfigs(base: Config, override: Config): Config {
    // Deep merge logic specific to our Config structure

    // Merge sortOptions
    const mergedSortOptions: SortOption[] = [
        ...(base.sortOptions || []),
        ...(override.sortOptions || [])
    ];

    // Merge global excludes
    const mergedGlobal = {
        exclude: {
            extensions: Array.from(new Set([
                ...(base.global?.exclude?.extensions || []),
                ...(override.global?.exclude?.extensions || [])
            ])),
            filename: Array.from(new Set([
                ...(base.global?.exclude?.filename || []),
                ...(override.global?.exclude?.filename || [])
            ]))
        }
    };

    return {
        sortOptions: mergedSortOptions,
        global: mergedGlobal
    };
}

export async function loadConfig(defaultConfigPath: string, customConfigPath?: string, override: boolean = false): Promise<Config> {
    // If override is true, we ONLY look at the custom config path.
    if (override && !customConfigPath) {
        throw new Error("--override was specified but no --config file was provided.");
    }

    if (override && customConfigPath) {
        console.log(`Overriding default config with ${customConfigPath}`);
        return await readConfig(customConfigPath);
    }

    let config: Config;

    // Try to load default from file, fallback to embedded
    if (await Bun.file(defaultConfigPath).exists()) {
        config = await readConfig(defaultConfigPath);
    } else {
        // console.log("Default config file not found, using embedded defaults.");
        config = defaultConfig as Config;
    }

    if (customConfigPath) {
        console.log(`Merging custom config from ${customConfigPath}`);
        try {
            const customConfig = await readConfig(customConfigPath);
            config = mergeConfigs(config, customConfig);
        } catch (error) {
            console.error(`Warning: Failed to load custom config: ${(error as Error).message}. Using default configuration.`);
        }
    }

    return config;
}
