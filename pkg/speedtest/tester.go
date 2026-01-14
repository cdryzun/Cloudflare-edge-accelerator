// Package speedtest provides Cloudflare speed test functionality.
package speedtest

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"time"
)

// SpeedTester defines the interface for speed testing.
type SpeedTester interface {
	// GetFastestIP returns the fastest Cloudflare IP address.
	GetFastestIP(ctx context.Context) (string, error)

	// GetValidFastestIP returns the fastest IP that is verified to work with the given domain.
	GetValidFastestIP(ctx context.Context, domain string, maxRetries int) (string, error)
}

// Result represents a speed test result.
type Result struct {
	IP            string
	Latency       time.Duration
	DownloadSpeed float64 // Mbps
	Timestamp     time.Time
}

// Tester implements SpeedTester using the CFST binary.
type Tester struct {
	manager   *CFSTManager
	args      []string
	stateDir  string
	blacklist *Blacklist
}

// NewTester creates a new speed tester.
func NewTester(manager *CFSTManager, args []string, stateDir string) *Tester {
	blacklist := NewBlacklist(stateDir)
	// Load existing blacklist
	if err := blacklist.Load(); err != nil {
		fmt.Printf("Warning: failed to load blacklist: %v\n", err)
	}

	return &Tester{
		manager:   manager,
		args:      args,
		stateDir:  stateDir,
		blacklist: blacklist,
	}
}

// GetFastestIP executes the CFST binary and returns the fastest IP.
func (t *Tester) GetFastestIP(ctx context.Context) (string, error) {
	// Ensure CFST is installed
	if err := t.manager.EnsureInstalled(ctx); err != nil {
		return "", err
	}

	// Execute CFST
	result, err := t.manager.Execute(ctx, t.args)
	if err != nil {
		return "", err
	}

	// Parse results to get the fastest IP
	return result.IP, nil
}

// GetValidFastestIP returns the fastest IP that is verified to work with the given domain.
// It will retry up to maxRetries times if the selected IP is not reachable.
func (t *Tester) GetValidFastestIP(ctx context.Context, domain string, maxRetries int) (string, error) {
	// Ensure CFST is installed
	if err := t.manager.EnsureInstalled(ctx); err != nil {
		return "", err
	}

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			fmt.Printf("Retry %d/%d: Running speed test again...\n", attempt, maxRetries)
		}

		// Execute CFST and get all results
		results, err := t.manager.ExecuteAll(ctx, t.args)
		if err != nil {
			return "", err
		}

		// Filter out blacklisted IPs
		originalCount := len(results)
		results = t.blacklist.FilterResults(results)
		if filteredCount := originalCount - len(results); filteredCount > 0 {
			fmt.Printf("Filtered out %d blacklisted IPs (%d remaining)\n", filteredCount, len(results))
		}

		if len(results) == 0 {
			return "", fmt.Errorf("no valid IPs found after blacklist filtering")
		}

		// Try each IP in order until we find one that works
		for _, result := range results {
			fmt.Printf("Validating IP %s for domain %s...\n", result.IP, domain)
			if ValidateIP(ctx, result.IP, domain, 443, 10*time.Second) {
				fmt.Printf("IP %s validated successfully\n", result.IP)
				return result.IP, nil
			}

			// Validation failed - add to blacklist permanently
			fmt.Printf("IP %s failed validation, adding to permanent blacklist\n", result.IP)
			t.blacklist.Add(result.IP, domain, "Failed validation")
			// Save blacklist immediately
			if err := t.blacklist.Save(); err != nil {
				fmt.Printf("Warning: failed to save blacklist: %v\n", err)
			}
		}

		fmt.Printf("All IPs from this run failed validation\n")
	}

	return "", fmt.Errorf("no valid IP found after %d retries (blacklisted %d IPs)", maxRetries, t.blacklist.Count())
}

// ValidateIP checks if an IP can successfully connect to the given domain via HTTPS.
func ValidateIP(ctx context.Context, ip, domain string, port int, timeout time.Duration) bool {
	// Create a custom dialer that connects to the specific IP
	dialer := &net.Dialer{
		Timeout: timeout,
	}

	// Create custom transport that uses our IP but sends the correct Host header
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			// Replace the address with our IP
			return dialer.DialContext(ctx, network, fmt.Sprintf("%s:%d", ip, port))
		},
		TLSClientConfig: &tls.Config{
			ServerName: domain, // SNI
		},
		DisableKeepAlives: true,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse // Don't follow redirects
		},
	}

	// Create request with correct Host header
	url := fmt.Sprintf("https://%s:%d/", domain, port)
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
	if err != nil {
		return false
	}

	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	// Any response (even 4xx) means the connection works
	// We just need to verify TLS handshake and connection succeed
	return true
}
