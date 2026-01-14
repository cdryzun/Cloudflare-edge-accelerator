// Package utils provides utility functions for the application.
package utils

import (
	"fmt"
	"net"
	"regexp"
	"strings"
)

// domainRegex validates domain names according to RFC 1035.
var domainRegex = regexp.MustCompile(`^([a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?\.)+[a-zA-Z]{2,}$`)

// ValidateDomain validates a domain name.
// Returns an error if the domain is invalid.
func ValidateDomain(domain string) error {
	if domain == "" {
		return fmt.Errorf("domain cannot be empty")
	}

	// Check length
	if len(domain) > 253 {
		return fmt.Errorf("domain name too long: %d characters (max 253)", len(domain))
	}

	// Check for injection attempts
	if strings.ContainsAny(domain, " \t\n\r;|&$`\\\"'") {
		return fmt.Errorf("domain contains invalid characters")
	}

	// Validate format
	if !domainRegex.MatchString(domain) {
		return fmt.Errorf("invalid domain format: %s", domain)
	}

	return nil
}

// ValidateDomains validates a list of domain names.
// Returns an error if any domain is invalid.
func ValidateDomains(domains []string) error {
	if len(domains) == 0 {
		return fmt.Errorf("at least one domain is required")
	}

	seen := make(map[string]bool)
	for _, domain := range domains {
		domain = strings.TrimSpace(domain)
		if domain == "" {
			continue
		}

		if seen[domain] {
			return fmt.Errorf("duplicate domain: %s", domain)
		}
		seen[domain] = true

		if err := ValidateDomain(domain); err != nil {
			return err
		}
	}

	return nil
}

// ValidateIP validates an IP address.
// Returns an error if the IP is invalid.
func ValidateIP(ip string) error {
	if ip == "" {
		return fmt.Errorf("IP address cannot be empty")
	}

	parsed := net.ParseIP(ip)
	if parsed == nil {
		return fmt.Errorf("invalid IP address: %s", ip)
	}

	return nil
}

// ValidateCronSpec validates a cron specification.
// This is a basic validation - the actual cron library will do more thorough validation.
func ValidateCronSpec(spec string) error {
	if spec == "" {
		return fmt.Errorf("cron specification cannot be empty")
	}

	// Check for injection attempts
	if strings.ContainsAny(spec, ";|&$`\\\"'") {
		return fmt.Errorf("cron specification contains invalid characters")
	}

	// Basic field count check (5 or 6 fields for standard cron)
	fields := strings.Fields(spec)
	if len(fields) < 5 || len(fields) > 6 {
		return fmt.Errorf("invalid cron specification: expected 5 or 6 fields, got %d", len(fields))
	}

	return nil
}

// ValidatePath validates a file path.
// Returns an error if the path contains potentially dangerous characters.
func ValidatePath(path string) error {
	if path == "" {
		return fmt.Errorf("path cannot be empty")
	}

	// Check for injection attempts
	if strings.ContainsAny(path, ";|&$`\\\"'\n\r\t") {
		return fmt.Errorf("path contains invalid characters")
	}

	// Check for path traversal
	if strings.Contains(path, "..") {
		return fmt.Errorf("path cannot contain '..'")
	}

	return nil
}
