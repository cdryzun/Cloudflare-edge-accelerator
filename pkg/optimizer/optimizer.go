// Package optimizer provides IP optimization orchestration.
package optimizer

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/pkg/dns"
	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/pkg/healthcheck"
	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/pkg/hook"
	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/pkg/hosts"
	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/pkg/speedtest"
)

// IPOptimizer defines the interface for IP optimization.
type IPOptimizer interface {
	// Optimize performs a full IP optimization cycle.
	Optimize(ctx context.Context) error

	// MergeHostnames performs hostname detection and merge without speed test.
	MergeHostnames(ctx context.Context) error

	// SetHostsWatcher sets the hosts file watcher for self-write detection.
	SetHostsWatcher(watcher *hosts.Watcher)

	// GetStatus returns the current optimization status.
	GetStatus() *Status
}

// Status represents the current optimization status.
type Status struct {
	Running      bool
	LastOptimize time.Time
	CurrentIP    string
	PreviousIP   string
	NextRun      time.Time
	ErrorCount   int
	LastError    error
}

// HealthCheckConfig holds health check configuration.
type HealthCheckConfig struct {
	Enabled      bool
	Timeout      time.Duration
	Threshold    int // consecutive slow checks before optimization
	RequestCount int
}

// Optimizer implements IPOptimizer.
type Optimizer struct {
	domains           []string
	resolver          dns.DNSResolver
	tester            speedtest.SpeedTester
	hostsManager      hosts.HostsManager
	hostsWatcher      *hosts.Watcher
	state             *State
	healthChecker     healthcheck.HealthChecker
	healthCheckConfig *HealthCheckConfig
	hookRunner        *hook.Runner
	logger            *slog.Logger
	status            *Status
}

// NewOptimizer creates a new IP optimizer.
func NewOptimizer(
	domains []string,
	resolver dns.DNSResolver,
	tester speedtest.SpeedTester,
	hostsManager hosts.HostsManager,
	hostsWatcher *hosts.Watcher,
	state *State,
	healthChecker healthcheck.HealthChecker,
	healthCheckConfig *HealthCheckConfig,
	hookRunner *hook.Runner,
	logger *slog.Logger,
) *Optimizer {
	return &Optimizer{
		domains:           domains,
		resolver:          resolver,
		tester:            tester,
		hostsManager:      hostsManager,
		hostsWatcher:      hostsWatcher,
		state:             state,
		healthChecker:     healthChecker,
		healthCheckConfig: healthCheckConfig,
		hookRunner:        hookRunner,
		logger:            logger,
		status:            &Status{},
	}
}

