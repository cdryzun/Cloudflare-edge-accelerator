# Tasks Document

## 实现任务清单

基于 design.md 和 requirements.md，以下是详细的实现任务分解：

### 阶段 1: 项目基础设施

- [x] 1.1 初始化 Go 模块和项目结构
  - File: go.mod, go.sum
  - 创建 Go 模块，添加必要的依赖
  - 建立目录结构：cmd/, pkg/, internal/, scripts/
  - Purpose: 建立项目基础框架
  - _Requirements: NFR - 代码架构和模块化_

- [x] 1.2 创建内部工具模块
  - File: internal/utils/file.go, internal/utils/validate.go
  - 实现原子文件写入、域名验证等工具函数
  - Purpose: 提供可复用的基础工具
  - _Requirements: NFR - 安全性、可靠性_

### 阶段 2: 核心包实现

- [x] 2.1 实现配置管理模块
  - File: pkg/config/config.go, pkg/config/dotenv.go
  - 实现配置结构体、环境变量加载、YAML 解析、.env 文件支持
  - Purpose: 提供灵活的配置管理
  - _Leverage: gopkg.in/yaml.v3_
  - _Requirements: Req 4 - 一键安装, NFR - 配置_

- [x] 2.2 实现 DNS 解析模块
  - File: pkg/dns/resolver.go
  - 实现 DNSResolver 接口，支持域名解析和首域名解析
  - Purpose: 提供域名到 IP 的解析能力
  - _Requirements: Req 1 - 多域名 DNS 解析_

- [x] 2.3 实现 Hosts 管理模块
  - File: pkg/hosts/manager.go, pkg/hosts/parser.go
  - 实现 HostsManager 接口，支持读取、更新、备份、恢复 hosts 文件
  - Purpose: 安全管理 /etc/hosts 文件
  - _Leverage: scripts/cfst_hosts.sh 备份逻辑_
  - _Requirements: Req 1 - Hosts 管理, NFR - 安全性_

- [x] 2.4 实现速度测试模块
  - File: pkg/speedtest/tester.go, pkg/speedtest/cfst_manager.go
  - 实现 SpeedTester 和 CFSTManager 接口
  - 支持 CFST 二进制下载、版本管理、执行
  - Purpose: 集成 CloudflareSpeedTest 工具
  - _Leverage: scripts/cfst_hosts.sh cfst 调用逻辑_
  - _Requirements: Req 2 - 自动化速度测试_

- [x] 2.5 实现 IP 优化器模块
  - File: pkg/optimizer/optimizer.go, pkg/optimizer/state.go
  - 实现 IPOptimizer 接口，协调 DNS、速度测试、Hosts 更新
  - 实现状态持久化
  - Purpose: 编排整个优化流程
  - _Leverage: scripts/cfst_hosts.sh _UPDATE 函数_
  - _Requirements: Req 1, 2_

- [x] 2.6 实现守护进程模块
  - File: pkg/daemon/controller.go, pkg/daemon/scheduler.go
  - 实现 Daemon 和 Scheduler 接口
  - 支持 cron 调度、优雅关闭
  - Purpose: 提供后台守护进程能力
  - _Leverage: github.com/robfig/cron/v3_
  - _Requirements: Req 3 - 守护进程调度_

### 阶段 3: 应用程序入口

- [x] 3.1 实现主程序入口
  - File: cmd/cea/main.go
  - 实现命令行参数解析、配置加载、守护进程启动
  - 支持 -once、-domains、-cron 参数
  - Purpose: 提供程序入口点
  - _Requirements: All_

- [x] 3.2 实现安装模块
  - File: scripts/install.sh (通过 shell 脚本实现)
  - 实现 systemd 服务安装逻辑
  - Purpose: 支持程序自安装
  - _Requirements: Req 4 - 一键安装_

### 阶段 4: 脚本和部署

- [x] 4.1 创建安装脚本
  - File: scripts/install.sh
  - 实现一键安装脚本
  - Purpose: 简化部署流程
  - _Requirements: Req 4 - 一键安装_

- [x] 4.2 创建卸载脚本
  - File: scripts/uninstall.sh
  - 实现卸载脚本，清理所有组件
  - Purpose: 完整卸载支持
  - _Requirements: Req 4 - 一键卸载_

### 阶段 5: 测试和文档

- [ ] 5.1 编写单元测试
  - File: pkg/*/*_test.go
  - 为所有包编写单元测试
  - Purpose: 确保代码质量
  - _Requirements: NFR - 测试策略_

- [ ] 5.2 编写集成测试
  - File: tests/integration/*_test.go
  - 测试完整优化流程
  - Purpose: 验证组件协作
  - _Requirements: NFR - 测试策略_

- [x] 5.3 更新项目文档
  - File: README.md
  - 更新使用说明、配置文档
  - Purpose: 用户文档
  - _Requirements: NFR - 可用性_
