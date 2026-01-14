# 设计文档

## 概述

Cloudflare Edge Accelerator 是一个基于 Go 实现的守护进程，通过持续的速度测试和 hosts 文件管理来自动优化 Cloudflare CDN IP。系统由四个主要子系统组成：DNS 解析、速度测试集成、hosts 文件管理和守护进程编排。设计强调模块化、可测试性和可靠性，通过明确的关注点分离和良好定义的接口来实现。

## Steering 文档对齐

### 技术标准 (tech.md)
无现有 tech.md - 建立新标准：
- Go 1.21+ 以使用现代语言特性
- 优先使用标准库而非外部依赖
- 使用 slog 包进行结构化日志记录
- 基于 Context 的取消和超时控制
- 基于接口的设计以实现可测试性

### 项目结构 (structure.md)
无现有 structure.md - 建立新组织架构：
- 标准 Go 项目布局
- cmd、pkg 和 internal 之间的清晰分离
- 通过环境变量和 YAML 进行配置管理

## 代码复用分析

### 复用的现有组件
- **scripts/cfst_hosts.sh**: 参考实现，用于理解工作流逻辑
  - IP 跟踪机制 (nowip_hosts.txt 模式)
  - Hosts 文件备份策略
  - cfst 工具调用模式
  - IP 验证和更新逻辑

### 集成点
- **系统 Hosts 文件**: `/etc/hosts` - 需要原子写入操作和备份管理
- **CFST 二进制文件**: 外部 CloudflareSpeedTest 工具 - 需要版本管理和执行控制
- **Systemd**: 用于守护进程生命周期和自动重启的服务管理

## 架构

系统遵循分层架构，基础设施、领域逻辑和应用程序编排之间有明确的分离：

### 模块化设计原则
- **单文件职责**: 每个包处理一个领域关注点（DNS、速度测试、hosts 管理、守护进程控制）
- **组件隔离**: 包通过接口通信，实现独立测试和替换
- **服务层分离**: 基础设施（文件 I/O、进程执行）与业务逻辑分离
- **实用工具模块化**: 配置、日志和验证拆分为专注的模块

```mermaid
graph TD
    A[主应用程序] --> B[守护进程控制器]
    B --> C[调度器]
    C --> D[IP 优化器]
    D --> E[DNS 解析器]
    D --> F[速度测试器]
    D --> G[Hosts 管理器]
    F --> H[CFST 工具管���器]
    G --> I[文件系统]
    E --> J[Net 包]

    K[配置加载器] --> A
    L[日志器] --> B
    L --> D
    L --> F
    L --> G

    style A fill:#e1f5fe
    style B fill:#fff3e0
    style D fill:#f3e5f5
    style E fill:#e8f5e9
    style F fill:#e8f5e9
    style G fill:#e8f5e9
```

## 组件和接口

### 组件 1: DNS 解析器
- **用途:** 将域名解析为 IP 地址以进行 hosts 文件映射
- **位置:** `pkg/dns/resolver.go`
- **接口:**
  ```go
  type DNSResolver interface {
      Resolve(ctx context.Context, domain string) (string, error)
      ResolveFirst(ctx context.Context, domains []string) (string, error)
  }
  ```
- **依赖:** `net` 包用于 DNS 查找
- **复用:** 无（使用标准库的新实现）

### 组件 2: 速度测试器
- **用途:** 管理 CFST 二进制文件生命周期并执行速度测试
- **位置:** `pkg/speedtest/tester.go`, `pkg/speedtest/cfst_manager.go`
- **接口:**
  ```go
  type SpeedTester interface {
      GetFastestIP(ctx context.Context) (string, error)
  }

  type CFSTManager interface {
      EnsureInstalled(ctx context.Context) error
      GetVersion() (string, error)
      Execute(ctx context.Context, args []string) ([]byte, error)
  }
  ```
- **依赖:** `os/exec` 用于进程执行，`net/http` 用于下载
- **复用:** 来自 `scripts/cfst_hosts.sh` 的逻辑模式（第 34-50 行）

### 组件 3: Hosts 管理器
- **用途:** 安全地读取、修改和写入 `/etc/hosts` 文件并进行备份
- **位置:** `pkg/hosts/manager.go`
- **接口:**
  ```go
  type HostsManager interface {
      GetCurrentIP(domains []string) (string, error)
      UpdateDomains(domains []string, newIP string) error
      Backup() error
      Restore() error
  }
  ```
- **依赖:** `os`, `bufio` 用于文件操作
- **复用:** bash 脚本的备份策略（第 55 行），原子写入模式

### 组件 4: 守护进程控制器
- **用途:** 编排定期的 IP 优化周期
- **位置:** `pkg/daemon/controller.go`, `pkg/daemon/scheduler.go`
- **接口:**
  ```go
  type Daemon interface {
      Start(ctx context.Context) error
      Stop() error
      Status() DaemonStatus
  }

  type Scheduler interface {
      Schedule(spec string, task func(context.Context) error) error
      Start(ctx context.Context) error
      Stop() error
  }
  ```
