# Contributing to Cloudflare Edge Accelerator

[简体中文](#中文) | [English](#english)

---

<a name="english"></a>
## English

Thank you for your interest in contributing to Cloudflare Edge Accelerator! This document provides guidelines and instructions for contributing.

### Code of Conduct

By participating in this project, you agree to maintain a respectful and inclusive environment for everyone.

### How to Contribute

#### Reporting Bugs

1. Check if the bug has already been reported in [Issues](https://github.com/yangzun2/cloudflare-edge-accelerator/issues)
2. If not, create a new issue with:
   - A clear, descriptive title
   - Steps to reproduce the bug
   - Expected behavior vs actual behavior
   - Your environment (OS, Go version, etc.)
   - Relevant logs or error messages

#### Suggesting Features

1. Check existing issues for similar suggestions
2. Create a new issue with the `enhancement` label
3. Describe the feature and its use case
4. Explain why this feature would be useful

#### Pull Requests

1. Fork the repository
2. Create a feature branch from `main`:
   ```bash
   git checkout -b feature/your-feature-name
   ```
3. Make your changes following our coding standards
4. Write or update tests as needed
5. Run tests and linting:
   ```bash
   go test ./...
   task lint
   ```
6. Commit your changes with a clear message
7. Push to your fork and submit a pull request

### Development Setup

```bash
# Clone the repository
git clone https://github.com/yangzun2/cloudflare-edge-accelerator.git
cd cloudflare-edge-accelerator

# Install dependencies
go mod download

# Build
go build -o bin/cea ./cmd/cea

# Run tests
go test ./...

# Run linting
task lint
```

### Coding Standards

#### Go Code Style

- Use `gofmt` for formatting
- Follow [Effective Go](https://golang.org/doc/effective_go) guidelines
- Run `golangci-lint` before committing
- Keep functions small and focused
- Write meaningful comments for exported functions

#### Commit Messages

Follow the conventional commits format:

```
type(scope): description

[optional body]

[optional footer]
```

Types:
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation changes
- `style`: Code style changes (formatting, etc.)
- `refactor`: Code refactoring
- `test`: Adding or updating tests
- `chore`: Maintenance tasks

Examples:
```
feat(hosts): add support for IPv6 addresses
fix(speedtest): handle timeout errors gracefully
docs(readme): add installation instructions
```

#### Testing

- Write unit tests for new functionality
- Maintain or improve test coverage
- Use table-driven tests where appropriate
- Mock external dependencies

### Project Structure

```
cmd/cea/          # Main application entry point
pkg/              # Public packages
  config/         # Configuration management
  daemon/         # Daemon controller
  dns/            # DNS resolution
  hosts/          # Hosts file management
  optimizer/      # IP optimization
  service/        # Service management
  speedtest/      # Speed testing
internal/utils/   # Internal utilities
```

### Questions?

Feel free to open an issue for any questions about contributing.

---

<a name="中文"></a>
## 中文

感谢您有兴趣为 Cloudflare Edge Accelerator 做出贡献！本文档提供了贡献指南和说明。

### 行为准则

参与本项目即表示您同意为所有人维护一个尊重和包容的环境。

### 如何贡献

#### 报告 Bug

1. 在 [Issues](https://github.com/yangzun2/cloudflare-edge-accelerator/issues) 中检查是否已有相同的 Bug 报告
2. 如果没有，创建新的 Issue，包含：
   - 清晰、描述性的标题
   - 重现 Bug 的步骤
   - 预期行为与实际行为
   - 您的环境（操作系统、Go 版本等）
   - 相关日志或错误信息

#### 功能建议

1. 检查现有 Issue 是否有类似建议
2. 创建带有 `enhancement` 标签的新 Issue
3. 描述功能及其使用场景
4. 解释为什么这个功能会有用

#### Pull Request

1. Fork 仓库
2. 从 `main` 创建功能分支：
   ```bash
   git checkout -b feature/your-feature-name
   ```
3. 按照编码规范进行修改
4. 根据需要编写或更新测试
5. 运行测试和 lint 检查：
   ```bash
   go test ./...
   task lint
   ```
6. 使用清晰的提交信息提交更改
7. 推送到您的 Fork 并提交 Pull Request

### 开发环境设置

```bash
# 克隆仓库
git clone https://github.com/yangzun2/cloudflare-edge-accelerator.git
cd cloudflare-edge-accelerator

# 安装依赖
go mod download

# 构建
go build -o bin/cea ./cmd/cea

# 运行测试
go test ./...

# 运行 lint 检查
task lint
```

### 编码规范

#### Go 代码风格

- 使用 `gofmt` 格式化代码
- 遵循 [Effective Go](https://golang.org/doc/effective_go) 指南
- 提交前运行 `golangci-lint`
- 保持函数小而专注
- 为导出的函数编写有意义的注释

#### 提交信息

遵循约定式提交格式：

```
type(scope): description

[可选的正文]

[可选的页脚]
```

类型：
- `feat`: 新功能
- `fix`: Bug 修复
- `docs`: 文档更改
- `style`: 代码风格更改（格式化等）
- `refactor`: 代码重构
- `test`: 添加或更新测试
- `chore`: 维护任务

示例：
```
feat(hosts): 添加 IPv6 地址支持
fix(speedtest): 优雅处理超时错误
docs(readme): 添加安装说明
```

#### 测试

- 为新功能编写单元测试
- 保持或提高测试覆盖率
- 适当使用表驱动测试
- Mock 外部依赖

### 有问题？

如有任何关于贡献的问题，请随时创建 Issue。
