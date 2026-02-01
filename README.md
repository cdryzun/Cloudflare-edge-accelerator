# Cloudflare Edge Accelerator

English | [简体中文](README_zh-CN.md)

A Go-based daemon service that optimizes access to Cloudflare-hosted domains by automatically discovering and maintaining the fastest Cloudflare edge IP addresses.

## Features

- 🚀 **Auto Optimization** - Periodically tests Cloudflare IPs and automatically updates to the fastest node
- 🔄 **Daemon Mode** - Background daemon with cron-based scheduling
- 📦 **One-Click Install** - Supports one-click installation script and systemd service management
- 🔧 **Flexible Configuration** - Supports environment variables, .env files, and YAML configuration
- 🛡️ **Safe & Reliable** - Atomic file operations, automatic backup, graceful degradation

## Quick Start

### Installation

#### Method 1: One-Click Install Script (Recommended)

```bash
# Download and install the latest version
curl -fsSL https://gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/-/raw/main/scripts/get-cea.sh | bash

# Or with custom domains
curl -fsSL https://gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/-/raw/main/scripts/get-cea.sh | CEA_DOMAINS="example.com,cdn.example.com" bash
```

#### Method 2: Build from Source and Install as systemd Service

**Install with inline environment variables:**

```bash
# Download or build the binary
git clone https://github.com/yangzun2/cloudflare-edge-accelerator.git
cd cloudflare-edge-accelerator
go build -o bin/cea ./cmd/cea

# One-click install (use -E to preserve environment variables)
CEA_DOMAINS="example.com,cdn.example.com" sudo -E ./bin/cea -install
```

**Or export environment variables first:**

```bash
export CEA_DOMAINS="example.com,cdn.example.com"
export CEA_CRON_SCHEDULE="0 */2 * * *"  # Optional: run every 2 hours
sudo -E ./bin/cea -install
```

**The service will start automatically and be enabled at boot.**

#### Method 3: Install Service First, Configure Later

```bash
# Install the service
sudo ./bin/cea -install

# Edit configuration file
sudo vim /etc/cea/cea.env

# Set CEA_DOMAINS environment variable, e.g.:
# CEA_DOMAINS="example.com,cdn.example.com"

# Start the service
sudo systemctl start cea
```

#### Method 4: Manual Run (Without Service Installation)

```bash
# Single optimization run
./bin/cea -once -domains "example.com,cdn.example.com"

# Daemon mode (current terminal)
./bin/cea -domains "example.com,cdn.example.com"
```

### Uninstall

```bash
# One-click uninstall (interactive)
sudo ./bin/cea -uninstall

# The uninstall process will ask:
# - Whether to restore hosts file backup
# - Whether to delete configuration and state files
```

## Usage

### Command Line Options

```
Usage:
  cea [options]

Options:
  -config string     Path to YAML configuration file
  -domains string    Comma-separated list of domains to accelerate
  -cron string       Cron schedule expression (default: "0 */2 * * *")
  -once              Run optimization once and exit
  -install           Install as systemd service
  -uninstall         Uninstall systemd service
  -version           Show version information
  -help              Show help information
```

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `CEA_DOMAINS` | Domains to accelerate (comma or space separated) | - |
| `CEA_CRON_SCHEDULE` | Cron schedule expression | `0 */2 * * *` |
| `CEA_CFST_VERSION` | CloudflareSpeedTest version | `v2.3.4` |
| `CEA_CFST_BIN_PATH` | CFST binary path | `/var/lib/cea/cfst` |
| `CEA_HOSTS_PATH` | Hosts file path | `/etc/hosts` |
| `CEA_BACKUP_PATH` | Hosts backup path | `/etc/hosts.cea.backup` |
| `CEA_STATE_DIR` | State directory | `/var/lib/cea` |
| `CEA_LOG_LEVEL` | Log level (debug/info/warn/error) | `info` |
| `CEA_LOG_FORMAT` | Log format (text/json) | `json` |

### Configuration File

Create a `.env` file:

```bash
# Cloudflare Edge Accelerator Configuration
CEA_DOMAINS="example.com,cdn.example.com"
CEA_CRON_SCHEDULE="0 */2 * * *"
CEA_LOG_LEVEL=info
CEA_LOG_FORMAT=json
```

Or use a YAML configuration file:

```yaml
domains:
  - example.com
  - cdn.example.com
cron_schedule: "0 */2 * * *"
log_level: info
log_format: json
```

## Systemd Service Management

After installation, CEA runs as a systemd service:

### Basic Commands

```bash
# Check service status
sudo systemctl status cea

# Start service
sudo systemctl start cea

# Stop service
sudo systemctl stop cea

# Restart service
sudo systemctl restart cea

# View real-time logs
journalctl -u cea -f

# View recent logs
journalctl -u cea -n 100
```

### Service Configuration

Key file locations after installation:

- **Service file**: `/etc/systemd/system/cea.service`
- **Configuration file**: `/etc/cea/cea.env`
- **Binary file**: `/usr/local/bin/cea`
- **State directory**: `/var/lib/cea/`
- **Hosts backup**: `/etc/hosts.cea.backup`

### Modify Configuration

```bash
# Edit configuration file
sudo vim /etc/cea/cea.env

# Reload and restart service
sudo systemctl daemon-reload
sudo systemctl restart cea
```

### Auto-Start at Boot

```bash
# Enable auto-start (already enabled during installation)
sudo systemctl enable cea

# Disable auto-start
sudo systemctl disable cea
```

## Project Structure

```
.
├── cmd/
│   └── cea/
│       └── main.go              # Program entry point
├── pkg/
│   ├── config/                  # Configuration management
│   ├── daemon/                  # Daemon controller
│   ├── dns/                     # DNS resolution
│   ├── hosts/                   # Hosts file management
│   ├── optimizer/               # IP optimization orchestration
│   ├── service/                 # systemd service management
│   │   ├── service.go          # Service interface definition
│   │   ├── systemd.go          # systemd implementation
│   │   ├── install.go          # Installation workflow
│   │   ├── uninstall.go        # Uninstallation workflow
│   │   └── templates.go        # Configuration templates
│   └── speedtest/               # Speed test integration
│       ├── cfst_manager.go     # CFST management
│       ├── tester.go           # Test execution
│       └── blacklist.go        # IP blacklist
├── internal/
│   └── utils/                   # Internal utility functions
├── scripts/
│   ├── install.sh               # Install script (deprecated)
│   ├── uninstall.sh             # Uninstall script (deprecated)
│   └── cfst_hosts.sh            # Reference implementation
└── README.md
```

## How It Works

1. **Initialization Phase**
   - Load configuration (environment variables > .env file > YAML config > defaults)
   - Check and download CloudflareSpeedTest tool

2. **Optimization Workflow**
   - Run CFST to find the fastest Cloudflare IP
   - Backup current hosts file
   - Atomically update domain mappings in hosts file
   - Persist state information

3. **Daemon Process**
   - Execute optimization on cron schedule
   - Support graceful shutdown and signal handling
   - Automatic error recovery and retry

## Contributing

Please read [CONTRIBUTING.md](CONTRIBUTING.md) for details on our code of conduct and the process for submitting pull requests.

## Acknowledgments

- [CloudflareSpeedTest](https://github.com/XIU2/CloudflareSpeedTest) - Cloudflare IP speed test tool

## License

MIT License
