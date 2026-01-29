// Package hosts provides hosts file management functionality.
package hosts

import (
	"context"
	"crypto/md5"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"
)

// Watcher monitors the hosts file for changes and triggers merge actions.
type Watcher struct {
	hostsPath     string
	checkInterval time.Duration
	onChangeFunc  func(ctx context.Context) error
	logger        *slog.Logger

	mu            sync.Mutex
	lastChecksum  string
	skipNextCheck bool
}

// NewWatcher creates a new hosts file watcher.
func NewWatcher(
	hostsPath string,
	checkInterval time.Duration,
	onChangeFunc func(ctx context.Context) error,
	logger *slog.Logger,
) *Watcher {
	return &Watcher{
		hostsPath:     hostsPath,
		checkInterval: checkInterval,
		onChangeFunc:  onChangeFunc,
		logger:        logger,
	}
}

// Start starts the watcher loop.
func (w *Watcher) Start(ctx context.Context) error {
	// Calculate initial checksum
	checksum, err := w.calculateChecksum()
	if err != nil {
		w.logger.Warn("无法计算 hosts 文件初始校验和", "error", err)
	} else {
		w.lastChecksum = checksum
		w.logger.Info("Hosts 文件监控已启动",
			"path", w.hostsPath,
			"interval", w.checkInterval,
		)
	}

	ticker := time.NewTicker(w.checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.logger.Info("Hosts 文件监控已停止")
			return ctx.Err()
		case <-ticker.C:
			w.checkForChanges(ctx)
		}
	}
}

// MarkSelfWrite marks that the next change is from self-write and should be skipped.
func (w *Watcher) MarkSelfWrite() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.skipNextCheck = true
}

// UpdateChecksum updates the stored checksum after a self-write.
// Call this after writing to hosts file to prevent false change detection.
func (w *Watcher) UpdateChecksum() {
	w.mu.Lock()
	defer w.mu.Unlock()

	checksum, err := w.calculateChecksum()
	if err != nil {
		w.logger.Warn("更新校验和失败", "error", err)
		return
	}
	w.lastChecksum = checksum
}

// checkForChanges checks if the hosts file has changed.
func (w *Watcher) checkForChanges(ctx context.Context) {
	w.mu.Lock()

	// Skip if marked as self-write
	if w.skipNextCheck {
		w.skipNextCheck = false
		// Update checksum to current state
		if checksum, err := w.calculateChecksum(); err == nil {
			w.lastChecksum = checksum
		}
		w.mu.Unlock()
		return
	}
	w.mu.Unlock()

	// Calculate current checksum
	currentChecksum, err := w.calculateChecksum()
	if err != nil {
		w.logger.Warn("计算 hosts 文件校验和失败", "error", err)
		return
	}

	w.mu.Lock()
	lastChecksum := w.lastChecksum
	w.mu.Unlock()

	// Check if changed
	if currentChecksum != lastChecksum {
		w.logger.Info("检测到 hosts 文件变化，触发域名合并检查...")

		// Update checksum before callback to avoid re-triggering
		w.mu.Lock()
		w.lastChecksum = currentChecksum
		w.mu.Unlock()

		// Call the change handler
		if w.onChangeFunc != nil {
			if err := w.onChangeFunc(ctx); err != nil {
				w.logger.Error("域名合并处理失败", "error", err)
			}
		}
	}
}

// calculateChecksum calculates MD5 checksum of the hosts file.
func (w *Watcher) calculateChecksum() (string, error) {
	content, err := os.ReadFile(w.hostsPath)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", md5.Sum(content)), nil
}
