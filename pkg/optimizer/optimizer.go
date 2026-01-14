// Package optimizer provides IP optimization orchestration.
package optimizer

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/pkg/dns"
	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/pkg/hosts"
	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/pkg/speedtest"
)

// IPOptimizer defines the interface for IP optimization.
type IPOptimizer interface {
	// Optimize performs a full IP optimization cycle.
	Optimize(ctx context.Context) error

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

// Optimizer implements IPOptimizer.
type Optimizer struct {
	domains      []string
	resolver     dns.DNSResolver
	tester       speedtest.SpeedTester
	hostsManager hosts.HostsManager
	state        *State
	logger       *slog.Logger
	status       *Status
}

// NewOptimizer creates a new IP optimizer.
func NewOptimizer(
	domains []string,
	resolver dns.DNSResolver,
	tester speedtest.SpeedTester,
	hostsManager hosts.HostsManager,
	state *State,
	logger *slog.Logger,
) *Optimizer {
	return &Optimizer{
		domains:      domains,
		resolver:     resolver,
		tester:       tester,
		hostsManager: hostsManager,
		state:        state,
		logger:       logger,
		status:       &Status{},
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

	// Run speed test to find fastest IP with validation
	o.logger.Info("")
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
	o.logger.Info("")
	o.logger.Info("[3/4] 检查 IP 是否需要更新...")
	if currentIP == fastestIP {
		o.logger.Info("✓ IP 未发生变化，无需更新", "ip", currentIP)
		o.status.LastOptimize = time.Now()
		return nil
	}

	o.logger.Info("检测到更优的 IP", "旧IP", currentIP, "新IP", fastestIP)

	// Backup hosts file before modifying
	o.logger.Info("正在备份 hosts 文件...")
	if err := o.hostsManager.Backup(); err != nil {
		o.logger.Warn("hosts 文件备份失败", "error", err)
		// Continue anyway - backup failure shouldn't block update
	} else {
		o.logger.Info("✓ hosts 文件已备份")
	}

	// Update hosts file
	o.logger.Info("")
	o.logger.Info("[4/4] 更新 hosts 文件...")
	if err := o.hostsManager.UpdateDomains(o.domains, fastestIP); err != nil {
		o.status.ErrorCount++
		o.status.LastError = err
		return fmt.Errorf("更新 hosts 文件失败: %w", err)
	}
	o.logger.Info("✓ hosts 文件更新成功")

	// Save state
	if o.state != nil {
		o.state.CurrentIP = fastestIP
		o.state.PreviousIP = currentIP
		o.state.LastUpdate = time.Now()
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

	o.logger.Info("")
	o.logger.Info("========================================")
	o.logger.Info("✓ IP 优选流程完成！")
	o.logger.Info("旧 IP", "ip", currentIP)
	o.logger.Info("新 IP", "ip", fastestIP)
	o.logger.Info("已更新域名", "domains", o.domains)
	o.logger.Info("========================================")

	return nil
}

// GetStatus returns the current optimization status.
func (o *Optimizer) GetStatus() *Status {
	return o.status
}
