#!/usr/bin/env bash
#
# Cloudflare Edge Accelerator - Uninstallation Script
# This script removes the CEA daemon service and cleans up configuration.
#

set -e

# Configuration
CEA_INSTALL_DIR="${CEA_INSTALL_DIR:-/usr/local/bin}"
CEA_CONFIG_DIR="${CEA_CONFIG_DIR:-/etc/cea}"
CEA_STATE_DIR="${CEA_STATE_DIR:-/var/lib/cea}"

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

# Stop and disable service
stop_service() {
    if [[ -f "/etc/systemd/system/cea.service" ]]; then
        log_info "Stopping CEA service..."
        systemctl stop cea.service 2>/dev/null || true

        log_info "Disabling CEA service..."
        systemctl disable cea.service 2>/dev/null || true

        log_info "Removing systemd service file..."
        rm -f /etc/systemd/system/cea.service
        systemctl daemon-reload
    fi
}

# Remove binary
remove_binary() {
    if [[ -f "$CEA_INSTALL_DIR/cea" ]]; then
        log_info "Removing binary..."
        rm -f "$CEA_INSTALL_DIR/cea"
    fi
}

# Restore hosts file
restore_hosts() {
    local backup_path="/etc/hosts.cea.backup"

    if [[ -f "$backup_path" ]]; then
        read -p "Restore hosts file from backup? [y/N] " -n 1 -r
        echo
        if [[ $REPLY =~ ^[Yy]$ ]]; then
            log_info "Restoring hosts file..."
            cp "$backup_path" /etc/hosts
            log_info "Hosts file restored"
        fi
    fi
}

# Remove configuration and state
remove_config() {
    read -p "Remove configuration and state files? [y/N] " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        if [[ -d "$CEA_CONFIG_DIR" ]]; then
            log_info "Removing configuration directory..."
            rm -rf "$CEA_CONFIG_DIR"
        fi

        if [[ -d "$CEA_STATE_DIR" ]]; then
            log_info "Removing state directory..."
            rm -rf "$CEA_STATE_DIR"
        fi

        # Remove backup file
        rm -f /etc/hosts.cea.backup
    else
        log_info "Configuration preserved at $CEA_CONFIG_DIR"
        log_info "State preserved at $CEA_STATE_DIR"
    fi
}

# Main uninstallation
main() {
    log_info "Cloudflare Edge Accelerator Uninstaller"
    log_info "========================================"

    check_root

    read -p "Are you sure you want to uninstall CEA? [y/N] " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        log_info "Uninstallation cancelled"
        exit 0
    fi

    stop_service
    remove_binary
    restore_hosts
    remove_config

    log_info "========================================"
    log_info "Uninstallation complete!"
}

main "$@"