// Optimize performs a full IP optimization cycle.
func (o *Optimizer) Optimize(ctx context.Context) error {
	o.status.Running = true
	defer func() {
		o.status.Running = false
	}()

	o.logger.Info("========================================")
	o.logger.Info("开始 IP 优选流程", "domains", o.domains)
	o.logger.Info("========================================")

	// Get current IP from hosts file
	o.logger.Info("[1/4] 读取当前 hosts 文件配置...")
	currentIP, err := o.hostsManager.GetCurrentIP(o.domains)
	if err != nil {
		o.logger.Warn("无法从 hosts 文件读取当前 IP", "error", err)
	} else if currentIP != "" {
		o.logger.Info("当前 hosts 配置的 IP", "ip", currentIP)
	} else {
		o.logger.Info("hosts 文件中未配置任何 IP")
	}
	o.status.CurrentIP = currentIP

	// Perform health check if current IP exists and health check is enabled
	if currentIP != "" && o.healthCheckConfig.Enabled {
		o.logger.Info("[1.5/4] 执行当前 IP 健康检查...")

		shouldSkipOptimization, healthErr := o.performHealthCheck(ctx, currentIP)
		if healthErr != nil {
			o.logger.Warn("健康检查失败", "error", healthErr)
			// Continue with optimization on health check failure
		} else if shouldSkipOptimization {
			o.logger.Info("✓ 当前 IP 健康，跳过本次优化")
			o.status.LastOptimize = time.Now()

			// Reset slow check counter and save state
			if o.state != nil {
				o.state.ResetSlowCheckCounter()
				if saveErr := o.state.Save(); saveErr != nil {
					o.logger.Warn("状态保存失败", "error", saveErr)
				}
			}

			return nil
		}

		o.logger.Info("当前 IP 响应慢，继续执行优化流程",
			"consecutive_slow_checks", o.state.ConsecutiveSlowChecks,
			"threshold", o.healthCheckConfig.Threshold,
		)
	}

	// Run speed test to find fastest IP with validation
	o.logger.Info("[2/4] 执行 Cloudflare IP 速度测试...")
	o.logger.Info("正在扫描最优 Cloudflare 边缘节点，这可能需要 1-3 分钟")
	o.logger.Info("扫描过程中会测试大量 IP 地址的延迟和下载速度")

	// Use first domain for validation
	validationDomain := o.domains[0]
	fastestIP, err := o.tester.GetValidFastestIP(ctx, validationDomain, 3)
	if err != nil {
		o.status.ErrorCount++
		o.status.LastError = err
		return fmt.Errorf("IP 优选失败: %w", err)
	}

	o.logger.Info("✓ 速度测试完成", "最优IP", fastestIP, "验证域名", validationDomain)

	// Check if IP changed
	o.logger.Info("[3/4] 检查 IP 是否需要更新...")
	if currentIP == fastestIP {
		o.logger.Info("✓ IP 未发生变化，无需更新", "ip", currentIP)
		o.status.LastOptimize = time.Now()
		return nil
	}

	o.logger.Info("检测到更优的 IP", "旧IP", currentIP, "新IP", fastestIP)

	// Backup hosts file before modifying
	o.logger.Info("正在备份 hosts 文件...")
	if backupErr := o.hostsManager.Backup(); backupErr != nil {
		o.logger.Warn("hosts 文件备份失败", "error", backupErr)
		// Continue anyway - backup failure shouldn't block update
	} else {
		o.logger.Info("✓ hosts 文件已备份")
	}

	// Update hosts file with merge support
	o.logger.Info("[4/4] 更新 hosts 文件...")

	// Get previously merged hostnames from state
	var mergedHostnames []string
	if o.state != nil {
		mergedHostnames = o.state.MergedHostnames
	}

	// Mark self-write to prevent watcher from triggering on our own changes
	if o.hostsWatcher != nil {
		o.hostsWatcher.MarkSelfWrite()
	}

	// Call the merge-aware update method
	newMergedHostnames, err := o.hostsManager.UpdateDomainsWithMerge(
		o.domains, currentIP, fastestIP, mergedHostnames)
	if err != nil {
		o.status.ErrorCount++
		o.status.LastError = err
		return fmt.Errorf("更新 hosts 文件失败: %w", err)
	}

	// Update watcher checksum after successful write
	if o.hostsWatcher != nil {
		o.hostsWatcher.UpdateChecksum()
	}

	// Log merged hostnames if any
	if len(newMergedHostnames) > 0 {
		o.logger.Info("✓ 已合并用户添加的域名", "merged_hostnames", newMergedHostnames)
	}
	o.logger.Info("✓ hosts 文件更新成功")

	// Save state
	if o.state != nil {
		o.state.CurrentIP = fastestIP
		o.state.PreviousIP = currentIP
		o.state.LastUpdate = time.Now()
		o.state.MergedHostnames = newMergedHostnames
		// Reset slow check counter after successful optimization
		o.state.ResetSlowCheckCounter()
		if err := o.state.Save(); err != nil {
			o.logger.Warn("状态保存失败", "error", err)
		} else {
			o.logger.Info("✓ 状态已保存")
		}
	}

	// Update status
	o.status.PreviousIP = currentIP
	o.status.CurrentIP = fastestIP
	o.status.LastOptimize = time.Now()
	o.status.ErrorCount = 0
	o.status.LastError = nil

	o.logger.Info("========================================")
	o.logger.Info("✓ IP 优选流程完成！")
	o.logger.Info("旧 IP", "ip", currentIP)
	o.logger.Info("新 IP", "ip", fastestIP)
	o.logger.Info("已更新域名", "domains", o.domains)
	o.logger.Info("========================================")

	// Run update hooks asynchronously
	if o.hookRunner != nil {
		o.hookRunner.RunHooks(ctx, &hook.UpdateInfo{
			OldIP:    currentIP,
			NewIP:    fastestIP,
			Domains:  o.domains,
			UpdateAt: time.Now(),
		})
	}

	return nil
}

// GetStatus returns the current optimization status.
func (o *Optimizer) GetStatus() *Status {
	return o.status
}

// SetHostsWatcher sets the hosts file watcher for self-write detection.
func (o *Optimizer) SetHostsWatcher(watcher *hosts.Watcher) {
	o.hostsWatcher = watcher
}

