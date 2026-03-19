package sorter

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"file-sorter/internal/config"
)

func Undo(targetDir string, transactionId string, dryRun bool) error {
	if targetDir == "" {
		cwd, _ := os.Getwd()
		targetDir = cwd
	}
	targetDir, _ = filepath.Abs(targetDir)

	if err := AcquireLock(targetDir); err != nil {
		return err
	}
	defer ReleaseLock(targetDir)

	var tx *config.TransactionLog
	var err error

	if transactionId != "" && transactionId != "true" {
		tx, err = LoadTransaction(targetDir, transactionId)
	} else {
		tx, err = GetRecentTransaction(targetDir)
	}

	if err != nil {
		return err
	}
	if tx == nil {
		fmt.Printf("%sNo transaction found to undo.%s\n", colorRed, colorReset)
		return nil
	}

	fmt.Printf("%sUndoing transaction %s (%s)...%s\n", colorCyan, tx.ID, tx.CreatedAt, colorReset)
	if dryRun {
		fmt.Printf("%sDRY RUN: No files will be moved.%s\n", colorYellow, colorReset)
	}

	successCount, failCount := 0, 0

	// Reverse moves
	for i := len(tx.Moves) - 1; i >= 0; i-- {
		move := tx.Moves[i]

		if move.Status != "done" {
			continue
		}

		source := move.To
		dest := move.From
		fileName := filepath.Base(move.OriginalName)
		if fileName == "" || fileName == "." {
			fileName = filepath.Base(source)
		}

		if dryRun {
			fmt.Printf("%sValue reset: %s -> %s%s\n", colorDim, source, dest, colorReset)
			continue
		}

		if _, err := os.Stat(source); os.IsNotExist(err) {
			fmt.Printf("%sWarning: File missing, cannot undo: %s%s\n", colorYellow, source, colorReset)
			failCount++
			continue
		}

		finalDest := dest
		if _, err := os.Stat(dest); err == nil {
			// Conflict
			ext := filepath.Ext(dest)
			base := strings.TrimSuffix(filepath.Base(dest), ext)
			dir := filepath.Dir(dest)
			finalDest = filepath.Join(dir, base+"_restored"+ext)
			fmt.Printf("%sConflict: %s exists. Restoring to %s%s\n", colorYellow, dest, finalDest, colorReset)
		}

		os.MkdirAll(filepath.Dir(finalDest), 0755)

		if err := os.Rename(source, finalDest); err != nil {
			fmt.Printf("%sFailed to restore %s: %s%s\n", colorRed, fileName, err.Error(), colorReset)
			failCount++
		} else {
			fmt.Printf("%sRestored: %s%s\n", colorGreen, fileName, colorReset)
			successCount++
		}
	}

	if !dryRun {
		fmt.Printf("\n%sUndo completed.%s\n", colorGreen, colorReset)
		fmt.Printf("Restored: %s%d%s, Failed/Missing: %s%d%s\n", colorGreen, successCount, colorReset, colorRed, failCount, colorReset)
	} else {
		fmt.Printf("\n%sDry run completed.%s\n", colorGreen, colorReset)
	}

	return nil
}
