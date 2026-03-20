package sorter

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"file-sorter/internal/config"
)

const (
	baseDir  = ".file-sorter"
	transDir = "transactions"
	lockFile = "lock"
)

var ErrLocked = errors.New("directory is locked by another process")

// ensureDirs creates the base hidden folder and transaction directory
func ensureDirs(targetDir string) (string, string, error) {
	base := filepath.Join(targetDir, baseDir)
	trans := filepath.Join(base, transDir)
	if err := os.MkdirAll(trans, 0755); err != nil {
		return "", "", err
	}
	return base, trans, nil
}

func AcquireLock(targetDir string) error {
	base, _, err := ensureDirs(targetDir)
	if err != nil {
		return err
	}
	lockPath := filepath.Join(base, lockFile)

	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		if os.IsExist(err) {
			return fmt.Errorf("%w. Lock file: %s", ErrLocked, lockPath)
		}
		return err
	}
	defer f.Close()

	_, err = f.WriteString(time.Now().Format(time.RFC3339))
	return err
}

func ReleaseLock(targetDir string) error {
	lockPath := filepath.Join(targetDir, baseDir, lockFile)
	err := os.Remove(lockPath)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func generateID() string {
	b := make([]byte, 3)
	rand.Read(b)
	ts := time.Now().UTC().Format("2006-01-02T15-04-05")
	return fmt.Sprintf("%s_%x", ts, b)
}

func CreateTransaction(targetDir string, moves []config.FileMove) (*config.TransactionLog, error) {
	if _, _, err := ensureDirs(targetDir); err != nil {
		return nil, err
	}

	tx := &config.TransactionLog{
		ID:        generateID(),
		Version:   1,
		Target:    targetDir,
		CreatedAt: time.Now().Format(time.RFC3339),
		Moves:     moves,
	}

	if err := SaveTransaction(targetDir, tx); err != nil {
		return nil, err
	}
	return tx, nil
}

func SaveTransaction(targetDir string, tx *config.TransactionLog) error {
	_, trans, err := ensureDirs(targetDir)
	if err != nil {
		return err
	}

	transPath := filepath.Join(trans, tx.ID+".json")
	tempPath := transPath + ".tmp"

	data, err := json.MarshalIndent(tx, "", "  ")
	if err != nil {
		return err
	}

	if err := os.WriteFile(tempPath, data, 0644); err != nil {
		return err
	}

	return os.Rename(tempPath, transPath)
}

func UpdateTransactionStatus(targetDir string, tx *config.TransactionLog, index int, status string, errMsg string) error {
	if index >= 0 && index < len(tx.Moves) {
		tx.Moves[index].Status = status
		if errMsg != "" {
			tx.Moves[index].Error = errMsg
		}
		return SaveTransaction(targetDir, tx)
	}
	return nil
}

func LoadTransaction(targetDir, id string) (*config.TransactionLog, error) {
	transPath := filepath.Join(targetDir, baseDir, transDir, id+".json")
	data, err := os.ReadFile(transPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load transaction %s: %w", id, err)
	}

	var tx config.TransactionLog
	if err := json.Unmarshal(data, &tx); err != nil {
		return nil, fmt.Errorf("failed to parse transaction %s: %w", id, err)
	}
	return &tx, nil
}

func GetRecentTransaction(targetDir string) (*config.TransactionLog, error) {
	_, trans, err := ensureDirs(targetDir)
	if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(trans)
	if err != nil {
		return nil, err
	}

	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			files = append(files, e.Name())
		}
	}

	if len(files) == 0 {
		return nil, nil // No transactions found
	}

	sort.Strings(files)

	lastFile := files[len(files)-1]
	id := strings.TrimSuffix(lastFile, ".json")

	return LoadTransaction(targetDir, id)
}

func ListAllTransactions(targetDir string) ([]*config.TransactionLog, error) {
	_, trans, err := ensureDirs(targetDir)
	if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(trans)

	if err != nil {
		return nil, err
	}

	var txs []*config.TransactionLog
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			id := strings.TrimSuffix(e.Name(), ".json")
			tx, err := LoadTransaction(targetDir, id)
			if err != nil {
				continue
			}
			txs = append(txs, tx)
		}
	}

	return txs, nil
}
