// Package dns provides DNS resolution functionality.
package dns

import (
	"context"
	"fmt"
	"net"
	"time"
)

// DNSResolver defines the interface for DNS resolution.
type DNSResolver interface {
	// Resolve resolves a domain name to its IP addresses.
	Resolve(ctx context.Context, domain string) ([]string, error)

	// ResolveFirst resolves the first domain in the list and returns one IP.
	ResolveFirst(ctx context.Context, domains []string) (string, error)
}

// Resolver implements DNSResolver using the standard library.
type Resolver struct {
	resolver *net.Resolver
	timeout  time.Duration
}

// NewResolver creates a new DNS resolver with the specified timeout.
func NewResolver(timeout time.Duration) *Resolver {
	if timeout == 0 {
		timeout = 5 * time.Second
	}

	return &Resolver{
		resolver: net.DefaultResolver,
		timeout:  timeout,
	}
}

// Resolve resolves a domain name to its IP addresses.
func (r *Resolver) Resolve(ctx context.Context, domain string) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	addrs, err := r.resolver.LookupHost(ctx, domain)
	if err != nil {
		return nil, fmt.Errorf("DNS lookup failed for %s: %w", domain, err)
	}

	if len(addrs) == 0 {
		return nil, fmt.Errorf("no IP addresses found for %s", domain)
	}

	// Filter to IPv4 addresses only
	var ipv4Addrs []string
	for _, addr := range addrs {
		ip := net.ParseIP(addr)
		if ip != nil && ip.To4() != nil {
			ipv4Addrs = append(ipv4Addrs, addr)
		}
	}

	if len(ipv4Addrs) == 0 {
		return nil, fmt.Errorf("no IPv4 addresses found for %s", domain)
	}

	return ipv4Addrs, nil
}

// ResolveFirst resolves the first domain in the list and returns one IP.
func (r *Resolver) ResolveFirst(ctx context.Context, domains []string) (string, error) {
	if len(domains) == 0 {
		return "", fmt.Errorf("no domains provided")
	}

	addrs, err := r.Resolve(ctx, domains[0])
	if err != nil {
		return "", err
	}

	return addrs[0], nil
}