// performHealthCheck performs a health check on the current IP.
// Returns true if optimization should be skipped (IP is healthy).
func (o *Optimizer) performHealthCheck(ctx context.Context, currentIP string) (bool, error) {
	// Use first domain for health check
	testDomain := o.domains[0]

	o.logger.Info("正在测试当前 IP 响应时间",
		"ip", currentIP,
		"domain", testDomain,
		"request_count", o.healthCheckConfig.RequestCount,
		"timeout", o.healthCheckConfig.Timeout,
	)

	avgResponseTime, err := o.healthChecker.CheckIP(
		ctx,
		currentIP,
		testDomain,
		o.healthCheckConfig.RequestCount,
		o.healthCheckConfig.Timeout,
	)

	if err != nil {
		o.logger.Warn("健康检查请求失败", "error", err)

		// Health check failed - increment counter and record
		if o.state != nil {
			o.state.IncrementSlowCheckCounter()
			o.state.RecordHealthCheck("failed", 0)

			if o.state.ConsecutiveSlowChecks >= o.healthCheckConfig.Threshold {
				o.logger.Info("健康检查连续失败，触发优化",
					"consecutive_failures", o.state.ConsecutiveSlowChecks,
				)
				return false, nil // Don't skip - trigger optimization
			}
		}

		return true, err // Skip optimization but return error
	}

	o.logger.Info("健康检查完成",
		"avg_response_time_ms", avgResponseTime.Milliseconds(),
		"timeout_threshold_ms", o.healthCheckConfig.Timeout.Milliseconds(),
	)

	// Check if response time exceeds threshold
	if avgResponseTime > o.healthCheckConfig.Timeout {
		o.logger.Warn("当前 IP 响应时间超过阈值",
			"avg_response_time_ms", avgResponseTime.Milliseconds(),
			"threshold_ms", o.healthCheckConfig.Timeout.Milliseconds(),
		)

		// Increment slow check counter
		if o.state != nil {
			o.state.IncrementSlowCheckCounter()
			o.state.RecordHealthCheck("slow", avgResponseTime)
			if err := o.state.Save(); err != nil {
				o.logger.Warn("状态保存失败", "error", err)
			}

			// Check if we've reached threshold
			if o.state.ConsecutiveSlowChecks >= o.healthCheckConfig.Threshold {
				o.logger.Info("连续慢速检查次数达到阈值，触发优化",
					"consecutive_slow_checks", o.state.ConsecutiveSlowChecks,
					"threshold", o.healthCheckConfig.Threshold,
				)
				return false, nil // Don't skip - trigger optimization
			}

			o.logger.Info("连续慢速检查次数未达到阈值，跳过优化",
				"consecutive_slow_checks", o.state.ConsecutiveSlowChecks,
				"threshold", o.healthCheckConfig.Threshold,
			)
		}

		return true, nil // Skip optimization for now
	}

	// IP is healthy - reset counter
	o.logger.Info("✓ 当前 IP 响应正常", "avg_response_time_ms", avgResponseTime.Milliseconds())

	if o.state != nil {
		o.state.ResetSlowCheckCounter()
		o.state.RecordHealthCheck("healthy", avgResponseTime)
		if err := o.state.Save(); err != nil {
			o.logger.Warn("状态保存失败", "error", err)
		}
	}

	return true, nil // Skip optimization - IP is healthy
}

// MergeHostnames performs hostname detection and merge without speed test.
// This is called when external changes to hosts file are detected.
func (o *Optimizer) MergeHostnames(ctx context.Context) error {
	o.logger.Info("检测到 hosts 文件外部变化，执行域名合并检查...")

	// Get current IP from state (the IP we're managing)
	var currentIP string
	if o.state != nil {
		currentIP = o.state.CurrentIP
	}

	if currentIP == "" {
		// Try to get from hosts file
		var err error
		currentIP, err = o.hostsManager.GetCurrentIP(o.domains)
		if err != nil {
			o.logger.Warn("无法获取当前 IP", "error", err)
			return nil // Not an error - just nothing to merge
		}
	}

	if currentIP == "" {
		o.logger.Debug("当前无管理的 IP，跳过合并检查")
		return nil
	}

	// Get previously merged hostnames from state
	var mergedHostnames []string
	if o.state != nil {
		mergedHostnames = o.state.MergedHostnames
	}

	// Mark self-write to prevent recursive triggering
	if o.hostsWatcher != nil {
		o.hostsWatcher.MarkSelfWrite()
	}

	// Perform merge check - this will detect any new user-added hostnames
	newMergedHostnames, err := o.hostsManager.UpdateDomainsWithMerge(
		o.domains, currentIP, currentIP, mergedHostnames)
	if err != nil {
		return fmt.Errorf("域名合并失败: %w", err)
	}

	// Update watcher checksum after write
	if o.hostsWatcher != nil {
		o.hostsWatcher.UpdateChecksum()
	}

	// Check if merged hostnames changed
	if !stringSliceEqual(mergedHostnames, newMergedHostnames) {
		if len(newMergedHostnames) > 0 {
			o.logger.Info("✓ 已合并用户添加的域名", "merged_hostnames", newMergedHostnames)
		} else if len(mergedHostnames) > 0 {
			o.logger.Info("✓ 用户域名已被移除，已清理合并列表")
		}

		// Save updated state
		if o.state != nil {
			o.state.MergedHostnames = newMergedHostnames
			if err := o.state.Save(); err != nil {
				o.logger.Warn("状态保存失败", "error", err)
			}
		}
	} else {
		o.logger.Debug("域名列表无变化")
	}

	return nil
}

// stringSliceEqual compares two string slices for equality.
func stringSliceEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
