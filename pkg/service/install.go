// Package service provides system service management functionality.
package service

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/internal/utils"
)

// Install installs the CEA service.
func (s *SystemdService) Install(config *InstallConfig) error {
	fmt.Println("🚀 开始安装 Cloudflare Edge Accelerator...")

	// 1. Check permissions
	fmt.Println("")
	fmt.Println("[1/8] 检查环境...")
	if err := CheckRoot(); err != nil {
		return err
	}
	fmt.Println("✓ Root 权限检查通过")

	// 2. Check systemd
	if err := CheckSystemd(); err != nil {
		return err
	}
	fmt.Println("✓ Systemd 可用")

	// 3. Check if already installed
	if s.IsInstalled() {
		fmt.Println("\n⚠️  检测到已安装的服务，将进行覆盖安装...")
		if s.IsRunning() {
			fmt.Println("🛑 停止现有服务...")
			if err := s.Stop(); err != nil {
				fmt.Printf("警告: 停止服务失败: %v\n", err)
			}
		}
	}

	// 4. Create directories
	fmt.Println("")
	fmt.Println("[2/8] 创建目录...")
	dirs := []string{config.InstallDir, config.ConfigDir, config.StateDir}
	for _, dir := range dirs {
		if err := utils.EnsureDir(dir); err != nil {
			return fmt.Errorf("创建目录 %s 失败: %w", dir, err)
		}
		fmt.Printf("✓ %s\n", dir)
	}

	// 5. Copy binary
	fmt.Println("")
	fmt.Println("[3/8] 安装二进制文件...")
	dstBinary := filepath.Join(config.InstallDir, "cea")
	if err := copyBinary(config.BinaryPath, dstBinary); err != nil {
		return fmt.Errorf("安装二进制文件失败: %w", err)
	}
	fmt.Printf("✓ 已安装到: %s\n", dstBinary)

	// 6. Create service file
	fmt.Println("")
	fmt.Println("[4/8] 生成 systemd 服务文件...")
	if err := s.createServiceFile(config); err != nil {
		return fmt.Errorf("创建服务文件失败: %w", err)
	}
	fmt.Printf("✓ 已生成: %s\n", s.serviceFile)

	// 7. Create environment file
	fmt.Println("")
	fmt.Println("[5/8] 生成配置文件...")
	if err := createEnvFile(config); err != nil {
		return fmt.Errorf("创建配置文件失败: %w", err)
	}
	envFile := filepath.Join(config.ConfigDir, "cea.env")
	if !utils.FileExists(envFile) || !hasValidConfig(envFile) {
		fmt.Printf("✓ 已生成: %s\n", envFile)
	}

	// 8. Reload systemd
	fmt.Println("")
	fmt.Println("[6/8] 重新加载 systemd...")
	if err := s.Reload(); err != nil {
		return fmt.Errorf("重新加载 systemd 失败: %w", err)
	}
	fmt.Println("✓ Systemd 配置已重新加载")

	// 9. Enable service
	fmt.Println("")
	fmt.Println("[7/8] 启用服务...")
	if err := s.Enable(); err != nil {
		return fmt.Errorf("启用服务失败: %w", err)
	}
	fmt.Println("✓ 服务已设置为开机自启")

	// 10. Start service if configured
	fmt.Println("")
	fmt.Println("[8/8] 检查配置并启动服务...")
	if hasValidConfig(envFile) {
		fmt.Println("正在启动服务...")
		if err := s.Start(); err != nil {
			fmt.Printf("⚠️  启动服务失败: %v\n", err)
			fmt.Println("提示: 请检查配置文件后手动启动服务")
		} else {
			fmt.Println("✓ 服务已启动")
		}
	} else {
		fmt.Println("⚠️  未检测到有效配置，服务未启动")
		fmt.Println("提示: 请编辑配置文件后启动服务")
	}

	// 11. Show post-install information
	printPostInstall(config)

	return nil
}

// copyBinary copies the binary file from src to dst.
func copyBinary(src, dst string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	dstFile, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	if _, err := io.Copy(dstFile, srcFile); err != nil {
		return err
	}

	return dstFile.Sync()
}

// printPostInstall prints post-installation information.
func printPostInstall(config *InstallConfig) {
	envFile := filepath.Join(config.ConfigDir, "cea.env")
	fmt.Println("")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("✅ 安装完成！")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("")
	fmt.Println("后续步骤：")
	fmt.Printf("1. 编辑配置文件: %s\n", envFile)
	fmt.Println("   设置 CEA_DOMAINS 环境变量")
	fmt.Println("")
	fmt.Println("2. 启动服务: systemctl start cea")
	fmt.Println("3. 查看状态: systemctl status cea")
	fmt.Println("4. 查看日志: journalctl -u cea -f")
	fmt.Println("")
	fmt.Println("管理命令：")
	fmt.Println("  systemctl start cea      # 启动服务")
	fmt.Println("  systemctl stop cea       # 停止服务")
	fmt.Println("  systemctl restart cea    # 重启服务")
	fmt.Println("  systemctl status cea     # 查看状态")
	fmt.Println(strings.Repeat("=", 60))
}
