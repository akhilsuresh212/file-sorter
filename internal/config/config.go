package config

import (
	"encoding/json"
	"fmt"
	"os"
)

// LoadConfig reads and parses the configuration from a JSON file.
func LoadConfig(filePath string) (*Config, error) {
	// 1. Read the file
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// 2. Unmarshal JSON into Config struct
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &cfg, nil
}

// SaveConfig writes the configuration to a JSON file.
func SaveConfig(filePath string, cfg *Config) error {
	// 1. Marshal the Config struct into JSON bytes
	// Use "json:" tags for pretty printing (indentation)
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	// 2. Write bytes to file (create if not exists, overwrite if exists)
	// 0644 is standard permission: owner can read/write, others can read
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// GenerateDefaultConfig creates a standard configuration file in the given directory.
func GenerateDefaultConfig(targetDir string) error {
	// Define the path for the default config file
	configPath := targetDir + "/config.json"

	// Save the default config
	return SaveConfig(configPath, &DefaultConfig)
}
