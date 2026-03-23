package sorter

import (
	"os"
	"path/filepath"
	"strings"

	"file-sorter/internal/config"
)

type FileInfo struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

type PreviewResponse struct {
	TargetDir    string            `json:"targetDir"`
	CurrentFiles []FileInfo        `json:"currentFiles"`
	Moves        []config.FileMove `json:"moves"`
}

func GetFileInfo(targetDir string) ([]FileInfo, error) {
	if targetDir == "" {
		cwd, _ := os.Getwd()
		targetDir = cwd
	}
	targetDir, _ = filepath.Abs(targetDir)

	entries, err := os.ReadDir(targetDir)
	if err != nil {
		return nil, err
	}

	var files []FileInfo
	for _, entry := range entries {
		if !entry.IsDir() {
			info, err := entry.Info()
			if err == nil {
				files = append(files, FileInfo{
					Name: entry.Name(),
					Size: info.Size(),
				})
			}
		}
	}

	return files, nil
}

func GetPreview(cfg *config.Config, targetDir string) (*PreviewResponse, error) {
	if targetDir == "" {
		cwd, _ := os.Getwd()
		targetDir = cwd
	}
	targetDir, _ = filepath.Abs(targetDir)

	entries, err := os.ReadDir(targetDir)
	if err != nil {
		return nil, err
	}

	skipList := make(map[string]bool)
	if cfg != nil {
		for _, opt := range cfg.SortOptions {
			skipList[opt.Directory] = true
		}
	}
	for _, s := range []string{"sorter.exe", "file-sorter", "config.json", "package.json", "package-lock.json", "tsconfig.json", ".git", "node_modules", "dist", ".hist", ".file-sorter"} {
		skipList[s] = true
	}

	var filesToSort []string
	var currentFiles []FileInfo

	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() && !skipList[name] && !strings.HasPrefix(name, ".") {
			filesToSort = append(filesToSort, name)

			info, err := entry.Info()
			if err == nil {
				currentFiles = append(currentFiles, FileInfo{
					Name: name,
					Size: info.Size(),
				})
			}
		}
	}

	var allMoves []config.FileMove
	if len(filesToSort) > 0 && cfg != nil {
		allMoves = EvaluateFiles(targetDir, filesToSort, cfg)
	}

	return &PreviewResponse{
		TargetDir:    targetDir,
		CurrentFiles: currentFiles,
		Moves:        allMoves,
	}, nil
}
