// Package optimizer provides IP optimization orchestration.
package optimizer

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/pkg/dns"
	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/pkg/hosts"
	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/pkg/speedtest"
)

// IPOptimizer defines the interface for IP optimization.
type IPOptimizer interface {
	// Optimize performs a full IP optimization cycle.
	Optimize(ctx context.Context) error

	// GetStatus returns the current optimization status.
	GetStatus() *Status
}

// Status represents the current optimization status.
type Status struct {
	Running      bool
	LastOptimize time.Time
	CurrentIP    string
	PreviousIP   string
	NextRun      time.Time
	ErrorCount   int
	LastError    error
}

// Optimizer implements IPOptimizer.
type Optimizer struct {
	domains      []string
	resolver     dns.DNSResolver
	tester       speedtest.SpeedTester
	hostsManager hosts.HostsManager
	state        *State
	logger       *slog.Logger
	status       *Status
}

// NewOptimizer creates a new IP optimizer.
func NewOptimizer(
	domains []string,
	resolver dns.DNSResolver,
	tester speedtest.SpeedTester,
	hostsManager hosts.HostsManager,
	state *State,
	logger *slog.Logger,
) *Optimizer {
	return &Optimizer{
		domains:      domains,
		resolver:     resolver,
		tester:       tester,
		hostsManager: hostsManager,
		state:        state,
		logger:       logger,
		status:       &Status{},
	}
}

// Optimize performs a full IP optimization cycle.
func (o *Optimizer) Optimize(ctx context.Context) error {
	o.status.Running = true
	defer func() {
		o.status.Running = false
	}()

	o.logger.Info("Starting IP optimization", "domains", o.domains)

	// Get current IP from hosts file
	currentIP, err := o.hostsManager.GetCurrentIP(o.domains)
	if err != nil {
		o.logger.Warn("Failed to get current IP from hosts", "error", err)
	}
	o.status.CurrentIP = currentIP

	// Run speed test to find fastest IP with validation
	o.logger.Info("Running speed test with IP validation...")

	// Use first domain for validation
	validationDomain := o.domains[0]
	fastestIP, err := o.tester.GetValidFastestIP(ctx, validationDomain, 3)
	if err != nil {
		o.status.ErrorCount++
		o.status.LastError = err
		return fmt.Errorf("speed test failed: %w", err)
	}

	o.logger.Info("Speed test complete", "fastest_ip", fastestIP, "validated_with", validationDomain)

	// Check if IP changed
	if currentIP == fastestIP {
		o.logger.Info("IP unchanged, skipping update", "ip", currentIP)
		o.status.LastOptimize = time.Now()
		return nil
	}

	// Backup hosts file before modifying
	o.logger.Info("Backing up hosts file...")
	if err := o.hostsManager.Backup(); err != nil {
		o.logger.Warn("Failed to backup hosts file", "error", err)
		// Continue anyway - backup failure shouldn't block update
	}

	// Update hosts file
	o.logger.Info("Updating hosts file", "old_ip", currentIP, "new_ip", fastestIP)
	if err := o.hostsManager.UpdateDomains(o.domains, fastestIP); err != nil {
		o.status.ErrorCount++
		o.status.LastError = err
		return fmt.Errorf("failed to update hosts: %w", err)
	}

	// Save state
	if o.state != nil {
		o.state.CurrentIP = fastestIP
		o.state.PreviousIP = currentIP
		o.state.LastUpdate = time.Now()
		if err := o.state.Save(); err != nil {
			o.logger.Warn("Failed to save state", "error", err)
		}
	}

	// Update status
	o.status.PreviousIP = currentIP
	o.status.CurrentIP = fastestIP
	o.status.LastOptimize = time.Now()
	o.status.ErrorCount = 0
	o.status.LastError = nil

	o.logger.Info("IP optimization complete",
		"old_ip", currentIP,
		"new_ip", fastestIP,
	)

	return nil
}

// GetStatus returns the current optimization status.
func (o *Optimizer) GetStatus() *Status {
	return o.status
}
