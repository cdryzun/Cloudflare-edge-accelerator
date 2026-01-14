# Cloudflare Edge Accelerator

一个基于 Go 实现的守护进程服务，通过自动发现和维护最快的 Cloudflare 边缘 IP 地址来优化对 Cloudflare 托管域名的访问。

## 功能特性

- 🚀 **自动优化** - 定期测试 Cloudflare IP 并自动更新到最快的节点
- 🔄 **守护进程** - 支持 cron 调度的后台守护进程模式
- 📦 **一键安装** - 支持一键安装脚本和 systemd 服务管理
- 🔧 **灵活配置** - 支持环境变量、.env 文件和 YAML 配置
- 🛡️ **安全可靠** - 原子文件操作、自动备份、优雅降级

## 快速开始

### 方式一：一键安装（推荐）

```bash
curl -L https://your-server/install.sh -o install.sh && chmod +x install.sh && \
  env CEA_DOMAINS="example.com cdn.example.com" ./install.sh
```

### 方式二：手动安装

1. 下载或编译二进制文件：

```bash
# 从源码编译
git clone https://gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator.git
cd cloudflare-edge-accelerator
go build -o cea ./cmd/cea
```

2. 运行程序：

```bash
# 单次优化
./cea -once -domains "example.com,cdn.example.com"

# 守护进程模式
./cea -domains "example.com,cdn.example.com"
```

## 使用方式

### 命令行参数

```
Usage:
  cea [options]

Options:
  -config string     YAML 配置文件路径
  -domains string    需要加速的域名列表（逗号分隔）
  -cron string       Cron 调度表达式（默认: "*/30 * * * *"）
  -once              执行一次优化后退出
  -version           显示版本信息
  -help              显示帮助信息
```

### 环境变量

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| `CEA_DOMAINS` | 需要加速的域名（逗号或空格分隔） | - |
| `CEA_CRON_SCHEDULE` | Cron 调度表达式 | `*/30 * * * *` |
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
CEA_CRON_SCHEDULE="*/30 * * * *"
CEA_LOG_LEVEL=info
CEA_LOG_FORMAT=json
```

或使用 YAML 配置文件：

```yaml
domains:
  - example.com
  - cdn.example.com
cron_schedule: "*/30 * * * *"
log_level: info
log_format: json
```

## Systemd 服务管理

```bash
# 启动服务
sudo systemctl start cea

# 停止服务
sudo systemctl stop cea

# 查看状态
sudo systemctl status cea

# 查看日志
journalctl -u cea -f

# 设置开机启动
sudo systemctl enable cea
```

## 卸载

```bash
sudo ./scripts/uninstall.sh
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
│   └── speedtest/               # 速度测试集成
├── internal/
│   └── utils/                   # 内部工具函数
├── scripts/
│   ├── install.sh               # 安装脚本
│   ├── uninstall.sh             # 卸载脚本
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
