// Package hook provides update hook execution functionality.
package hook

import (
	"context"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/internal/utils"
)

// UpdateInfo contains information about an IP update event.
type UpdateInfo struct {
	OldIP    string
	NewIP    string
	Domains  []string
	UpdateAt time.Time
}

// Runner executes update hooks.
type Runner struct {
	hookDir string
	logger  *slog.Logger
}

// NewRunner creates a new hook runner.
func NewRunner(hookDir string, logger *slog.Logger) *Runner {
	return &Runner{
		hookDir: hookDir,
		logger:  logger,
	}
}

// EnsureHookDir ensures the hook directory exists.
func (r *Runner) EnsureHookDir() error {
	return utils.EnsureDir(r.hookDir)
}

// RunHooks executes all hooks in the hook directory asynchronously.
// Each hook receives update information via environment variables.
func (r *Runner) RunHooks(ctx context.Context, info *UpdateInfo) {
	if r.hookDir == "" {
		return
	}

	// Check if hook directory exists
	if !utils.FileExists(r.hookDir) {
		r.logger.Debug("Hook 目录不存在，跳过执行", "dir", r.hookDir)
		return
	}

	// List all files in hook directory
	entries, err := os.ReadDir(r.hookDir)
	if err != nil {
		r.logger.Warn("读取 hook 目录失败", "dir", r.hookDir, "error", err)
		return
	}

	// Filter and sort executable files
	var hooks []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		path := filepath.Join(r.hookDir, entry.Name())

		// Check if file is executable
		fileInfo, err := os.Stat(path)
		if err != nil {
			continue
		}

		// On Unix, check executable bit; on Windows, check extension
		if isExecutable(path, fileInfo) {
			hooks = append(hooks, path)
		}
	}

	if len(hooks) == 0 {
		r.logger.Debug("Hook 目录为空，无需执行", "dir", r.hookDir)
		return
	}

	// Sort hooks by name for predictable execution order
	sort.Strings(hooks)

	r.logger.Info("开始执行 update hooks",
		"count", len(hooks),
		"old_ip", info.OldIP,
		"new_ip", info.NewIP,
	)

	// Execute hooks sequentially in sorted order (allows dependencies between hooks)
	// Run in a goroutine to avoid blocking the main optimization flow
	go func() {
		for _, hookPath := range hooks {
			r.executeHook(ctx, hookPath, info)
		}
	}()
}

// executeHook executes a single hook script.
func (r *Runner) executeHook(ctx context.Context, hookPath string, info *UpdateInfo) {
	hookName := filepath.Base(hookPath)
	startTime := time.Now()

	r.logger.Info("执行 hook", "name", hookName, "path", hookPath)

	// Create command with timeout
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	cmd := exec.CommandContext(ctx, hookPath)

	// Set environment variables
	cmd.Env = append(os.Environ(),
		"CEA_OLD_IP="+info.OldIP,
		"CEA_NEW_IP="+info.NewIP,
		"CEA_DOMAINS="+strings.Join(info.Domains, ","),
		"CEA_UPDATE_TIME="+info.UpdateAt.Format(time.RFC3339),
	)

	// Capture output
	output, err := cmd.CombinedOutput()

	duration := time.Since(startTime)

	if err != nil {
		r.logger.Error("Hook 执行失败",
			"name", hookName,
			"duration", duration,
			"error", err,
			"output", string(output),
		)
		return
	}

	r.logger.Info("Hook 执行成功",
		"name", hookName,
		"duration", duration,
		"output", strings.TrimSpace(string(output)),
	)
}

// isExecutable checks if a file is executable.
func isExecutable(path string, info os.FileInfo) bool {
	mode := info.Mode()

	// Check if it's a regular file
	if !mode.IsRegular() {
		return false
	}

	// On Windows, check file extension
	if runtime.GOOS == "windows" {
		ext := strings.ToLower(filepath.Ext(path))
		executableExts := map[string]bool{
			".exe": true,
			".bat": true,
			".cmd": true,
			".ps1": true,
			".com": true,
		}
		return executableExts[ext]
	}

	// On Unix-like systems, check executable permission bit
	return mode&0111 != 0
}
