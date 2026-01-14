#!/usr/bin/env bash
#
# Cloudflare Edge Accelerator - Installation Script
# This script downloads and installs the CEA daemon service.
#

set -e

# Configuration
CEA_VERSION="${CEA_VERSION:-1.0.0}"
CEA_INSTALL_DIR="${CEA_INSTALL_DIR:-/usr/local/bin}"
CEA_CONFIG_DIR="${CEA_CONFIG_DIR:-/etc/cea}"
CEA_STATE_DIR="${CEA_STATE_DIR:-/var/lib/cea}"
CEA_USER="${CEA_USER:-root}"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Logging functions
log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if running as root
check_root() {
    if [[ $EUID -ne 0 ]]; then
        log_error "This script must be run as root"
        exit 1
    fi
}

# Detect OS and architecture
detect_platform() {
    OS=$(uname -s | tr '[:upper:]' '[:lower:]')
    ARCH=$(uname -m)

    case "$ARCH" in
        x86_64) ARCH="amd64" ;;
        aarch64|arm64) ARCH="arm64" ;;
        i386|i686) ARCH="386" ;;
        *) log_error "Unsupported architecture: $ARCH"; exit 1 ;;
    esac

    case "$OS" in
        linux) ;;
        darwin) ;;
        *) log_error "Unsupported OS: $OS"; exit 1 ;;
    esac

    log_info "Detected platform: ${OS}_${ARCH}"
}

# Check dependencies
check_dependencies() {
    local deps=("curl" "tar")
    for dep in "${deps[@]}"; do
        if ! command -v "$dep" &> /dev/null; then
            log_error "Required dependency not found: $dep"
            exit 1
        fi
    done
}

# Create directories
create_directories() {
    log_info "Creating directories..."
    mkdir -p "$CEA_INSTALL_DIR"
    mkdir -p "$CEA_CONFIG_DIR"
    mkdir -p "$CEA_STATE_DIR"
}

# Install binary
install_binary() {
    log_info "Installing CEA binary..."

    # For now, build from source if binary not available
    if [[ -f "./cea" ]]; then
        cp "./cea" "$CEA_INSTALL_DIR/cea"
    elif [[ -f "./cmd/cea/cea" ]]; then
        cp "./cmd/cea/cea" "$CEA_INSTALL_DIR/cea"
    else
        log_warn "Binary not found, attempting to build from source..."
        if command -v go &> /dev/null; then
            go build -o "$CEA_INSTALL_DIR/cea" ./cmd/cea
        else
            log_error "Go compiler not found. Please build the binary first or install Go."
            exit 1
        fi
    fi

    chmod +x "$CEA_INSTALL_DIR/cea"
    log_info "Binary installed to $CEA_INSTALL_DIR/cea"
}

# Create systemd service
create_systemd_service() {
    if [[ ! -d "/etc/systemd/system" ]]; then
        log_warn "systemd not found, skipping service creation"
        return
    fi

    log_info "Creating systemd service..."

    cat > /etc/systemd/system/cea.service << EOF
[Unit]
Description=Cloudflare Edge Accelerator
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=$CEA_USER
ExecStart=$CEA_INSTALL_DIR/cea
Restart=on-failure
RestartSec=10
StandardOutput=journal
StandardError=journal

# Environment file (optional)
EnvironmentFile=-$CEA_CONFIG_DIR/cea.env

# Security settings
NoNewPrivileges=false
ProtectSystem=strict
ReadWritePaths=/etc/hosts $CEA_STATE_DIR $CEA_CONFIG_DIR

[Install]
WantedBy=multi-user.target
EOF

    # Create default environment file
    if [[ ! -f "$CEA_CONFIG_DIR/cea.env" ]]; then
        cat > "$CEA_CONFIG_DIR/cea.env" << EOF
# Cloudflare Edge Accelerator Configuration
# Uncomment and modify as needed

# Domains to accelerate (comma or space separated)
# CEA_DOMAINS="example.com cdn.example.com"

# Cron schedule (default: every 30 minutes)
# CEA_CRON_SCHEDULE="*/30 * * * *"

# Log level: debug, info, warn, error
CEA_LOG_LEVEL=info

# Log format: text, json
CEA_LOG_FORMAT=json

# State directory
CEA_STATE_DIR=$CEA_STATE_DIR
EOF
        chmod 600 "$CEA_CONFIG_DIR/cea.env"
    fi

    systemctl daemon-reload
    log_info "Systemd service created"
}

# Enable and start service
enable_service() {
    if [[ ! -d "/etc/systemd/system" ]]; then
        return
    fi

    log_info "Enabling CEA service..."
    systemctl enable cea.service

    # Only start if domains are configured
    if grep -q "^CEA_DOMAINS=" "$CEA_CONFIG_DIR/cea.env" 2>/dev/null; then
        log_info "Starting CEA service..."
        systemctl start cea.service
    else
        log_warn "Service not started: Please configure CEA_DOMAINS in $CEA_CONFIG_DIR/cea.env"
        log_warn "Then run: systemctl start cea"
    fi
}

# Main installation
main() {
    log_info "Cloudflare Edge Accelerator Installer"
    log_info "======================================"

    check_root
    detect_platform
    check_dependencies
    create_directories
    install_binary
    create_systemd_service
    enable_service

    log_info "======================================"
    log_info "Installation complete!"
    log_info ""
    log_info "Next steps:"
    log_info "1. Edit $CEA_CONFIG_DIR/cea.env and set CEA_DOMAINS"
    log_info "2. Run: systemctl start cea"
    log_info "3. Check status: systemctl status cea"
    log_info "4. View logs: journalctl -u cea -f"
}

main "$@"
