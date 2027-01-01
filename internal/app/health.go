package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// syncRunResult is the outcome of the last finished Sync Run. The Sync Service
// writes it and the --healthcheck process reads it.
type syncRunResult struct {
	FinishedAt time.Time `json:"finishedAt"`
	Error      string    `json:"error,omitempty"`
}

func healthFile() string {
	return filepath.Join(os.TempDir(), "keycloak-outline-group-sync.health.json")
}

// CheckHealth returns an error unless the last finished Sync Run of the Sync
// Service in this container succeeded.
func CheckHealth() error {
	content, err := os.ReadFile(healthFile())
	if errors.Is(err, fs.ErrNotExist) {
		return errors.New("no Sync Run has finished yet")
	}
	if err != nil {
		return fmt.Errorf("reading the last Sync Run result: %w", err)
	}
	var result syncRunResult
	if err := json.Unmarshal(content, &result); err != nil {
		return fmt.Errorf("decoding the last Sync Run result: %w", err)
	}
	if result.Error != "" {
		return fmt.Errorf("last Sync Run failed at %s: %s", result.FinishedAt.Format(time.RFC3339), result.Error)
	}
	return nil
}

// clearSyncRunResult drops the result of a previous process, which survives a
// container restart.
func clearSyncRunResult() error {
	if err := os.Remove(healthFile()); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// recordSyncRunResult replaces the result atomically, so a concurrent health
// check never reads a partial file.
func recordSyncRunResult(runErr error) error {
	result := syncRunResult{FinishedAt: time.Now().UTC()}
	if runErr != nil {
		result.Error = runErr.Error()
	}
	content, err := json.Marshal(result)
	if err != nil {
		return err
	}

	temp, err := os.CreateTemp(os.TempDir(), "keycloak-outline-group-sync.health-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	if _, err := temp.Write(content); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(temp.Name(), healthFile())
}
