// Package service provides system service management functionality.
package service

import (
	"os"
	"os/exec"
)

// SystemdService implements Service interface for systemd.
type SystemdService struct {
	serviceName string
	serviceFile string
}

// NewSystemdService creates a new systemd service manager.
func NewSystemdService() *SystemdService {
	return &SystemdService{
		serviceName: "cea",
		serviceFile: "/etc/systemd/system/cea.service",
	}
}

// Start starts the service.
func (s *SystemdService) Start() error {
	return exec.Command("systemctl", "start", s.serviceName).Run()
}

// Stop stops the service.
func (s *SystemdService) Stop() error {
	return exec.Command("systemctl", "stop", s.serviceName).Run()
}

// Enable enables the service to start on boot.
func (s *SystemdService) Enable() error {
	return exec.Command("systemctl", "enable", s.serviceName).Run()
}

// Disable disables the service from starting on boot.
func (s *SystemdService) Disable() error {
	return exec.Command("systemctl", "disable", s.serviceName).Run()
}

// Reload reloads systemd configuration.
func (s *SystemdService) Reload() error {
	return exec.Command("systemctl", "daemon-reload").Run()
}

// Status returns the current status of the service.
func (s *SystemdService) Status() (string, error) {
	out, err := exec.Command("systemctl", "status", s.serviceName).CombinedOutput()
	return string(out), err
}

// IsInstalled checks if the service is installed.
func (s *SystemdService) IsInstalled() bool {
	_, err := os.Stat(s.serviceFile)
	return err == nil
}

// IsRunning checks if the service is running.
func (s *SystemdService) IsRunning() bool {
	err := exec.Command("systemctl", "is-active", "--quiet", s.serviceName).Run()
	return err == nil
}
