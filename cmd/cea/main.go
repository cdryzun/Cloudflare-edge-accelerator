// Cloudflare Edge Accelerator - A Go-based daemon service that automatically
// optimizes access to Cloudflare-hosted domains by discovering and maintaining
// the fastest Cloudflare edge IP addresses.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/pkg/config"
	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/pkg/daemon"
	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/pkg/dns"
	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/pkg/healthcheck"
	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/pkg/hook"
	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/pkg/hosts"
	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/pkg/optimizer"
	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/pkg/service"
	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/pkg/speedtest"
)

const version = "1.0.0"

func main() {
	// Define command line flags
	var (
		configFile       = flag.String("config", "", "Path to configuration file")
		domainsFlag      = flag.String("domains", "", "Comma-separated list of domains")
		cronFlag         = flag.String("cron", "", "Cron schedule (e.g., '0 */2 * * *')")
		runOnce          = flag.Bool("once", false, "Run optimization once and exit")
		showVersion      = flag.Bool("version", false, "Show version and exit")
		showHelp         = flag.Bool("help", false, "Show help message")
		installService   = flag.Bool("install", false, "安装为 systemd 服务")
		uninstallService = flag.Bool("uninstall", false, "卸载 systemd 服务")
	)

	flag.Parse()

	// Check for subcommand-style arguments (e.g., "cea install" or "cea uninstall")
	args := flag.Args()
	if len(args) > 0 {
		switch args[0] {
		case "install":
			*installService = true
		case "uninstall":
			*uninstallService = true
		case "help":
			*showHelp = true
		case "version":
			*showVersion = true
		}
	}

	if *showHelp {
		printUsage()
		os.Exit(0)
	}

	if *showVersion {
		fmt.Printf("Cloudflare Edge Accelerator v%s\n", version)
		os.Exit(0)
	}

	// Handle service uninstallation (before install, no config needed)
	if *uninstallService {
		if err := handleUninstall(); err != nil {
			fmt.Fprintf(os.Stderr, "卸载失败: %v\n", err)
			os.Exit(1)
		}
		os.Exit(0)
	}

	// Handle service installation
	if *installService {
		if err := handleInstall(); err != nil {
			fmt.Fprintf(os.Stderr, "安装失败: %v\n", err)
			os.Exit(1)
		}
		os.Exit(0)
	}

	// Load configuration
	cfg, err := config.Load(*configFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading configuration: %v\n", err)
		os.Exit(1)
	}

	// Override with command line flags
	if *domainsFlag != "" {
		cfg.Domains = parseDomains(*domainsFlag)
	}
	if *cronFlag != "" {
		cfg.CronSchedule = *cronFlag
	}

	// Validate required configuration
	if len(cfg.Domains) == 0 {
		fmt.Fprintf(os.Stderr, "Error: No domains configured. Use -domains flag or CEA_DOMAINS environment variable.\n")
		os.Exit(1)
	}

	// Setup logger
	logger := setupLogger(cfg.LogLevel, cfg.LogFormat)

	logger.Info("Cloudflare Edge Accelerator starting",
		"version", version,
		"domains", cfg.Domains,
		"schedule", cfg.CronSchedule,
	)

	// Create components
	dnsResolver := dns.NewResolver(5 * time.Second)
	hostsManager := hosts.NewManager(cfg.HostsPath, cfg.BackupPath)
	cfstManager := speedtest.NewCFSTManager(cfg.CFSTVersion, cfg.CFSTBinPath, cfg.StateDir, 5*time.Minute)
	tester := speedtest.NewTester(cfstManager, cfg.CFSTArgs, cfg.StateDir)
	state := optimizer.NewState(cfg.StateDir)

	// Load existing state
	if err := state.Load(); err != nil {
		logger.Warn("Failed to load state", "error", err)
	}

	// Create health checker
	healthChecker := healthcheck.NewChecker(logger)

	// Create health check config from main config
	healthCheckConfig := &optimizer.HealthCheckConfig{
		Enabled:      cfg.HealthCheckEnabled,
		Timeout:      cfg.HealthCheckTimeout,
		Threshold:    cfg.HealthCheckThreshold,
		RequestCount: cfg.HealthCheckRequestCount,
	}

	// Create hook runner for update notifications
	hookRunner := hook.NewRunner(cfg.UpdateHookDir, logger)
	if err := hookRunner.EnsureHookDir(); err != nil {
		logger.Warn("Failed to create hook directory", "error", err)
	}

	// Create hosts file watcher (created before optimizer so it can be passed in)
	// The callback will be set after optimizer is created
	var hostsWatcher *hosts.Watcher

	// Create optimizer
	opt := optimizer.NewOptimizer(
		cfg.Domains,
		dnsResolver,
		tester,
		hostsManager,
		nil, // hostsWatcher will be set later for daemon mode
		state,
		healthChecker,
		healthCheckConfig,
		hookRunner,
		logger,
	)

	ctx := context.Background()

	// Run once mode
	if *runOnce {
		logger.Info("Running in single optimization mode")
		if err := opt.Optimize(ctx); err != nil {
			logger.Error("Optimization failed", "error", err)
			os.Exit(1)
		}
		logger.Info("Optimization complete")
		os.Exit(0)
	}

	// Create scheduler and daemon
	scheduler := daemon.NewScheduler(logger)

	// Create hosts file watcher for detecting external changes (daemon mode only)
	hostsWatcher = hosts.NewWatcher(
		cfg.HostsPath,
		30*time.Second, // Check every 30 seconds
		opt.MergeHostnames,
		logger,
	)

	// Set watcher in optimizer for self-write detection
	opt.SetHostsWatcher(hostsWatcher)

	ctrl := daemon.NewController(opt, scheduler, hostsWatcher, cfg.CronSchedule, true, logger)

	// Start daemon
	if err := ctrl.Start(ctx); err != nil {
		if err != context.Canceled {
			logger.Error("Daemon error", "error", err)
			os.Exit(1)
		}
	}

	logger.Info("Cloudflare Edge Accelerator stopped")
}

