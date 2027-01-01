package cli

import (
	"os"
	"path/filepath"
)

// cache gives the folder in which the engine that reads grammars is kept once it is made, or nothing where none can be written.
func cache() string {
	kept, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	folder := filepath.Join(kept, "timbre")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return ""
	}
	trial, err := os.CreateTemp(folder, "trial-*")
	if err != nil {
		return ""
	}
	if trial.Close() != nil || os.Remove(trial.Name()) != nil {
		return ""
	}
	return folder
}
