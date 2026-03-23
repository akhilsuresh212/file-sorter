package sorter

import (
	"os"
	"path/filepath"
	"strings"

	"file-sorter/internal/config"
)

// ShouldExclude tests if a file should be globally excluded
func ShouldExclude(fullPath string, excludeRule *config.FilterOpts) bool {
	if excludeRule == nil {
		return false
	}
	return matchesRule(fullPath, excludeRule)
}

// ShouldSort tests if a file matches a specific sort option
func ShouldSort(fullPath string, option config.SortOption) bool {
	if option.Exclude != nil && matchesRule(fullPath, option.Exclude) {
		return false
	}

	if option.Include != nil {
		return matchesRule(fullPath, option.Include)
	}

	return false
}

// matchesRule implements extension and filename pattern matching
func matchesRule(fullPath string, rule *config.FilterOpts) bool {
	filename := filepath.Base(fullPath)
	stat, err := os.Stat(fullPath)
	if err != nil {
		// Optimization/Safety: file does not exist or unreadable
		return false
	}
	isDir := stat.IsDir()

	// Check extensions (only applies to files)
	if !isDir && len(rule.Extensions) > 0 {
		ext := filepath.Ext(filename)
		if ext != "" {
			ext = strings.ToLower(ext)
			for _, e := range rule.Extensions {
				if strings.ToLower(e) == ext {
					return true
				}
			}
		}
	}

	// Check filename substring (both files and dirs)
	if len(rule.Filename) > 0 {
		for _, pattern := range rule.Filename {
			if strings.Contains(filename, pattern) {
				return true
			}
		}
	}

	return false
}

// EvaluateFiles processes files to determine their destination
func EvaluateFiles(targetDir string, files []string, cfg *config.Config) []config.FileMove {
	var moves []config.FileMove

	for _, file := range files {
		filePath := filepath.Join(targetDir, file)

		// 1. Global Exclude
		if cfg.Global != nil && ShouldExclude(filePath, cfg.Global.Exclude) {
			continue // Logically we can just skip
		}

		// 2. Iterate sort options
		for _, opt := range cfg.SortOptions {
			if ShouldSort(filePath, opt) {
				destDir := filepath.Join(targetDir, opt.Directory)
				destPath := filepath.Join(destDir, file)

				moves = append(moves, config.FileMove{
					From:         filePath,
					To:           destPath,
					OriginalName: file,
					Status:       "pending",
				})

				break // File processed
			}
		}
	}

	return moves
}
