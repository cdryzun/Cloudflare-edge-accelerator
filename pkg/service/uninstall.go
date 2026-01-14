// Package service provides system service management functionality.
package service

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/internal/utils"
)

// Uninstall uninstalls the CEA service.
func (s *SystemdService) Uninstall(config *UninstallConfig) error {
	fmt.Println("🗑️  开始卸载 Cloudflare Edge Accelerator...")
	fmt.Println("")

	// 1. Check permissions
	if err := CheckRoot(); err != nil {
		return err
	}

	// 2. Check if installed
	if !s.IsInstalled() {
		fmt.Println("⚠️  未检测到已安装的服务")
		return nil
	}

	// 3. Confirm uninstall
	if config.Interactive {
		if !confirmAction("确定要卸载 CEA 吗？[y/N]: ") {
			fmt.Println("❌ 卸载已取消")
			return nil
		}
		fmt.Println("")
	}

	// 4. Stop service
	if s.IsRunning() {
		fmt.Println("🛑 停止服务...")
		if err := s.Stop(); err != nil {
			fmt.Printf("⚠️  停止服务失败: %v\n", err)
		} else {
			fmt.Println("✓ 服务已停止")
		}
	}

	// 5. Disable service
	fmt.Println("❌ 禁用服务...")
	if err := s.Disable(); err != nil {
		fmt.Printf("⚠️  禁用服务失败: %v\n", err)
	} else {
		fmt.Println("✓ 服务已禁用")
	}

	// 6. Remove service file
	fmt.Println("🗑️  删除服务文件...")
	if err := os.Remove(s.serviceFile); err != nil {
		fmt.Printf("⚠️  删除服务文件失败: %v\n", err)
	} else {
		fmt.Printf("✓ 已删除: %s\n", s.serviceFile)
	}

	// 7. Reload systemd
	fmt.Println("🔄 重新加载 systemd...")
	if err := s.Reload(); err != nil {
		fmt.Printf("⚠️  重新加载 systemd 失败: %v\n", err)
	} else {
		fmt.Println("✓ Systemd 配置已重新加载")
	}

	// 8. Remove binary
	fmt.Println("🗑️  删除二进制文件...")
	binaryPath := "/usr/local/bin/cea"
	if err := os.Remove(binaryPath); err != nil {
		fmt.Printf("⚠️  删除二进制文件失败: %v\n", err)
	} else {
		fmt.Printf("✓ 已删除: %s\n", binaryPath)
	}

	// 9. Handle hosts backup
	if shouldRestoreHosts(config) {
		fmt.Println("")
		fmt.Println("📝 恢复 hosts 文件...")
		if err := restoreHostsBackup(); err != nil {
			fmt.Printf("⚠️  恢复 hosts 失败: %v\n", err)
		} else {
			fmt.Println("✓ Hosts 文件已恢复")
		}
	}

	// 10. Clean up config and state
	fmt.Println("")
	if shouldRemoveData(config) {
		fmt.Println("🗑️  删除配置和状态...")
		removeDirectories([]string{"/etc/cea", "/var/lib/cea"})
		os.Remove("/etc/hosts.cea.backup")
		fmt.Println("✓ 配置和状态已删除")
	} else {
		fmt.Println("ℹ️  保留配置和状态文件")
		fmt.Println("   配置: /etc/cea")
		fmt.Println("   状态: /var/lib/cea")
		fmt.Println("   提示: 如需完全清理，请手动删除这些目录")
	}

	fmt.Println("")
	fmt.Println("✅ 卸载完成！")
	return nil
}

// confirmAction prompts the user for confirmation.
func confirmAction(prompt string) bool {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print(prompt)
	response, _ := reader.ReadString('\n')
	response = strings.ToLower(strings.TrimSpace(response))
	return response == "y" || response == "yes"
}

// shouldRestoreHosts checks if hosts backup should be restored.
func shouldRestoreHosts(config *UninstallConfig) bool {
	backupPath := "/etc/hosts.cea.backup"
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		return false
	}

	if config.Interactive {
		fmt.Println("")
		return confirmAction("发现 hosts 备份文件，是否恢复？[y/N]: ")
	}
	return config.RestoreHosts
}

// shouldRemoveData checks if config and state should be removed.
func shouldRemoveData(config *UninstallConfig) bool {
	if config.Interactive {
		return confirmAction("是否删除配置和状态文件？[y/N]: ")
	}
	return config.RemoveConfig
}

// restoreHostsBackup restores the hosts file from backup.
func restoreHostsBackup() error {
	backupPath := "/etc/hosts.cea.backup"
	hostsPath := "/etc/hosts"
	return utils.CopyFile(backupPath, hostsPath)
}

// removeDirectories removes the specified directories.
func removeDirectories(dirs []string) {
	for _, dir := range dirs {
		if err := os.RemoveAll(dir); err != nil {
			fmt.Printf("⚠️  删除目录 %s 失败: %v\n", dir, err)
		} else {
			fmt.Printf("✓ 已删除: %s\n", dir)
		}
	}
}
