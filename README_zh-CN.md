# Cloudflare Edge Accelerator

[English](README.md) | 简体中文

一个基于 Go 实现的守护进程服务，通过自动发现和维护最快的 Cloudflare 边缘 IP 地址来优化对 Cloudflare 托管域名的访问。

## 功能特性

- 🚀 **自动优化** - 定期测试 Cloudflare IP 并自动更新到最快的节点
- 🔄 **守护进程** - 支持 cron 调度的后台守护进程模式
- 📦 **一键安装** - 支持一键安装脚本和 systemd 服务管理
- 🔧 **灵活配置** - 支持环境变量、.env 文件和 YAML 配置
- 🛡️ **安全可靠** - 原子文件操作、自动备份、优雅降级

## 快速开始

### 安装方式

#### 方式 1：一键安装脚本（推荐）

```bash
# 下载并安装最新版本
curl -fsSL https://gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/-/raw/main/scripts/get-cea.sh | bash

# 或指定域名安装
curl -fsSL https://gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/-/raw/main/scripts/get-cea.sh | CEA_DOMAINS="example.com,cdn.example.com" bash
```

#### 方式 2：从源码编译并安装为 systemd 服务

**使用内联环境变量安装：**

```bash
# 下载或编译二进制文件
git clone https://gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator.git
cd cloudflare-edge-accelerator
go build -o bin/cea ./cmd/cea

# 一键安装（使用 -E 保留环境变量）
CEA_DOMAINS="example.com,cdn.example.com" sudo -E ./bin/cea -install
```

**或先导出环境变量再安装：**

```bash
export CEA_DOMAINS="example.com,cdn.example.com"
export CEA_CRON_SCHEDULE="0 */2 * * *"  # 可选：每2小时执行一次
sudo -E ./bin/cea -install
```

**安装后服务会自动启动并设置为开机自启。**

#### 方式 3：先安装服务，后编辑配置

```bash
# 安装服务
sudo ./bin/cea -install

# 编辑配置文件
sudo vim /etc/cea/cea.env

# 设置 CEA_DOMAINS 环境变量，例如：
# CEA_DOMAINS="example.com,cdn.example.com"

# 启动服务
sudo systemctl start cea
```

#### 方式 4：手动运行（不安装服务）

```bash
# 单次优化
./bin/cea -once -domains "example.com,cdn.example.com"

# 守护进程模式（当前终端）
./bin/cea -domains "example.com,cdn.example.com"
```

### 卸载

```bash
# 一键卸载（交互式）
sudo ./bin/cea -uninstall

# 卸载过程会询问：
# - 是否恢复 hosts 文件备份
# - 是否删除配置和状态文件
```

## 使用方式

### 命令行参数

```
Usage:
  cea [options]

Options:
  -config string     YAML 配置文件路径
  -domains string    需要加速的域名列表（逗号分隔）
  -cron string       Cron 调度表达式（默认: "0 */2 * * *"）
  -once              执行一次优化后退出
  -install           安装为 systemd 服务
  -uninstall         卸载 systemd 服务
  -version           显示版本信息
  -help              显示帮助信息
```

### 环境变量

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| `CEA_DOMAINS` | 需要加速的域名（逗号或空格分隔） | - |
| `CEA_CRON_SCHEDULE` | Cron 调度表达式 | `0 */2 * * *` |
| `CEA_CFST_VERSION` | CloudflareSpeedTest 版本 | `v2.3.4` |
| `CEA_CFST_BIN_PATH` | CFST 二进制文件路径 | `/usr/local/bin/cfst` |
| `CEA_HOSTS_PATH` | hosts 文件路径 | `/etc/hosts` |
| `CEA_BACKUP_PATH` | hosts 备份路径 | `/etc/hosts.cea.backup` |
| `CEA_STATE_DIR` | 状态目录 | `/var/lib/cea` |
| `CEA_LOG_LEVEL` | 日志级别 (debug/info/warn/error) | `info` |
| `CEA_LOG_FORMAT` | 日志格式 (text/json) | `json` |

### 配置文件

创建 `.env` 文件：

```bash
# Cloudflare Edge Accelerator 配置
CEA_DOMAINS="example.com,cdn.example.com"
CEA_CRON_SCHEDULE="0 */2 * * *"
CEA_LOG_LEVEL=info
CEA_LOG_FORMAT=json
```

或使用 YAML 配置文件：

```yaml
domains:
  - example.com
  - cdn.example.com
cron_schedule: "0 */2 * * *"
log_level: info
log_format: json
```

## Systemd 服务管理

安装后，CEA 将作为 systemd 服务运行：

### 基本命令

```bash
# 查看服务状态
sudo systemctl status cea

# 启动服务
sudo systemctl start cea

# 停止服务
sudo systemctl stop cea

# 重启服务
sudo systemctl restart cea

# 查看实时日志
journalctl -u cea -f

# 查看最近的日志
journalctl -u cea -n 100
```

### 服务配置

服务安装后的关键文件位置：

- **服务文件**：`/etc/systemd/system/cea.service`
- **配置文件**：`/etc/cea/cea.env`
- **二进制文件**：`/usr/local/bin/cea`
- **状态目录**：`/var/lib/cea/`
- **hosts 备份**：`/etc/hosts.cea.backup`

### 修改配置

```bash
# 编辑配置文件
sudo vim /etc/cea/cea.env

# 重新加载并重启服务
sudo systemctl daemon-reload
sudo systemctl restart cea
```

### 开机自启

```bash
# 启用开机自启（安装时已自动启用）
sudo systemctl enable cea

# 禁用开机自启
sudo systemctl disable cea
```

## 项目结构

```
.
├── cmd/
│   └── cea/
│       └── main.go              # 程序入口
├── pkg/
│   ├── config/                  # 配置管理
│   ├── daemon/                  # 守护进程控制
│   ├── dns/                     # DNS 解析
│   ├── hosts/                   # hosts 文件管理
│   ├── optimizer/               # IP 优化编排
│   ├── service/                 # systemd 服务管理
│   │   ├── service.go          # 服务接口定义
│   │   ├── systemd.go          # systemd 实现
│   │   ├── install.go          # 安装流程
│   │   ├── uninstall.go        # 卸载流程
│   │   └── templates.go        # 配置模板
│   └── speedtest/               # 速度测试集成
│       ├── cfst_manager.go     # CFST 管理
│       ├── tester.go           # 测试执行
│       └── blacklist.go        # IP 黑名单
├── internal/
│   └── utils/                   # 内部工具函数
├── scripts/
│   ├── install.sh               # 安装脚本（已废弃）
│   ├── uninstall.sh             # 卸载脚本（已废弃）
│   └── cfst_hosts.sh            # 参考实现
└── README.md
```

## 工作原理

1. **初始化阶段**
   - 加载配置（环境变量 > .env 文件 > YAML 配置 > 默认值）
   - 检查并下载 CloudflareSpeedTest 工具

2. **优化流程**
   - 执行 CFST 获取最快的 Cloudflare IP
   - 备份当前 hosts 文件
   - 原子更新 hosts 文件中的域名映射
   - 持久化状态信息

3. **守护进程**
   - 按 cron 表达式定期执行优化
   - 支持优雅关闭和信号处理
   - 错误自动恢复和重试

## 致谢

- [CloudflareSpeedTest](https://github.com/XIU2/CloudflareSpeedTest) - Cloudflare IP 测速工具

## License

MIT License
