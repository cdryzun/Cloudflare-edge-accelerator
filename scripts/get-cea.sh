#!/usr/bin/env bash
#
# Cloudflare Edge Accelerator - One-Click Installation Script
# Downloads and installs CEA from GitLab Release
#
# Usage:
#   curl -fsSL https://gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/-/raw/main/scripts/get-cea.sh | bash
#   curl -fsSL ... | bash -s -- --version v1.0.0
#   curl -fsSL ... | CEA_DOMAINS="example.com" bash
#

set -e

# Configuration
GITLAB_URL="https://gitlab.treesir.pub"
PROJECT_PATH="treesir.org/cloudflare-edge-accelerator"
PROJECT_ID="treesir.org%2Fcloudflare-edge-accelerator"
BINARY_NAME="cea"

# Default environment
CEA_DOMAINS="${CEA_DOMAINS:-gitlab.treesir.pub}"
CEA_INSTALL_DIR="${CEA_INSTALL_DIR:-/usr/local/bin}"
CEA_CONFIG_DIR="${CEA_CONFIG_DIR:-/etc/cea}"
CEA_STATE_DIR="${CEA_STATE_DIR:-/var/lib/cea}"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# Logging functions
log_info() { printf "${GREEN}[INFO]${NC} %s\n" "$1"; }
log_warn() { printf "${YELLOW}[WARN]${NC} %s\n" "$1"; }
log_error() { printf "${RED}[ERROR]${NC} %s\n" "$1"; }
log_step() { printf "${BLUE}[STEP]${NC} %s\n" "$1"; }

# Print usage
usage() {
    cat << EOF
Cloudflare Edge Accelerator 一键安装脚本

用法:
    $0 [选项]

选项:
    -v, --version VERSION   指定安装版本 (例如: v1.0.0)，默认安装最新版本
    -d, --domains DOMAINS   设置 CEA_DOMAINS (默认: gitlab.treesir.pub)
    -h, --help              显示帮助信息

环境变量:
    CEA_DOMAINS             要加速的域名 (默认: gitlab.treesir.pub)
    CEA_INSTALL_DIR         安装目录 (默认: /usr/local/bin)
    CEA_CONFIG_DIR          配置目录 (默认: /etc/cea)
    CEA_STATE_DIR           状态目录 (默认: /var/lib/cea)

示例:
    # 安装最新版本
    curl -fsSL URL | bash

    # 安装指定版本
    curl -fsSL URL | bash -s -- -v v1.0.0

    # 自定义域名
    curl -fsSL URL | CEA_DOMAINS="example.com cdn.example.com" bash
EOF
    exit 0
}

# Parse arguments
parse_args() {
    VERSION=""
    while [[ $# -gt 0 ]]; do
        case $1 in
            -v|--version)
                VERSION="$2"
                shift 2
                ;;
            -d|--domains)
                CEA_DOMAINS="$2"
                shift 2
                ;;
            -h|--help)
                usage
                ;;
            *)
                log_error "未知选项: $1"
                usage
                ;;
        esac
    done
}

# Check if running as root
check_root() {
    if [[ $EUID -ne 0 ]]; then
        log_error "此脚本需要 root 权限运行"
        log_info "请使用: sudo bash 或 curl ... | sudo bash"
        exit 1
    fi
}

# Detect OS and architecture
detect_platform() {
    OS=$(uname -s | tr '[:upper:]' '[:lower:]')
    ARCH=$(uname -m)

    case "$ARCH" in
        x86_64)         ARCH="amd64" ;;
        aarch64|arm64)  ARCH="arm64" ;;
        *)              log_error "不支持的架构: $ARCH"; exit 1 ;;
    esac

    case "$OS" in
        linux)  ;;
        darwin) ;;
        *)      log_error "不支持的操作系统: $OS"; exit 1 ;;
    esac

    PLATFORM="${OS}_${ARCH}"
    log_info "检测到平台: $PLATFORM"
}

