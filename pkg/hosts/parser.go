// Package hosts provides hosts file management functionality.
package hosts

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Entry represents a single hosts file entry.
type Entry struct {
	IP        string
	Hostnames []string
	Comment   string
}

// parseHostsFile parses the entire hosts file.
func (m *Manager) parseHostsFile() ([]Entry, error) {
	file, err := os.Open(m.hostsPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open hosts file: %w", err)
	}
	defer file.Close()

	var entries []Entry
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		entry, err := parseHostsLine(line)
		if err != nil {
			continue // Skip invalid lines
		}

		if entry != nil {
			entries = append(entries, *entry)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading hosts file: %w", err)
	}

	return entries, nil
}

// parseHostsLine parses a single hosts file line.
func parseHostsLine(line string) (*Entry, error) {
	// Handle inline comments
	commentIdx := strings.Index(line, "#")
	var comment string
	if commentIdx != -1 {
		comment = strings.TrimSpace(line[commentIdx+1:])
		line = strings.TrimSpace(line[:commentIdx])
	}

	if line == "" {
		return nil, nil // Empty after removing comment
	}

	// Split by whitespace
	fields := strings.Fields(line)
	if len(fields) < 2 {
		return nil, fmt.Errorf("invalid hosts line: %s", line)
	}

	return &Entry{
		IP:        fields[0],
		Hostnames: fields[1:],
		Comment:   comment,
	}, nil
}