- **依赖:** `github.com/robfig/cron/v3` 用于调度
- **复用:** 无（新的守护进程实现）

### 组件 5: IP 优化器（编排器）
- **用途:** 协调 DNS 解析、速度测试和 hosts 更新
- **位置:** `pkg/optimizer/optimizer.go`
- **接口:**
  ```go
  type IPOptimizer interface {
      Optimize(ctx context.Context) error
  }
  ```
- **依赖:** DNSResolver, SpeedTester, HostsManager
- **复用:** bash 脚本的整体工作流（_UPDATE 函数）

### 组件 6: 配置管理器
- **用途:** 从环境变量、.env 文件和 YAML 配置文件加载和验证配置
- **位置:** `pkg/config/config.go`, `pkg/config/dotenv.go`
- **接口:**
  ```go
  type Config struct {
      Domains       []string
      CronSchedule  string
      CFSTVersion   string
      CFSTBinPath   string
      HostsPath     string
      BackupPath    string
      LogLevel      string
  }

  func Load() (*Config, error)
  func LoadDotEnv(path string) error
  ```
- **依赖:** `gopkg.in/yaml.v3` 用于 YAML 解析，`github.com/joho/godotenv` 用于 .env 文件解析
- **复用:** 无（新的配置系统）
- **配置加载优先级:**
  1. 命令行参数（最高优先级）
  2. 系统环境变量
  3. 程序运行目录下的 `.env` 文件
  4. YAML 配置文件
  5. 默认值（最低优先级）

## 数据模型

### 配置模型
```go
type Config struct {
    // 域名配置
    Domains       []string `yaml:"domains" env:"CEA_DOMAINS"`

    // 调度配置
    CronSchedule  string   `yaml:"cron_schedule" env:"CEA_CRON_SCHEDULE"`

    // CFST 工具设置
    CFSTVersion   string   `yaml:"cfst_version" env:"CEA_CFST_VERSION"`
    CFSTBinPath   string   `yaml:"cfst_bin_path" env:"CEA_CFST_BIN_PATH"`
    CFSTArgs      []string `yaml:"cfst_args"`

    // 文件路径
    HostsPath     string   `yaml:"hosts_path" env:"CEA_HOSTS_PATH"`
    BackupPath    string   `yaml:"backup_path" env:"CEA_BACKUP_PATH"`
    StateDir      string   `yaml:"state_dir" env:"CEA_STATE_DIR"`

    // 日志配置
    LogLevel      string   `yaml:"log_level" env:"CEA_LOG_LEVEL"`
    LogFormat     string   `yaml:"log_format" env:"CEA_LOG_FORMAT"`
}
```

### 守护进程状态模型
```go
type DaemonStatus struct {
    Running       bool      // 是否正在运行
    LastOptimize  time.Time // 上次优化时间
    CurrentIP     string    // 当前 IP
    PreviousIP    string    // 前一个 IP
    NextRun       time.Time // 下次运行时间
    ErrorCount    int       // 错误计数
    LastError     error     // 最后一个错误
}
```

### 速度测试结果模型
```go
type SpeedTestResult struct {
    IP            string        // IP 地址
    Latency       time.Duration // 延迟
    DownloadSpeed float64       // 下载速度 (Mbps)
    Timestamp     time.Time     // 时间戳
}
```

## 错误处理

### 错误场景

1. **DNS 解析失败**
   - **处理方式:** 记录错误，使用指数退避重试（3 次尝试），如果可用则使用缓存的 IP
   - **用户影响:** 服务继续使用最后一个已知良好的 IP，记录警告消息

2. **CFST 二进制文件未找到/下载失败**
   - **处理方式:** 尝试重试下载，验证校验和，回退到手动安装提示
   - **用户影响:** 守护进程启动失败，显示清晰的错误消息指向手动安装

3. **速度测试超时/无结果**
   - **处理方式:** 记录超时，跳过此周期，正常调度下一次运行
   - **用户影响:** 保持当前 IP，在下一个计划间隔重试操作

4. **Hosts 文件权限被拒绝**
   - **处理方式:** 检查 root/sudo 权限，提供清晰的错误消息
   - **用户影响:** 守护进程启动失败，显示可操作的错误消息

5. **写入过程中 Hosts 文件损坏**
   - **处理方式:** 使用临时文件 + 重命名进行原子写入，失败时自动从备份恢复
   - **用户影响:** 零停机时间，自动恢复

6. **无效配置**
   - **处理方式:** 加载时验证，提供带示例的详细错误消息
   - **用户影响:** 守护进程启动失败，显示清晰的配置修复说明

7. **Systemd 服务崩溃**
   - **处理方式:** Systemd 使用指数退避自动重启
   - **用户影响:** 服务自动恢复，记录间隙以供调查

## 测试策略

