// Package service provides system service management functionality.
package service

import (
	"fmt"
	"os"
	"runtime"
)

// Service defines the interface for service management.
type Service interface {
	// Install installs the service with the given configuration.
	Install(config *InstallConfig) error

	// Uninstall removes the service with the given configuration.
	Uninstall(config *UninstallConfig) error

	// Start starts the service.
	Start() error

	// Stop stops the service.
	Stop() error

	// Status returns the current status of the service.
	Status() (string, error)
}

// InstallConfig contains configuration for service installation.
type InstallConfig struct {
	BinaryPath  string            // Path to the current binary
	InstallDir  string            // Installation directory (default: /usr/local/bin)
	ConfigDir   string            // Configuration directory (default: /etc/cea)
	StateDir    string            // State directory (default: /var/lib/cea)
	ServiceUser string            // User to run the service as (default: root)
	Env         map[string]string // Environment variables
}

// UninstallConfig contains configuration for service uninstallation.
type UninstallConfig struct {
	RestoreHosts bool // Whether to restore hosts backup
	RemoveConfig bool // Whether to remove configuration
	RemoveState  bool // Whether to remove state
	Interactive  bool // Whether to ask for confirmation
}

// NewService creates a new service manager for the current platform.
func NewService() (Service, error) {
	switch runtime.GOOS {
	case "linux":
		return NewSystemdService(), nil
	default:
		return nil, fmt.Errorf("不支持的操作系统: %s (仅支持 Linux systemd)", runtime.GOOS)
	}
}

// CheckRoot checks if the current process is running as root.
func CheckRoot() error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("此操作需要 root 权限，请使用 sudo 运行")
	}
	return nil
}

// CheckSystemd checks if systemd is available on the system.
func CheckSystemd() error {
	if _, err := os.Stat("/etc/systemd/system"); err != nil {
		return fmt.Errorf("systemd 不可用: %w", err)
	}
	return nil
}
