// Package speedtest provides Cloudflare speed test functionality.
package speedtest

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/internal/utils"
)

// BlacklistEntry represents a blacklisted IP with metadata.
type BlacklistEntry struct {
	IP      string
	Domain  string    // Domain that failed validation
	Reason  string    // Reason for blacklisting
	AddedAt time.Time // When it was added
}

// Blacklist manages permanently blacklisted IPs.
type Blacklist struct {
	entries map[string]BlacklistEntry
	path    string
	mu      sync.RWMutex
}

// NewBlacklist creates a new blacklist manager.
func NewBlacklist(stateDir string) *Blacklist {
	return &Blacklist{
		entries: make(map[string]BlacklistEntry),
		path:    filepath.Join(stateDir, "blacklist.txt"),
	}
}

// Load loads the blacklist from disk.
func (b *Blacklist) Load() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if !utils.FileExists(b.path) {
		return nil // No blacklist file yet
	}

	file, err := os.Open(b.path)
	if err != nil {
		return fmt.Errorf("failed to open blacklist file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Format: IP|domain|reason|timestamp
		parts := strings.Split(line, "|")
		if len(parts) < 1 {
			continue
		}

		ip := strings.TrimSpace(parts[0])
		if ip == "" {
			continue
		}

		entry := BlacklistEntry{
			IP:      ip,
			AddedAt: time.Now(),
		}

		if len(parts) > 1 {
			entry.Domain = parts[1]
		}
		if len(parts) > 2 {
			entry.Reason = parts[2]
		}
		if len(parts) > 3 {
			if t, err := time.Parse(time.RFC3339, parts[3]); err == nil {
				entry.AddedAt = t
			}
		}

		b.entries[ip] = entry
	}

	return scanner.Err()
}

// Save saves the blacklist to disk.
func (b *Blacklist) Save() error {
	b.mu.RLock()
	defer b.mu.RUnlock()

	// Ensure directory exists
	if err := utils.EnsureDir(filepath.Dir(b.path)); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Pre-allocate lines slice: 3 header lines + number of entries
	lines := make([]string, 0, 3+len(b.entries))
	lines = append(lines, "# Cloudflare Edge Accelerator IP Blacklist")
	lines = append(lines, "# Format: IP|domain|reason|timestamp")
	lines = append(lines, "")

	for _, entry := range b.entries {
		line := fmt.Sprintf("%s|%s|%s|%s",
			entry.IP,
			entry.Domain,
			entry.Reason,
			entry.AddedAt.Format(time.RFC3339),
		)
		lines = append(lines, line)
	}

	content := strings.Join(lines, "\n") + "\n"
	return utils.AtomicWrite(b.path, []byte(content), 0644)
}

// Add adds an IP to the blacklist.
func (b *Blacklist) Add(ip, domain, reason string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.entries[ip] = BlacklistEntry{
		IP:      ip,
		Domain:  domain,
		Reason:  reason,
		AddedAt: time.Now(),
	}

	fmt.Printf("IP %s added to blacklist: %s\n", ip, reason)
}

// Contains checks if an IP is in the blacklist.
func (b *Blacklist) Contains(ip string) bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	_, exists := b.entries[ip]
	return exists
}

// Remove removes an IP from the blacklist.
func (b *Blacklist) Remove(ip string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.entries, ip)
}

// Clear clears all entries from the blacklist.
func (b *Blacklist) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.entries = make(map[string]BlacklistEntry)
}

// Count returns the number of blacklisted IPs.
func (b *Blacklist) Count() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return len(b.entries)
}

// List returns all blacklisted IPs.
func (b *Blacklist) List() []BlacklistEntry {
	b.mu.RLock()
	defer b.mu.RUnlock()

	result := make([]BlacklistEntry, 0, len(b.entries))
	for _, entry := range b.entries {
		result = append(result, entry)
	}
	return result
}

// FilterResults removes blacklisted IPs from results.
func (b *Blacklist) FilterResults(results []Result) []Result {
	b.mu.RLock()
	defer b.mu.RUnlock()

	filtered := make([]Result, 0, len(results))
	for _, r := range results {
		if _, blacklisted := b.entries[r.IP]; !blacklisted {
			filtered = append(filtered, r)
		}
	}
	return filtered
}