// setupLogger creates a logger with the specified level and format.
func setupLogger(level, format string) *slog.Logger {
	var logLevel slog.Level
	switch strings.ToLower(level) {
	case "debug":
		logLevel = slog.LevelDebug
	case "info":
		logLevel = slog.LevelInfo
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{Level: logLevel}

	var handler slog.Handler
	if strings.ToLower(format) == "json" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	return slog.New(handler)
}

// parseDomains parses a comma or space separated list of domains.
func parseDomains(s string) []string {
	s = strings.ReplaceAll(s, ",", " ")
	fields := strings.Fields(s)
	result := make([]string, 0, len(fields))
	for _, f := range fields {
		f = strings.TrimSpace(f)
		if f != "" {
			result = append(result, f)
		}
	}
	return result
}

// printUsage prints the help message.
func printUsage() {
	fmt.Printf(`Cloudflare Edge Accelerator v%s

A daemon service that automatically optimizes access to Cloudflare-hosted
domains by discovering and maintaining the fastest Cloudflare edge IP addresses.

Usage:
  cea [options]

Options:
  -config string     Path to YAML configuration file
  -domains string    Comma-separated list of domains to accelerate
  -cron string       Cron schedule (default: "0 */2 * * *")
  -once              Run optimization once and exit
  -install           安装为 systemd 服务
  -uninstall         卸载 systemd 服务
  -version           Show version and exit
  -help              Show this help message

Environment Variables:
  CEA_DOMAINS                      Domains to accelerate (comma or space separated)
  CEA_CRON_SCHEDULE                Cron schedule for optimization
  CEA_CFST_VERSION                 CloudflareSpeedTest version (default: v2.3.4)
  CEA_CFST_BIN_PATH                Path to CFST binary (default: /var/lib/cea/cfst)
  CEA_HOSTS_PATH                   Path to hosts file (default: /etc/hosts)
  CEA_BACKUP_PATH                  Path for hosts backup (default: /etc/hosts.cea.backup)
  CEA_STATE_DIR                    State directory (default: /var/lib/cea)
  CEA_LOG_LEVEL                    Log level: debug, info, warn, error (default: info)
  CEA_LOG_FORMAT                   Log format: text, json (default: json)
  CEA_HEALTH_CHECK_ENABLED         Enable health check (default: true)
  CEA_HEALTH_CHECK_TIMEOUT         Health check timeout threshold (default: 1s)
  CEA_HEALTH_CHECK_THRESHOLD       Consecutive slow checks before optimization (default: 3)
  CEA_HEALTH_CHECK_REQUEST_COUNT   Requests per health check (default: 3)

Examples:
  # Run with domains from environment
  export CEA_DOMAINS="example.com cdn.example.com"
  cea

  # Run once with specific domains
  cea -once -domains "example.com,cdn.example.com"

  # Run as daemon with custom schedule (every hour)
  cea -domains "example.com" -cron "0 * * * *"

Service Management (支持 -install 或 install 两种形式):
  # 方式 1: 内联环境变量安装（推荐）
  CEA_DOMAINS="example.com cdn.example.com" sudo -E ./cea install

  # 方式 2: 先导出环境变量再安装
  export CEA_DOMAINS="example.com cdn.example.com"
  sudo -E ./cea install

  # 方式 3: 安装后编辑配置文件
  sudo ./cea install
  sudo vim /etc/cea/cea.env  # 设置 CEA_DOMAINS
  sudo systemctl start cea

  # 卸载服务
  sudo ./cea uninstall

  # 查看服务状态
  systemctl status cea

`, version)
}

// handleInstall handles the service installation command.
func handleInstall() error {
	svc, err := service.NewService()
	if err != nil {
		return err
	}

	// Get current binary path
	binaryPath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("获取二进制路径失败: %w", err)
	}

	// Load environment configuration
	env := loadCurrentEnv()

	config := &service.InstallConfig{
		BinaryPath:  binaryPath,
		InstallDir:  "/usr/local/bin",
		ConfigDir:   "/etc/cea",
		StateDir:    "/var/lib/cea",
		ServiceUser: "root",
		Env:         env,
	}

	return svc.Install(config)
}

