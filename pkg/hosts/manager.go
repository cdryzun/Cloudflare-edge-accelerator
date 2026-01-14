// Package hosts provides hosts file management functionality.
package hosts

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strings"

	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/internal/utils"
)

// HostsManager defines the interface for hosts file management.
type HostsManager interface {
	// GetCurrentIP returns the current IP for the given domains in the hosts file.
	GetCurrentIP(domains []string) (string, error)

	// UpdateDomains updates the hosts file with the new IP for the given domains.
	UpdateDomains(domains []string, newIP string) error

	// Backup creates a backup of the hosts file.
	Backup() error

	// Restore restores the hosts file from backup.
	Restore() error
}

// Manager implements HostsManager.
type Manager struct {
	hostsPath  string
	backupPath string
}

// NewManager creates a new hosts file manager.
func NewManager(hostsPath, backupPath string) *Manager {
	return &Manager{
		hostsPath:  hostsPath,
		backupPath: backupPath,
	}
}

// GetCurrentIP returns the current IP for the given domains in the hosts file.
func (m *Manager) GetCurrentIP(domains []string) (string, error) {
	if len(domains) == 0 {
		return "", fmt.Errorf("no domains provided")
	}

	entries, err := m.parseHostsFile()
	if err != nil {
		return "", err
	}

	// Look for any of the domains
	domainSet := make(map[string]bool)
	for _, d := range domains {
		domainSet[strings.ToLower(d)] = true
	}

	for _, entry := range entries {
		for _, hostname := range entry.Hostnames {
			if domainSet[strings.ToLower(hostname)] {
				return entry.IP, nil
			}
		}
	}

	return "", nil // Not found
}

// UpdateDomains updates the hosts file with the new IP for the given domains.
func (m *Manager) UpdateDomains(domains []string, newIP string) error {
	if len(domains) == 0 {
		return fmt.Errorf("no domains provided")
	}

	if newIP == "" {
		return fmt.Errorf("no IP provided")
	}

	content, err := os.ReadFile(m.hostsPath)
	if err != nil {
		return fmt.Errorf("failed to read hosts file: %w", err)
	}

	// Build domain set for matching
	domainSet := make(map[string]bool)
	for _, d := range domains {
		domainSet[strings.ToLower(d)] = true
	}

	var newContent bytes.Buffer
	scanner := bufio.NewScanner(bytes.NewReader(content))
	foundDomains := make(map[string]bool)

	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		// Keep comments and empty lines
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			newContent.WriteString(line)
			newContent.WriteString("\n")
			continue
		}

		entry, err := parseHostsLine(trimmed)
		if err != nil || entry == nil {
			newContent.WriteString(line)
			newContent.WriteString("\n")
			continue
		}

		// Check if this entry contains any of our domains
		var remainingHostnames []string
		for _, hostname := range entry.Hostnames {
			if domainSet[strings.ToLower(hostname)] {
				foundDomains[strings.ToLower(hostname)] = true
				// Skip this hostname (we'll add it later with the new IP)
			} else {
				remainingHostnames = append(remainingHostnames, hostname)
			}
		}

		// If there are remaining hostnames, keep the line (modified)
		if len(remainingHostnames) > 0 {
			newContent.WriteString(entry.IP)
			newContent.WriteString("\t")
			newContent.WriteString(strings.Join(remainingHostnames, " "))
			newContent.WriteString("\n")
		}
		// Otherwise, the line is removed entirely
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading hosts file: %w", err)
	}

	// Add the new entry for all domains
	newContent.WriteString(newIP)
	newContent.WriteString("\t")
	newContent.WriteString(strings.Join(domains, " "))
	newContent.WriteString("\n")

	// Write atomically
	return utils.AtomicWrite(m.hostsPath, newContent.Bytes(), 0644)
}

// Backup creates a backup of the hosts file.
func (m *Manager) Backup() error {
	return utils.CopyFile(m.hostsPath, m.backupPath)
}

// Restore restores the hosts file from backup.
func (m *Manager) Restore() error {
	if !utils.FileExists(m.backupPath) {
		return fmt.Errorf("backup file does not exist: %s", m.backupPath)
	}

	return utils.CopyFile(m.backupPath, m.hostsPath)
}
