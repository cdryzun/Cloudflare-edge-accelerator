// Package healthcheck provides health checking functionality for IP addresses.
package healthcheck

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"
)

// HealthChecker defines the interface for health checking.
type HealthChecker interface {
	// CheckIP performs a health check on the given IP address.
	// Returns average response time and error if any.
	CheckIP(ctx context.Context, ip string, domain string, requestCount int, timeout time.Duration) (time.Duration, error)
}

// Checker implements HealthChecker.
type Checker struct {
	logger *slog.Logger
}

// NewChecker creates a new health checker.
func NewChecker(logger *slog.Logger) *Checker {
	return &Checker{
		logger: logger,
	}
}

// CheckIP performs multiple HTTP GET requests to measure average response time.
func (c *Checker) CheckIP(ctx context.Context, ip string, domain string, requestCount int, timeout time.Duration) (time.Duration, error) {
	var totalDuration time.Duration
	successCount := 0

	for i := 0; i < requestCount; i++ {
		duration, err := c.singleCheck(ctx, ip, domain, timeout)
		if err != nil {
			c.logger.Debug("健康检查请求失败",
				"ip", ip,
				"domain", domain,
				"attempt", i+1,
				"error", err,
			)
			continue
		}
		totalDuration += duration
		successCount++
	}

	if successCount == 0 {
		return 0, fmt.Errorf("所有 %d 次健康检查请求均失败", requestCount)
	}

	avgDuration := totalDuration / time.Duration(successCount)
	c.logger.Debug("健康检查完成",
		"ip", ip,
		"domain", domain,
		"success_count", successCount,
		"total_requests", requestCount,
		"avg_response_time", avgDuration,
	)

	return avgDuration, nil
}

// singleCheck performs a single HTTP GET request and measures response time.
func (c *Checker) singleCheck(ctx context.Context, ip string, domain string, timeout time.Duration) (time.Duration, error) {
	dialer := &net.Dialer{
		Timeout: timeout,
	}

	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return dialer.DialContext(ctx, network, fmt.Sprintf("%s:443", ip))
		},
		TLSClientConfig: &tls.Config{
			ServerName: domain,
		},
		DisableKeepAlives: true,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	url := fmt.Sprintf("https://%s/", domain)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}

	startTime := time.Now()
	resp, err := client.Do(req)
	duration := time.Since(startTime)

	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	// Accept 2xx, 3xx, and 403 (Cloudflare challenge) as successful
	// 403 indicates the server is reachable but requires browser verification
	if (resp.StatusCode >= 200 && resp.StatusCode < 400) || resp.StatusCode == 403 {
		return duration, nil
	}

	return 0, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
}
