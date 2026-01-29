# Cloudflare Edge Accelerator - Claude Code 项目指南

## 代码规范

### 自动格式化和 Lint

每次编写或修改 Go 代码后，必须执行以下命令确保代码质量：

```bash
# 格式化代码
gofmt -w .

# 运行 lint 检查
task lint
```

**重要**：在提交代码前，确保 `task lint` 通过，无任何错误。

### Go 代码风格

- 使用 `gofmt` 标准格式化
- 遵循 golangci-lint 规则（配置见 `.golangci.yml`）
- 中文注释用于用户可见的日志和错误信息
- 英文注释用于代码文档和内部注释

## 项目结构

```
cmd/cea/          # 主程序入口
pkg/              # 核心功能包
  config/         # 配置管理
  daemon/         # 守护进程控制
  dns/            # DNS 解析
  healthcheck/    # 健康检查
  hosts/          # hosts 文件管理
  optimizer/      # IP 优化器
  service/        # 系统服务管理
  speedtest/      # 速度测试
internal/utils/   # 内部工具函数
scripts/          # 安装脚本
```

## 常用命令

```bash
# 编译
go build ./...

# 编译 Linux 版本
GOOS=linux GOARCH=amd64 go build -o bin/cea ./cmd/cea

# 运行测试
go test ./...

# Lint 检查
task lint

# 单次优化运行
./bin/cea -once -domains "example.com"
```

## 跨平台兼容性

项目需要支持 Windows、Mac、Linux 三个平台，避免使用平台特定的 API。