# Check dependencies
check_dependencies() {
    local missing=()
    for cmd in curl tar; do
        if ! command -v "$cmd" &> /dev/null; then
            missing+=("$cmd")
        fi
    done

    if [[ ${#missing[@]} -gt 0 ]]; then
        log_error "缺少依赖: ${missing[*]}"
        exit 1
    fi
}

# Get latest release version from GitLab API
get_latest_version() {
    log_step "获取最新版本信息..."

    local api_url="${GITLAB_URL}/api/v4/projects/${PROJECT_ID}/releases/permalink/latest"
    local response

    response=$(curl -fsSL "$api_url" 2>/dev/null) || {
        log_error "无法获取最新版本信息"
        log_info "API URL: $api_url"
        exit 1
    }

    # Extract tag_name from JSON response
    VERSION=$(echo "$response" | grep -o '"tag_name":"[^"]*"' | head -1 | cut -d'"' -f4)

    if [[ -z "$VERSION" ]]; then
        log_error "无法解析版本号"
        exit 1
    fi

    log_info "最新版本: $VERSION"
}

# Download and extract binary with SHA256 verification
download_binary() {
    local version="$VERSION"
    # Remove 'v' prefix if present for archive name
    local version_num="${version#v}"

    # Archive name format: cloudflare-edge-accelerator_1.0.0_linux_amd64.tar.gz
    local archive_name="cloudflare-edge-accelerator_${version_num}_${PLATFORM}.tar.gz"
    local checksum_name="cloudflare-edge-accelerator_${version_num}_checksums.txt"
    local download_url="${GITLAB_URL}/${PROJECT_PATH}/-/releases/${version}/downloads/${archive_name}"
    local checksum_url="${GITLAB_URL}/${PROJECT_PATH}/-/releases/${version}/downloads/${checksum_name}"

    log_step "下载 CEA ${version} (${PLATFORM})..."
    log_info "下载地址: $download_url"

    # Create temp directory
    local tmp_dir
    tmp_dir=$(mktemp -d)
    trap "rm -rf $tmp_dir" EXIT

    local archive_path="${tmp_dir}/${archive_name}"
    local checksum_path="${tmp_dir}/checksums.txt"

    # Download archive
    if ! curl -fsSL -o "$archive_path" "$download_url"; then
        log_error "下载失败"
        log_info "请检查版本号是否正确，或访问 Release 页面确认:"
        log_info "${GITLAB_URL}/${PROJECT_PATH}/-/releases"
        exit 1
    fi

    # Download and verify checksum
    log_step "验证文件完整性 (SHA256)..."
    if curl -fsSL -o "$checksum_path" "$checksum_url" 2>/dev/null; then
        # Extract expected checksum for our archive
        local expected_checksum
        expected_checksum=$(grep "${archive_name}" "$checksum_path" | awk '{print $1}')

        if [[ -n "$expected_checksum" ]]; then
            # Calculate actual checksum
            local actual_checksum
            if command -v sha256sum &> /dev/null; then
                actual_checksum=$(sha256sum "$archive_path" | awk '{print $1}')
            elif command -v shasum &> /dev/null; then
                actual_checksum=$(shasum -a 256 "$archive_path" | awk '{print $1}')
            else
                log_warn "未找到 sha256sum 或 shasum，跳过校验"
                actual_checksum="$expected_checksum"  # Skip verification
            fi

            if [[ "$actual_checksum" != "$expected_checksum" ]]; then
                log_error "SHA256 校验失败！文件可能已被篡改"
                log_error "期望: $expected_checksum"
                log_error "实际: $actual_checksum"
                exit 1
            fi
            log_info "✓ SHA256 校验通过"
        else
            log_warn "checksums.txt 中未找到 ${archive_name} 的校验值，跳过校验"
        fi
    else
        log_warn "无法下载 checksums.txt，跳过校验"
    fi

    log_info "下载完成，正在解压..."

    # Extract binary
    tar -xzf "$archive_path" -C "$tmp_dir"

    # Find and install binary
    if [[ -f "${tmp_dir}/${BINARY_NAME}" ]]; then
        install -m 755 "${tmp_dir}/${BINARY_NAME}" "${CEA_INSTALL_DIR}/${BINARY_NAME}"
    else
        log_error "解压后未找到二进制文件"
        exit 1
    fi

    log_info "✓ 二进制文件已安装到 ${CEA_INSTALL_DIR}/${BINARY_NAME}"
}

# Create directories
create_directories() {
    log_step "创建目录..."
    mkdir -p "$CEA_CONFIG_DIR"
    mkdir -p "$CEA_STATE_DIR"
    log_info "✓ 配置目录: $CEA_CONFIG_DIR"
    log_info "✓ 状态目录: $CEA_STATE_DIR"
}

# Install systemd service using built-in command
install_service() {
    if [[ "$OS" != "linux" ]]; then
        log_warn "非 Linux 系统，跳过 systemd 服务安装"
        return
    fi

    if ! command -v systemctl &> /dev/null; then
        log_warn "未检测到 systemd，跳过服务安装"
        return
    fi

    log_step "安装 systemd 服务..."

    # Use built-in install command with environment variables
    export CEA_DOMAINS
    export CEA_STATE_DIR
    export CEA_CONFIG_DIR

    if "${CEA_INSTALL_DIR}/${BINARY_NAME}" install; then
        log_info "✓ systemd 服务安装成功"
    else
        log_warn "systemd 服务安装失败，请手动运行: ${CEA_INSTALL_DIR}/${BINARY_NAME} install"
    fi
}

# Print completion message
print_completion() {
    echo ""
    printf "${GREEN}========================================${NC}\n"
    printf "${GREEN}✓ Cloudflare Edge Accelerator 安装完成！${NC}\n"
    printf "${GREEN}========================================${NC}\n"
    echo ""
    printf "版本: ${BLUE}%s${NC}\n" "$VERSION"
    printf "平台: ${BLUE}%s${NC}\n" "$PLATFORM"
    printf "域名: ${BLUE}%s${NC}\n" "$CEA_DOMAINS"
    echo ""

    if [[ "$OS" == "linux" ]]; then
        echo "常用命令:"
        echo "  查看状态:   systemctl status cea"
        echo "  查看日志:   journalctl -u cea -f"
        echo "  重启服务:   systemctl restart cea"
        echo "  立即优选:   ${CEA_INSTALL_DIR}/${BINARY_NAME} -once"
        echo ""
        echo "配置文件:    ${CEA_CONFIG_DIR}/cea.env"
        echo "状态目录:    ${CEA_STATE_DIR}"
    else
        echo "常用命令:"
        echo "  立即优选:   ${CEA_INSTALL_DIR}/${BINARY_NAME} -once"
        echo "  后台运行:   ${CEA_INSTALL_DIR}/${BINARY_NAME} &"
        echo "  查看帮助:   ${CEA_INSTALL_DIR}/${BINARY_NAME} -help"
        echo ""
        echo "注意: macOS 不支持 systemd 服务，请手动运行或配置 launchd"
    fi
    echo ""
}

# Main function
main() {
    echo ""
    printf "${BLUE}╔════════════════════════════════════════════╗${NC}\n"
    printf "${BLUE}║  Cloudflare Edge Accelerator 一键安装脚本  ║${NC}\n"
    printf "${BLUE}╚════════════════════════════════════════════╝${NC}\n"
    echo ""

    parse_args "$@"
    check_root
    detect_platform
    check_dependencies

    # Get version if not specified
    if [[ -z "$VERSION" ]]; then
        get_latest_version
    else
        log_info "指定版本: $VERSION"
    fi

    download_binary
    create_directories
    install_service
    print_completion
}

main "$@"
