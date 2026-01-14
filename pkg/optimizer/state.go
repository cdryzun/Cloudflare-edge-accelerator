// Package optimizer provides IP optimization orchestration.
package optimizer

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/internal/utils"
)

// State represents the persistent state of the optimizer.
type State struct {
	CurrentIP  string    `json:"current_ip"`
	PreviousIP string    `json:"previous_ip"`
	LastUpdate time.Time `json:"last_update"`
	path       string
}

// NewState creates a new state manager.
func NewState(stateDir string) *State {
	return &State{
		path: filepath.Join(stateDir, "state.json"),
	}
}

// Load loads the state from disk.
func (s *State) Load() error {
	if !utils.FileExists(s.path) {
		return nil // No state file yet
	}

	data, err := os.ReadFile(s.path)
	if err != nil {
		return fmt.Errorf("failed to read state file: %w", err)
	}

	if err := json.Unmarshal(data, s); err != nil {
		return fmt.Errorf("failed to parse state file: %w", err)
	}

	return nil
}

// Save saves the state to disk.
func (s *State) Save() error {
	// Ensure directory exists
	if err := utils.EnsureDir(filepath.Dir(s.path)); err != nil {
		return fmt.Errorf("failed to create state directory: %w", err)
	}

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal state: %w", err)
	}

	return utils.AtomicWrite(s.path, data, 0644)
}
