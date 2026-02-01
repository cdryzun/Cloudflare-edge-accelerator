package dns

import (
	"context"
	"testing"
	"time"
)

func TestNewResolver(t *testing.T) {
	tests := []struct {
		name        string
		timeout     time.Duration
		wantTimeout time.Duration
	}{
		{
			name:        "with custom timeout",
			timeout:     10 * time.Second,
			wantTimeout: 10 * time.Second,
		},
		{
			name:        "with zero timeout uses default",
			timeout:     0,
			wantTimeout: 5 * time.Second,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewResolver(tt.timeout)

			if r == nil {
				t.Fatal("NewResolver() returned nil")
			}

			if r.timeout != tt.wantTimeout {
				t.Errorf("NewResolver() timeout = %v, want %v", r.timeout, tt.wantTimeout)
			}

			if r.resolver == nil {
				t.Error("NewResolver() resolver is nil")
			}
		})
	}
}

func TestResolverResolveFirst_EmptyDomains(t *testing.T) {
	r := NewResolver(5 * time.Second)
	ctx := context.Background()

	_, err := r.ResolveFirst(ctx, []string{})

	if err == nil {
		t.Error("ResolveFirst() should return error for empty domains")
	}
}

func TestResolverResolve_Localhost(t *testing.T) {
	r := NewResolver(5 * time.Second)
	ctx := context.Background()

	// Test with localhost which should always resolve
	addrs, err := r.Resolve(ctx, "localhost")

	// Note: This test may behave differently on different systems
	// Some systems may not have localhost in DNS
	if err != nil {
		t.Skipf("Skipping test: localhost resolution failed: %v", err)
	}

	if len(addrs) == 0 {
		t.Error("Resolve() should return at least one address for localhost")
	}
}

func TestResolverResolve_InvalidDomain(t *testing.T) {
	r := NewResolver(2 * time.Second)
	ctx := context.Background()

	// Test with an invalid domain that should not resolve
	// Note: Some DNS servers may return results for invalid domains (DNS hijacking)
	// So we skip this test if it unexpectedly succeeds
	_, err := r.Resolve(ctx, "this-domain-should-not-exist-12345.invalid")

	if err == nil {
		t.Skip("Skipping test: DNS server may be hijacking NXDOMAIN responses")
	}
}

func TestResolverResolve_ContextCancellation(t *testing.T) {
	r := NewResolver(30 * time.Second)

	// Create a context that's already cancelled
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := r.Resolve(ctx, "example.com")

	if err == nil {
		t.Error("Resolve() should return error for cancelled context")
	}
}

func TestResolverResolveFirst_SingleDomain(t *testing.T) {
	r := NewResolver(5 * time.Second)
	ctx := context.Background()

	// Test with a well-known domain
	ip, err := r.ResolveFirst(ctx, []string{"cloudflare.com"})

	if err != nil {
		t.Skipf("Skipping test: DNS resolution failed: %v", err)
	}

	if ip == "" {
		t.Error("ResolveFirst() should return a non-empty IP")
	}
}