### 单元测试
- **DNS 解析器**: 模拟 net.Resolver 进行确定性测试
- **Hosts 管理器**: 使用临时文件测试，验证原子写入操作
- **配置加载器**: 测试各种 YAML/env 组合，验证逻辑
- **调度器**: 模拟时间进行可预测的 cron 测试
- **CFST 管理器**: 模拟 exec.Command 进行进程执行测试

**覆盖率目标**: 所有 pkg/ 包达到 80%+

### 集成测试
- **完整优化周期**: 使用模拟测试 DNSResolver → SpeedTester → HostsManager 流程
- **配置加载**: 测试所有配置源（env、YAML、默认值）
- **守护进程生命周期**: 测试启动、停止、重启、信号处理
- **错误恢复**: 测试备份恢复、重试逻辑、优雅降级

**要测试的关键流程**:
1. 首次运行（初始 DNS 解析 → 速度测试 → hosts 更新）
2. 后续运行（IP 比较 → 条件更新）
3. 错误恢复（测试失败 → 重试 → 成功）
4. 优雅关闭（进行中的测试 → 取消 → 清理）

### 端到端测试
- **本地 Docker 环境**: 使用受控网络模拟完整系统
- **真实 CFST 执行**: 在隔离环境中使用实际 CFST 二进制文件测试
- **Systemd 集成**: 测试服务安装、启动、停止、自动重启

**要测试的用户场景**:
1. 使用一键脚本全新安装
2. 多域名配置
3. Cron 调度更改和重新加载
4. 手动 IP 优化触发
5. 服务升级和回滚
6. 系统重启持久性

## 实现说明

### 包结构
```
cmd/
  cea/
    main.go                  # 应用程序入口点
    install.go               # 安装脚本逻辑

pkg/
  config/
    config.go                # 配置加载和验证
    dotenv.go                # .env 文件解析
  dns/
    resolver.go              # DNS 解析实现
  speedtest/
    tester.go                # 速度测试接口实现
    cfst_manager.go          # CFST 二进制文件生命周期管理
  hosts/
    manager.go               # Hosts 文件操作
    parser.go                # Hosts 文件解析逻辑
  daemon/
    controller.go            # 主守护进程控制器
    scheduler.go             # Cron 调度包装器
  optimizer/
    optimizer.go             # IP 优化编排
    state.go                 # 状态持久化

internal/
  installer/
    systemd.go               # Systemd 服务安装
    script.go                # 安装脚本生成
  utils/
    file.go                  # 原子文件操作
    validate.go              # 输入验证

scripts/
  install.sh                 # 一键安装脚本
  uninstall.sh               # 卸载脚本
  cfst_hosts.sh              # bash 参考实现
```

### 关键设计决策

1. **基于接口的设计**: 所有主要组件都暴露接口，便于模拟和测试
2. **Context 传播**: 在整个系统中使用 context.Context 进行取消和超时控制
3. **结构化日志**: 使用 Go 1.21+ slog 包进行一致、可解析的日志记录
4. **原子操作**: 所有关键文件操作使用原子写入模式（写入临时文件 → 重命名）
5. **状态持久化**: 在状态文件中跟踪当前 IP，以避免不必要的 hosts 修改
6. **优雅降级**: 在错误时服务继续使用最后一个已知良好的 IP 运行
7. **单一二进制文件**: 构建为静态二进制文件，无外部运行时依赖
8. **灵活的配置系统**: 支持多种配置源（命令行、环境变量、.env 文件、YAML），优先级明确

### .env 文件配置示例

程序启动时会自动从运行目录加载 `.env` 文件（如果存在）：

```bash
# Cloudflare Edge Accelerator 配置文件
# 放置在程序运行目录下

# 要加速的域名列表，用逗号分隔
CEA_DOMAINS="example.com,cdn.example.com"

# Cron 调度表达式（默认每 30 分钟执行一次）
CEA_CRON_SCHEDULE="*/30 * * * *"

# CFST 工具版本
CEA_CFST_VERSION="v2.3.4"

# CFST 二进制文件路径（默认 /usr/local/bin/cfst）
CEA_CFST_BIN_PATH="/usr/local/bin/cfst"

# Hosts 文件路径（默认 /etc/hosts）
CEA_HOSTS_PATH="/etc/hosts"

# Hosts 备份路径（默认 /etc/hosts.cea.backup）
CEA_BACKUP_PATH="/etc/hosts.cea.backup"

# 状态目录（默认 /var/lib/cea）
CEA_STATE_DIR="/var/lib/cea"

# 日志级别：debug, info, warn, error（默认 info）
CEA_LOG_LEVEL="info"

# 日志格式：text, json（默认 json）
CEA_LOG_FORMAT="json"
```

**配置加载逻辑:**
1. 程序启动时检查运行目录下是否存在 `.env` 文件
2. 如果存在，使用 `github.com/joho/godotenv` 加载环境变量
3. 系统环境变量会覆盖 `.env` 文件中的值
4. 命令行参数具有最高优先级，会覆盖所有其他配置源
