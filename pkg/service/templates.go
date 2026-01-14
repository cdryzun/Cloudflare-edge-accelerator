// Package service provides system service management functionality.
package service

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/internal/utils"
)

// SystemdServiceTemplate is the template for systemd service file.
const SystemdServiceTemplate = `[Unit]
Description=Cloudflare Edge Accelerator
Documentation=https://gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User={{.User}}
ExecStart={{.BinaryPath}}
Restart=on-failure
RestartSec=10
StandardOutput=journal
StandardError=journal

# 环境配置文件
EnvironmentFile=-{{.EnvFile}}

# 安全设置
# 使用 full 模式保护 /usr 和 /boot，显式允许写入 /etc 和 /var
ProtectSystem=full
ReadWritePaths=/etc /var/lib/cea /usr/local/bin

[Install]
WantedBy=multi-user.target
`

// EnvFileTemplate is the template for environment configuration file.
const EnvFileTemplate = `# Cloudflare Edge Accelerator 配置文件
# 此文件在服务安装时生成

# ===== 必需配置 =====

# 需要加速的域名（逗号或空格分隔）
# 示例: CEA_DOMAINS="example.com cdn.example.com"
{{.Domains}}

# ===== 可选配置 =====

# Cron 调度表达式（默认：每 30 分钟）
{{.CronSchedule}}

# 日志级别: debug, info, warn, error（默认：info）
CEA_LOG_LEVEL=info

# 日志格式: text, json（默认：json）
CEA_LOG_FORMAT=json

# 状态目录（默认：/var/lib/cea）
CEA_STATE_DIR={{.StateDir}}

# ===== CloudflareSpeedTest 配置 =====

# CFST 版本（默认：v2.3.4）
# CEA_CFST_VERSION=v2.3.4

# CFST 二进制路径（默认：/var/lib/cea/cfst）
# CEA_CFST_BIN_PATH=/var/lib/cea/cfst

# CFST 参数（可选）
# 快速模式示例: CEA_CFST_ARGS="-n 100 -t 2 -dn 5 -dt 5"
{{.CFSTArgs}}

# ===== 高级配置 =====

# hosts 文件路径（默认：/etc/hosts）
# CEA_HOSTS_PATH=/etc/hosts

# hosts 备份路径（默认：/etc/hosts.cea.backup）
# CEA_BACKUP_PATH=/etc/hosts.cea.backup
`

// createServiceFile creates the systemd service file.
func (s *SystemdService) createServiceFile(config *InstallConfig) error {
	data := map[string]string{
		"User":       config.ServiceUser,
		"BinaryPath": filepath.Join(config.InstallDir, "cea"),
		"EnvFile":    filepath.Join(config.ConfigDir, "cea.env"),
		"StateDir":   config.StateDir,
		"ConfigDir":  config.ConfigDir,
	}

	content := replaceTemplateVars(SystemdServiceTemplate, data)
	return utils.AtomicWrite(s.serviceFile, []byte(content), 0644)
}

// createEnvFile creates the environment configuration file.
func createEnvFile(config *InstallConfig) error {
	envFile := filepath.Join(config.ConfigDir, "cea.env")

	// Don't overwrite existing configuration
	if utils.FileExists(envFile) {
		fmt.Println("ℹ️  配置文件已存在，跳过生成")
		return nil
	}

	// Read configuration from environment
	domains := config.Env["CEA_DOMAINS"]
	if domains == "" {
		domains = "# CEA_DOMAINS=\"example.com cdn.example.com\""
	} else {
		domains = fmt.Sprintf("CEA_DOMAINS=\"%s\"", domains)
	}

	cronSchedule := config.Env["CEA_CRON_SCHEDULE"]
	if cronSchedule == "" {
		cronSchedule = "# CEA_CRON_SCHEDULE=\"*/30 * * * *\""
	} else {
		cronSchedule = fmt.Sprintf("CEA_CRON_SCHEDULE=\"%s\"", cronSchedule)
	}

	cfstArgs := config.Env["CEA_CFST_ARGS"]
	if cfstArgs == "" {
		cfstArgs = "# CEA_CFST_ARGS=\"-n 100 -t 2 -dn 5 -dt 5\""
	} else {
		cfstArgs = fmt.Sprintf("CEA_CFST_ARGS=\"%s\"", cfstArgs)
	}

	data := map[string]string{
		"Domains":      domains,
		"CronSchedule": cronSchedule,
		"StateDir":     config.StateDir,
		"CFSTArgs":     cfstArgs,
	}

	content := replaceTemplateVars(EnvFileTemplate, data)
	return utils.AtomicWrite(envFile, []byte(content), 0600)
}

// replaceTemplateVars replaces template variables in the template string.
func replaceTemplateVars(template string, vars map[string]string) string {
	result := template
	for k, v := range vars {
		result = strings.ReplaceAll(result, "{{."+k+"}}", v)
	}
	return result
}

// hasValidConfig checks if the environment file has valid configuration.
func hasValidConfig(envFile string) bool {
	data, err := os.ReadFile(envFile)
	if err != nil {
		return false
	}

	content := string(data)
	return strings.Contains(content, "CEA_DOMAINS=") &&
		!strings.Contains(content, "CEA_DOMAINS=\"\"") &&
		!strings.Contains(content, "CEA_DOMAINS=''")
}
