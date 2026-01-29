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
	CurrentIP             string        `json:"current_ip"`
	PreviousIP            string        `json:"previous_ip"`
	LastUpdate            time.Time     `json:"last_update"`
	ConsecutiveSlowChecks int           `json:"consecutive_slow_checks"`
	LastHealthCheck       time.Time     `json:"last_health_check"`
	LastHealthCheckResult string        `json:"last_health_check_result"` // "healthy", "slow", "failed"
	LastHealthCheckAvgRT  time.Duration `json:"last_health_check_avg_rt"`
	MergedHostnames       []string      `json:"merged_hostnames,omitempty"` // 用户手动添加的合并域名
	path                  string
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

// ResetSlowCheckCounter resets the consecutive slow checks counter.
func (s *State) ResetSlowCheckCounter() {
	s.ConsecutiveSlowChecks = 0
}

// IncrementSlowCheckCounter increments the consecutive slow checks counter.
func (s *State) IncrementSlowCheckCounter() {
	s.ConsecutiveSlowChecks++
}

// RecordHealthCheck records the result of a health check.
func (s *State) RecordHealthCheck(result string, avgResponseTime time.Duration) {
	s.LastHealthCheck = time.Now()
	s.LastHealthCheckResult = result
	s.LastHealthCheckAvgRT = avgResponseTime
}