// handleUninstall handles the service uninstallation command.
func handleUninstall() error {
	svc, err := service.NewService()
	if err != nil {
		return err
	}

	config := &service.UninstallConfig{
		Interactive: true, // Interactive uninstallation
	}

	return svc.Uninstall(config)
}

// loadCurrentEnv loads current environment configuration.
func loadCurrentEnv() map[string]string {
	env := make(map[string]string)

	// Try to load from .env file in current directory
	if _, err := os.Stat(".env"); err == nil {
		_ = config.LoadDotEnv(".env") // Ignore error, env vars are optional
	}

	// Read key environment variables from current shell
	envVars := []string{
		"CEA_DOMAINS",
		"CEA_CRON_SCHEDULE",
		"CEA_CFST_ARGS",
		"CEA_CFST_VERSION",
		"CEA_LOG_LEVEL",
		"CEA_LOG_FORMAT",
		"CEA_HEALTH_CHECK_ENABLED",
		"CEA_HEALTH_CHECK_TIMEOUT",
		"CEA_HEALTH_CHECK_THRESHOLD",
		"CEA_HEALTH_CHECK_REQUEST_COUNT",
	}

	fmt.Println("")
	fmt.Println("正在读取环境配置...")
	for _, key := range envVars {
		if val := os.Getenv(key); val != "" {
			env[key] = val
			fmt.Printf("✓ 捕获到 %s\n", key)
		}
	}

	if len(env) == 0 {
		fmt.Println("⚠️  未检测到任何环境变量配置")
		fmt.Println("")
		fmt.Println("提示: 安装时可以通过以下方式设置配置：")
		fmt.Println("  1. 内联环境变量（推荐）：")
		fmt.Println("     CEA_DOMAINS=\"example.com\" sudo -E ./cea -install")
		fmt.Println("")
		fmt.Println("  2. 先导出再安装：")
		fmt.Println("     export CEA_DOMAINS=\"example.com\"")
		fmt.Println("     sudo -E ./cea -install")
		fmt.Println("")
		fmt.Println("  3. 安装后编辑配置文件：")
		fmt.Println("     sudo vim /etc/cea/cea.env")
		fmt.Println("     sudo systemctl start cea")
	}

	return env
}
