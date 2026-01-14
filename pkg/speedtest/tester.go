// Package speedtest provides Cloudflare speed test functionality.
package speedtest

import (
	"context"
	"time"
)

// SpeedTester defines the interface for speed testing.
type SpeedTester interface {
	// GetFastestIP returns the fastest Cloudflare IP address.
	GetFastestIP(ctx context.Context) (string, error)
}

// Result represents a speed test result.
type Result struct {
	IP            string
	Latency       time.Duration
	DownloadSpeed float64 // Mbps
	Timestamp     time.Time
}

// Tester implements SpeedTester using the CFST binary.
type Tester struct {
	manager  *CFSTManager
	args     []string
	stateDir string
}

// NewTester creates a new speed tester.
func NewTester(manager *CFSTManager, args []string, stateDir string) *Tester {
	return &Tester{
		manager:  manager,
		args:     args,
		stateDir: stateDir,
	}
}

// GetFastestIP executes the CFST binary and returns the fastest IP.
func (t *Tester) GetFastestIP(ctx context.Context) (string, error) {
	// Ensure CFST is installed
	if err := t.manager.EnsureInstalled(ctx); err != nil {
		return "", err
	}

	// Execute CFST
	result, err := t.manager.Execute(ctx, t.args)
	if err != nil {
		return "", err
	}

	// Parse results to get the fastest IP
	return result.IP, nil
}
