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
	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/pkg/hosts"
	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/pkg/optimizer"
	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/pkg/speedtest"
)

const version = "1.0.0"

func main() {
	// Define command line flags
	var (
		configFile  = flag.String("config", "", "Path to configuration file")
		domainsFlag = flag.String("domains", "", "Comma-separated list of domains")
		cronFlag    = flag.String("cron", "", "Cron schedule (e.g., '*/30 * * * *')")
		runOnce     = flag.Bool("once", false, "Run optimization once and exit")
		showVersion = flag.Bool("version", false, "Show version and exit")
		showHelp    = flag.Bool("help", false, "Show help message")
	)

	flag.Parse()

	if *showHelp {
		printUsage()
		os.Exit(0)
	}

	if *showVersion {
		fmt.Printf("Cloudflare Edge Accelerator v%s\n", version)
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

	// Create optimizer
	opt := optimizer.NewOptimizer(
		cfg.Domains,
		dnsResolver,
		tester,
		hostsManager,
		state,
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
	ctrl := daemon.NewController(opt, scheduler, cfg.CronSchedule, true, logger)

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
  -cron string       Cron schedule (default: "*/30 * * * *")
  -once              Run optimization once and exit
  -version           Show version and exit
  -help              Show this help message

Environment Variables:
  CEA_DOMAINS        Domains to accelerate (comma or space separated)
  CEA_CRON_SCHEDULE  Cron schedule for optimization
  CEA_CFST_VERSION   CloudflareSpeedTest version (default: v2.3.4)
  CEA_CFST_BIN_PATH  Path to CFST binary (default: /usr/local/bin/cfst)
  CEA_HOSTS_PATH     Path to hosts file (default: /etc/hosts)
  CEA_BACKUP_PATH    Path for hosts backup (default: /etc/hosts.cea.backup)
  CEA_STATE_DIR      State directory (default: /var/lib/cea)
  CEA_LOG_LEVEL      Log level: debug, info, warn, error (default: info)
  CEA_LOG_FORMAT     Log format: text, json (default: json)

Examples:
  # Run with domains from environment
  export CEA_DOMAINS="example.com cdn.example.com"
  cea

  # Run once with specific domains
  cea -once -domains "example.com,cdn.example.com"

  # Run as daemon with custom schedule (every hour)
  cea -domains "example.com" -cron "0 * * * *"

`, version)
}
