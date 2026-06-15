# glic-switch

[English](#english) | [中文](#中文)

---

## English

### One command to enable Google Gemini in Chrome

`glic-switch` is a cross-platform CLI tool that enables Google Gemini (Glic) feature in Chrome with a single command. Chrome resets Gemini configuration on every launch, so `glic-switch` patches the config before each start to keep Gemini enabled.

### Why?

Chrome's Gemini feature (Glic) requires specific configuration fields that Chrome resets on every launch. This means you have to manually edit the `Local State` file every time you start Chrome. `glic-switch` automates this process - just run one command and Gemini stays enabled.

### Features

- **Simple**: One command to enable/disable Gemini
- **Cross-platform**: Works on macOS, Linux, and Windows
- **No dependencies**: Single binary, no runtime required
- **Safe**: Restores original config when disabling
- **Scriptable**: JSON output for automation

### Installation

#### Homebrew (macOS/Linux) - Recommended

```bash
brew tap RealFelixWang/tap
brew install glic-switch
```

#### Manual Download

Download the latest release for your platform from [GitHub Releases](https://github.com/RealFelixWang/glic-switch/releases):

| Platform | Architecture | Download |
|----------|--------------|----------|
| macOS | Intel | `glic-switch_darwin_amd64.tar.gz` |
| macOS | Apple Silicon | `glic-switch_darwin_arm64.tar.gz` |
| Linux | x86_64 | `glic-switch_linux_amd64.tar.gz` |
| Linux | ARM64 | `glic-switch_linux_arm64.tar.gz` |
| Windows | x86_64 | `glic-switch_windows_amd64.zip` |
| Windows | ARM64 | `glic-switch_windows_arm64.zip` |

Then add the binary to your PATH:

```bash
# macOS/Linux
tar -xzf glic-switch_*.tar.gz
chmod +x glic-switch
sudo mv glic-switch /usr/local/bin/

# Windows (PowerShell)
Expand-Archive glic-switch_*.zip -DestinationPath $env:LOCALAPPDATA\Programs\glic-switch
$env:PATH += ";$env:LOCALAPPDATA\Programs\glic-switch"
```

#### Build from Source

```bash
git clone https://github.com/RealFelixWang/glic-switch.git
cd glic-switch
make install
```

Requires Go 1.22+.

### Usage

#### Enable Gemini

```bash
glic-switch on
```

This will:
1. Stop Chrome if running
2. Patch the `Local State` config file
3. Launch Chrome with Gemini enabled

Output:
```
Stopping Chrome... done
Enabling Gemini...
  ✅ launcher_enabled
  ✅ multi_instance
  ✅ variations_country
  ✅ safe_seed_permanent
  ✅ safe_seed_session

Starting Chrome... done

Gemini activated!
```

#### Disable Gemini

```bash
glic-switch off
```

This will:
1. Stop Chrome if running
2. Restore original config (set variations to `cn`)
3. Launch Chrome without Gemini

Output:
```
Stopping Chrome... done
Disabling Gemini...
  ✅ removed glic config
  ✅ restored variations to cn

Starting Chrome... done

Gemini deactivated!
```

#### Check Status

```bash
glic-switch status
```

Output:
```
Gemini (Glic) Status:
  launcher_enabled:        ✅ true
  multi_instance:          ✅ true
  variations_country:      ✅ us
  safe_seed_permanent:     ✅ us
  safe_seed_session:       ✅ us

Status: ACTIVE
```

#### Launch Chrome Only

```bash
glic-switch launch
```

Starts Chrome without changing any configuration.

### Command Line Options

| Flag | Description |
|------|-------------|
| `--json` | Output in JSON format (useful for scripts) |
| `--dry-run` | Preview changes without writing to config |
| `--version` | Show version |
| `--help` | Show help |

#### JSON Output Example

```bash
glic-switch status --json
```

```json
{
  "launcher_enabled": true,
  "multi_instance": true,
  "variations_country": "us",
  "safe_seed_permanent": "us",
  "safe_seed_session": "us",
  "status": "ACTIVE"
}
```

#### Dry Run Example

```bash
glic-switch on --dry-run
```

```
Stopping Chrome... done
Enabling Gemini...
[dry-run] Would enable Gemini config
```

### How It Works

Chrome stores its configuration in a JSON file called `Local State`:

- **macOS**: `~/Library/Application Support/Google/Chrome/Local State`
- **Linux**: `~/.config/google-chrome/Local State`
- **Windows**: `%LOCALAPPDATA%\Google\Chrome\User Data\Local State`

`glic-switch` modifies these fields in the config:

| Field | Value | Description |
|-------|-------|-------------|
| `glic.launcher_enabled` | `true` | Gemini feature toggle |
| `glic.multi_instance_enabled_by_tier` | `true` | Multi-instance support |
| `browser.variations_country` | `us` | Browser variation country |
| `variations_country` | `us` | Variation country |
| `variations_safe_seed_permanent_consistency_country` | `us` | Permanent consistency country |
| `variations_safe_seed_session_consistency_country` | `us` | Session consistency country |

Chrome resets some of these fields on every launch, which is why you need to run `glic-switch on` each time.

### Requirements

- **Chrome**: Version 147 or higher (Glic feature requirement)
- **OS**: macOS 12+, Linux (glibc 2.17+), Windows 10+
- **Network**: You may need a VPN to access Gemini services

### Troubleshooting

#### Gemini doesn't appear

1. Make sure Chrome version is 147+
2. Run `glic-switch status` to check configuration
3. Check if you need VPN (Gemini may be region-restricted)

#### Command not found

After installing, make sure the binary is in your PATH:

```bash
# Check if glic-switch is in PATH
which glic-switch

# If not found, add to PATH
export PATH=$PATH:/usr/local/bin
```

#### Permission denied

Don't run with `sudo`. The tool needs to access your user's Chrome config, which doesn't require elevated permissions.

### Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

## 中文

### 一条命令启用 Chrome 中的 Google Gemini

`glic-switch` 是一个跨平台的命令行工具，可以一条命令启用 Chrome 中的 Google Gemini (Glic) 功能。Chrome 每次启动都会重置 Gemini 配置，所以 `glic-switch` 会在每次启动前修补配置，保持 Gemini 启用状态。

### 为什么需要这个工具？

Chrome 的 Gemini 功能需要特定的配置字段，但 Chrome 每次启动都会重置这些字段。这意味着每次启动 Chrome 都要手动编辑 `Local State` 文件。`glic-switch` 自动化了这个过程 - 只需运行一条命令，Gemini 就能保持启用。

### 功能特点

- **简单**：一条命令启用/禁用 Gemini
- **跨平台**：支持 macOS、Linux 和 Windows
- **无依赖**：单个二进制文件，无需运行时环境
- **安全**：禁用时会恢复原始配置
- **可脚本化**：支持 JSON 输出，便于自动化

### 安装方法

#### Homebrew (macOS/Linux) - 推荐

```bash
brew tap RealFelixWang/tap
brew install glic-switch
```

#### 手动下载

从 [GitHub Releases](https://github.com/RealFelixWang/glic-switch/releases) 下载适合你平台的最新版本：

| 平台 | 架构 | 下载文件 |
|------|------|----------|
| macOS | Intel | `glic-switch_darwin_amd64.tar.gz` |
| macOS | Apple Silicon | `glic-switch_darwin_arm64.tar.gz` |
| Linux | x86_64 | `glic-switch_linux_amd64.tar.gz` |
| Linux | ARM64 | `glic-switch_linux_arm64.tar.gz` |
| Windows | x86_64 | `glic-switch_windows_amd64.zip` |
| Windows | ARM64 | `glic-switch_windows_arm64.zip` |

然后将二进制文件添加到 PATH：

```bash
# macOS/Linux
tar -xzf glic-switch_*.tar.gz
chmod +x glic-switch
sudo mv glic-switch /usr/local/bin/

# Windows (PowerShell)
Expand-Archive glic-switch_*.zip -DestinationPath $env:LOCALAPPDATA\Programs\glic-switch
$env:PATH += ";$env:LOCALAPPDATA\Programs\glic-switch"
```

#### 从源码编译

```bash
git clone https://github.com/RealFelixWang/glic-switch.git
cd glic-switch
make install
```

需要 Go 1.22+。

### 使用方法

#### 启用 Gemini

```bash
glic-switch on
```

执行流程：
1. 如果 Chrome 正在运行，先关闭
2. 修改 `Local State` 配置文件
3. 启动 Chrome，Gemini 已启用

输出示例：
```
Stopping Chrome... done
Enabling Gemini...
  ✅ launcher_enabled
  ✅ multi_instance
  ✅ variations_country
  ✅ safe_seed_permanent
  ✅ safe_seed_session

Starting Chrome... done

Gemini activated!
```

#### 禁用 Gemini

```bash
glic-switch off
```

执行流程：
1. 如果 Chrome 正在运行，先关闭
2. 恢复原始配置（将 variations 设置为 `cn`）
3. 启动 Chrome，Gemini 已禁用

输出示例：
```
Stopping Chrome... done
Disabling Gemini...
  ✅ removed glic config
  ✅ restored variations to cn

Starting Chrome... done

Gemini deactivated!
```

#### 检查状态

```bash
glic-switch status
```

输出示例：
```
Gemini (Glic) Status:
  launcher_enabled:        ✅ true
  multi_instance:          ✅ true
  variations_country:      ✅ us
  safe_seed_permanent:     ✅ us
  safe_seed_session:       ✅ us

Status: ACTIVE
```

#### 仅启动 Chrome

```bash
glic-switch launch
```

启动 Chrome 但不修改任何配置。

### 命令行选项

| 选项 | 说明 |
|------|------|
| `--json` | 以 JSON 格式输出（适用于脚本） |
| `--dry-run` | 预览更改但不写入配置 |
| `--version` | 显示版本号 |
| `--help` | 显示帮助信息 |

#### JSON 输出示例

```bash
glic-switch status --json
```

```json
{
  "launcher_enabled": true,
  "multi_instance": true,
  "variations_country": "us",
  "safe_seed_permanent": "us",
  "safe_seed_session": "us",
  "status": "ACTIVE"
}
```

#### 预览模式示例

```bash
glic-switch on --dry-run
```

```
Stopping Chrome... done
Enabling Gemini...
[dry-run] Would enable Gemini config
```

### 工作原理

Chrome 将配置存储在一个名为 `Local State` 的 JSON 文件中：

- **macOS**: `~/Library/Application Support/Google/Chrome/Local State`
- **Linux**: `~/.config/google-chrome/Local State`
- **Windows**: `%LOCALAPPDATA%\Google\Chrome\User Data\Local State`

`glic-switch` 会修改配置中的以下字段：

| 字段 | 值 | 说明 |
|------|-----|------|
| `glic.launcher_enabled` | `true` | Gemini 功能开关 |
| `glic.multi_instance_enabled_by_tier` | `true` | 多实例支持 |
| `browser.variations_country` | `us` | 浏览器变体国家 |
| `variations_country` | `us` | 变体国家 |
| `variations_safe_seed_permanent_consistency_country` | `us` | 永久一致性国家 |
| `variations_safe_seed_session_consistency_country` | `us` | 会话一致性国家 |

Chrome 每次启动都会重置其中一些字段，这就是为什么每次都需要运行 `glic-switch on`。

### 系统要求

- **Chrome**: 147 版本或更高（Gemini 功能要求）
- **系统**: macOS 12+、Linux (glibc 2.17+)、Windows 10+
- **网络**: 可能需要 VPN 才能访问 Gemini 服务

### 常见问题

#### Gemini 没有出现

1. 确认 Chrome 版本是 147+
2. 运行 `glic-switch status` 检查配置状态
3. 检查是否需要 VPN（Gemini 可能有地区限制）

#### 命令未找到

安装后，确保二进制文件在 PATH 中：

```bash
# 检查 glic-switch 是否在 PATH 中
which glic-switch

# 如果未找到，添加到 PATH
export PATH=$PATH:/usr/local/bin
```

#### 权限被拒绝

不要使用 `sudo` 运行。该工具需要访问用户目录下的 Chrome 配置，不需要管理员权限。

### 贡献

欢迎贡献代码！请随时提交 Pull Request。

1. Fork 本仓库
2. 创建你的功能分支 (`git checkout -b feature/amazing-feature`)
3. 提交你的更改 (`git commit -m '添加新功能'`)
4. 推送到分支 (`git push origin feature/amazing-feature`)
5. 打开一个 Pull Request

### 许可证

本项目采用 MIT 许可证 - 详情请查看 [LICENSE](LICENSE) 文件。
