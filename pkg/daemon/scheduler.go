// Package daemon provides daemon process control functionality.
package daemon

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
)

// Scheduler defines the interface for task scheduling.
type Scheduler interface {
	// Schedule adds a task to run on the given cron schedule.
	Schedule(spec string, task func(context.Context) error) error

	// Start starts the scheduler.
	Start(ctx context.Context) error

	// Stop stops the scheduler.
	Stop() error

	// NextRun returns the next scheduled run time.
	NextRun() time.Time
}

// CronScheduler implements Scheduler using robfig/cron.
type CronScheduler struct {
	cron    *cron.Cron
	entryID cron.EntryID
	logger  *slog.Logger
	running bool
	mu      sync.Mutex
}

// NewScheduler creates a new cron scheduler.
func NewScheduler(logger *slog.Logger) *CronScheduler {
	return &CronScheduler{
		cron: cron.New(cron.WithParser(cron.NewParser(
			cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow,
		))),
		logger: logger,
	}
}

// Schedule adds a task to run on the given cron schedule.
func (s *CronScheduler) Schedule(spec string, task func(context.Context) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	entryID, err := s.cron.AddFunc(spec, func() {
		ctx := context.Background()
		if err := task(ctx); err != nil {
			s.logger.Error("Scheduled task failed", "error", err)
		}
	})
	if err != nil {
		return fmt.Errorf("failed to add cron task: %w", err)
	}

	s.entryID = entryID
	return nil
}

// Start starts the scheduler.
func (s *CronScheduler) Start(ctx context.Context) error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return fmt.Errorf("scheduler already running")
	}
	s.running = true
	s.mu.Unlock()

	s.cron.Start()
	s.logger.Info("Scheduler started", "next_run", s.NextRun().Format(time.RFC3339))

	// Wait for context cancellation
	<-ctx.Done()

	s.logger.Info("Scheduler stopping...")
	s.cron.Stop()

	s.mu.Lock()
	s.running = false
	s.mu.Unlock()

	return ctx.Err()
}

// Stop stops the scheduler.
func (s *CronScheduler) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return nil
	}

	s.cron.Stop()
	s.running = false
	return nil
}

// NextRun returns the next scheduled run time.
func (s *CronScheduler) NextRun() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry := s.cron.Entry(s.entryID)
	if entry.ID == 0 {
		return time.Time{}
	}
	return entry.Next
}
