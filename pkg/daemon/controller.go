// Package daemon provides daemon process control functionality.
package daemon

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/pkg/hosts"
	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/pkg/optimizer"
)

// Daemon defines the interface for the daemon controller.
type Daemon interface {
	// Start starts the daemon.
	Start(ctx context.Context) error

	// Stop stops the daemon.
	Stop() error

	// Status returns the current daemon status.
	Status() DaemonStatus
}

// DaemonStatus represents the current daemon status.
type DaemonStatus struct {
	Running      bool
	LastOptimize time.Time
	CurrentIP    string
	PreviousIP   string
	NextRun      time.Time
	ErrorCount   int
	LastError    error
}

// Controller implements Daemon.
type Controller struct {
	optimizer    optimizer.IPOptimizer
	scheduler    Scheduler
	hostsWatcher *hosts.Watcher
	cronSpec     string
	runOnStart   bool
	logger       *slog.Logger
	status       DaemonStatus
	mu           sync.RWMutex
	stopCh       chan struct{}
	stoppedCh    chan struct{}
}

// NewController creates a new daemon controller.
func NewController(
	opt optimizer.IPOptimizer,
	scheduler Scheduler,
	hostsWatcher *hosts.Watcher,
	cronSpec string,
	runOnStart bool,
	logger *slog.Logger,
) *Controller {
	return &Controller{
		optimizer:    opt,
		scheduler:    scheduler,
		hostsWatcher: hostsWatcher,
		cronSpec:     cronSpec,
		runOnStart:   runOnStart,
		logger:       logger,
		stopCh:       make(chan struct{}),
		stoppedCh:    make(chan struct{}),
	}
}

// Start starts the daemon.
func (c *Controller) Start(ctx context.Context) error {
	c.mu.Lock()
	if c.status.Running {
		c.mu.Unlock()
		return fmt.Errorf("daemon already running")
	}
	c.status.Running = true
	c.mu.Unlock()

	c.logger.Info("Starting daemon...")

	// Create a context that can be canceled
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Set up signal handling
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		select {
		case sig := <-sigCh:
			c.logger.Info("Received signal", "signal", sig)
			cancel()
		case <-c.stopCh:
			cancel()
		}
	}()

	// Schedule optimization task
	if err := c.scheduler.Schedule(c.cronSpec, c.runOptimization); err != nil {
		return fmt.Errorf("failed to schedule optimization: %w", err)
	}

	// Run optimization immediately on start if configured
	if c.runOnStart {
		c.logger.Info("Running initial optimization...")
		if err := c.runOptimization(ctx); err != nil {
			c.logger.Error("Initial optimization failed", "error", err)
			// Continue anyway - will retry on schedule
		}
	}

	// Start hosts file watcher in background if configured
	if c.hostsWatcher != nil {
		go func() {
			if err := c.hostsWatcher.Start(ctx); err != nil && err != context.Canceled {
				c.logger.Error("Hosts watcher error", "error", err)
			}
		}()
	}

	// Start the scheduler (blocks until context is done)
	err := c.scheduler.Start(ctx)

	c.mu.Lock()
	c.status.Running = false
	c.mu.Unlock()

	close(c.stoppedCh)
	c.logger.Info("Daemon stopped")

	return err
}

// Stop stops the daemon.
func (c *Controller) Stop() error {
	c.mu.Lock()
	if !c.status.Running {
		c.mu.Unlock()
		return nil
	}
	c.mu.Unlock()

	c.logger.Info("Stopping daemon...")
	close(c.stopCh)

	// Wait for daemon to stop
	<-c.stoppedCh
	return nil
}

// Status returns the current daemon status.
func (c *Controller) Status() DaemonStatus {
	c.mu.RLock()
	defer c.mu.RUnlock()

	status := c.status
	status.NextRun = c.scheduler.NextRun()

	// Get optimizer status
	if optStatus := c.optimizer.GetStatus(); optStatus != nil {
		status.CurrentIP = optStatus.CurrentIP
		status.PreviousIP = optStatus.PreviousIP
		status.LastOptimize = optStatus.LastOptimize
		status.ErrorCount = optStatus.ErrorCount
		status.LastError = optStatus.LastError
	}

	return status
}

// runOptimization runs a single optimization cycle.
func (c *Controller) runOptimization(ctx context.Context) error {
	c.logger.Info("Running optimization cycle...")

	if err := c.optimizer.Optimize(ctx); err != nil {
		c.mu.Lock()
		c.status.ErrorCount++
		c.status.LastError = err
		c.mu.Unlock()
		return err
	}

	c.mu.Lock()
	c.status.LastOptimize = time.Now()
	c.status.ErrorCount = 0
	c.status.LastError = nil
	c.mu.Unlock()

	return nil
}
