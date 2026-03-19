package sorter

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"file-sorter/internal/config"
)

const (
	colorReset    = "\033[0m"
	colorCyan     = "\033[36m"
	colorGreen    = "\033[32m"
	colorYellow   = "\033[33m"
	colorGray     = "\033[90m"
	colorBold     = "\033[1m"
	colorRed      = "\033[31m"
	colorDim      = "\033[2m"
	colorBlueBold = "\033[34;1m"
)

func SortFiles(cfg *config.Config, targetDir string, dryRun bool) error {
	if targetDir == "" {
		cwd, _ := os.Getwd()
		targetDir = cwd
	}
	targetDir, _ = filepath.Abs(targetDir)

	if err := AcquireLock(targetDir); err != nil {
		return err
	}
	defer ReleaseLock(targetDir)

	entries, err := os.ReadDir(targetDir)
	if err != nil {
		return err
	}

	skipList := make(map[string]bool)
	for _, opt := range cfg.SortOptions {
		skipList[opt.Directory] = true
	}
	for _, s := range []string{"sorter.exe", "file-sorter", "config.json", "package.json", "package-lock.json", "tsconfig.json", ".git", "node_modules", "dist", ".hist", ".file-sorter"} {
		skipList[s] = true
	}

	var filesToSort []string
	for _, entry := range entries {
		name := entry.Name()
		if !skipList[name] && !strings.HasPrefix(name, ".") {
			filesToSort = append(filesToSort, name)
		}
	}

	if len(filesToSort) == 0 {
		fmt.Printf("%sNo files to sort.%s\n", colorYellow, colorReset)
		return nil
	}

	if !dryRun {
		fmt.Printf("%sPhase 1: Planning moves...%s\n", colorCyan, colorReset)
	}

	// Multi-threading Phase 1: Planning
	numWorkers := runtime.NumCPU()
	if len(filesToSort) < numWorkers {
		numWorkers = len(filesToSort)
	}

	chunkSize := (len(filesToSort) + numWorkers - 1) / numWorkers
	var wg sync.WaitGroup
	movesChan := make(chan []config.FileMove, numWorkers)

	for i := 0; i < numWorkers; i++ {
		start := i * chunkSize
		end := start + chunkSize
		if start >= len(filesToSort) {
			break
		}
		if end > len(filesToSort) {
			end = len(filesToSort)
		}
		chunk := filesToSort[start:end]

		wg.Add(1)
		go func(c []string) {
			defer wg.Done()
			moves := EvaluateFiles(targetDir, c, cfg)
			movesChan <- moves
		}(chunk)
	}

	go func() {
		wg.Wait()
		close(movesChan)
	}()

	var allMoves []config.FileMove
	for m := range movesChan {
		allMoves = append(allMoves, m...)
	}

	if len(allMoves) == 0 {
		fmt.Printf("%sNo matching files to sort.%s\n", colorYellow, colorReset)
		return nil
	}

	// Phase 2: Transaction & Execution
	if dryRun {
		fmt.Printf("\n%sDry Run Results:%s\n", colorBold, colorReset)
		fmt.Printf("%s----------------%s\n", colorGray, colorReset)

		changes := make(map[string][]string)
		for _, m := range allMoves {
			relTo := strings.TrimPrefix(m.To, targetDir+string(os.PathSeparator))
			parts := strings.SplitN(relTo, string(os.PathSeparator), 2)
			dirName := parts[0]
			changes[dirName] = append(changes[dirName], m.OriginalName)
		}

		for dir, files := range changes {
			fmt.Printf("└── %s%s%s/\n", colorBlueBold, dir, colorReset)
			for _, f := range files {
				fmt.Printf("    ├── %s\n", f)
			}
		}
		return nil
	}

	fmt.Printf("%sPhase 2: Recording transaction...%s\n", colorCyan, colorReset)
	tx, err := CreateTransaction(targetDir, allMoves)
	if err != nil {
		return err
	}
	fmt.Printf("%sTransaction ID: %s%s\n", colorDim, tx.ID, colorReset)

	fmt.Printf("%sPhase 3: Executing %d moves...%s\n", colorCyan, len(allMoves), colorReset)
	startExec := time.Now()

	var successCount, failCount int

	// Multi-threading Phase 3: Execution
	type MoveJob struct {
		Index int
		Move  config.FileMove
	}
	type MoveResult struct {
		Index  int
		Status string
		Error  string
		Name   string
	}

	jobs := make(chan MoveJob, len(allMoves))
	results := make(chan MoveResult, len(allMoves))
	var moveWg sync.WaitGroup

	for i := 0; i < numWorkers; i++ {
		moveWg.Add(1)
		go func() {
			defer moveWg.Done()
			for job := range jobs {
				destDir := filepath.Dir(job.Move.To)
				os.MkdirAll(destDir, 0755)

				err := os.Rename(job.Move.From, job.Move.To)
				if err != nil {
					results <- MoveResult{Index: job.Index, Status: "failed", Error: err.Error(), Name: job.Move.OriginalName}
				} else {
					results <- MoveResult{Index: job.Index, Status: "done", Name: job.Move.OriginalName}
				}
			}
		}()
	}

	for i, m := range allMoves {
		jobs <- MoveJob{Index: i, Move: m}
	}
	close(jobs)

	go func() {
		moveWg.Wait()
		close(results)
	}()

	for res := range results {
		if res.Status == "done" {
			fmt.Printf("%sMoved %s%s\n", colorGreen, res.Name, colorReset)
			successCount++
		} else {
			fmt.Printf("%sFailed to move %s: %s%s\n", colorRed, res.Name, res.Error, colorReset)
			failCount++
		}
		tx.Moves[res.Index].Status = res.Status
		if res.Error != "" {
			tx.Moves[res.Index].Error = res.Error
		}
	}

	// Final save
	SaveTransaction(targetDir, tx)

	duration := float64(time.Since(startExec).Milliseconds())
	fmt.Printf("\n%sCompleted in %.0fms%s\n", colorGreen, duration, colorReset)
	fmt.Printf("Success: %s%d%s, Failed: %s%d%s\n", colorGreen, successCount, colorReset, colorRed, failCount, colorReset)

	return nil
}
