# glic-switch

English | [简体中文](README_zh.md)

[![GitHub release](https://img.shields.io/github/v/release/fxw-labs/glic-switch?color=blue)](https://github.com/fxw-labs/glic-switch/releases)
[![Downloads](https://img.shields.io/github/downloads/fxw-labs/glic-switch/total?color=orange)](https://github.com/fxw-labs/glic-switch/releases)
[![License](https://img.shields.io/github/license/fxw-labs/glic-switch)](LICENSE)
[![GitHub stars](https://img.shields.io/github/stars/fxw-labs/glic-switch?style=social)](https://github.com/fxw-labs/glic-switch/stargazers)

---

### One command to enable Google Gemini in Chrome

`glic-switch` is a cross-platform CLI tool that enables Google Gemini (Glic) feature in Chrome with a single command. Chrome resets Gemini configuration on every launch, so `glic-switch` patches the config before each start to keep Gemini enabled.

### Why?

Chrome's Gemini feature (Glic) requires specific configuration fields that Chrome resets on every launch. This means you have to manually edit the `Local State` file every time you start Chrome. `glic-switch` automates this process - just run one command and Gemini stays enabled.

### Features

- **Simple**: One command to enable/disable Gemini
- **Cross-platform**: Works on macOS, Linux, and Windows
- **No dependencies**: Single binary, no runtime required
- **Safe & Non-destructive**: Preserves all untouched Chrome settings and profile data
- **Comprehensive Patching**: Synchronizes `Local State`, Profile `Preferences`, and Chromium feature switches
- **Scriptable**: JSON output for automation

### Installation

#### One-Line Install (Recommended)

**macOS & Linux:**

```bash
curl -fsSL https://raw.githubusercontent.com/fxw-labs/glic-switch/main/install.sh | bash
```

**Windows (PowerShell):**

```powershell
irm https://raw.githubusercontent.com/fxw-labs/glic-switch/main/install.ps1 | iex
```

#### Homebrew (macOS/Linux)

```bash
brew tap fxw-labs/tap
brew install glic-switch
```

#### Manual Download

Download the latest release for your platform from [GitHub Releases](https://github.com/fxw-labs/glic-switch/releases):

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
git clone https://github.com/fxw-labs/glic-switch.git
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
2. Patch `Local State` and Profile `Preferences`
3. Launch Chrome with Gemini feature flags and country overrides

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
2. Restore original config (set variations to `cn` and disable flags)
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
  ✅ launcher_enabled          true
  ✅ multi_instance            true
  ✅ variations_country        us
  ✅ safe_seed_permanent       us
  ✅ safe_seed_session         us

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

### How It Works & Technical Insights

Chrome stores its configuration in `Local State` and Profile `Preferences`:

- **macOS**: `~/Library/Application Support/Google/Chrome/Local State`
- **Linux**: `~/.config/google-chrome/Local State`
- **Windows**: `%LOCALAPPDATA%\Google\Chrome\User Data\Local State`

`glic-switch` orchestrates several layers of Chromium mechanics:

| Layer | Key / Switch | Value | Description |
|-------|--------------|-------|-------------|
| `Local State` | `glic.launcher_enabled` | `true` | Enables the Glic launcher interface |
| `Local State` | `glic.multi_instance_enabled_by_tier` | `true` | Multi-instance capability flag |
| `Local State` | `variations_permanent_overridden_country` | `us` | Chromium official country override pref (from `variations_service.cc`) |
| `Local State` | `browser.variations_country` | `us` | Browser variation country |
| `Local State` | `variations_country` | `us` | Variations service country |
| `Local State` | `variations_safe_seed_permanent_consistency_country` | `us` | Safe seed permanent country |
| `Local State` | `variations_safe_seed_session_consistency_country` | `us` | Safe seed session country |
| `Preferences` | `glic.rollout_eligibility` | `true` | Profile-level rollout eligibility |
| `Preferences` | `glic.previously_not_allowed` | `false` | Unblocks feature restriction for the profile |
| `Preferences` | `glic.multi_instance_enabled_by_tier` | `true` | Profile-level multi-instance flag |
| `Chrome CLI` | `--variations-override-country=us` | - | Forces in-memory session country to US on startup |
| `Chrome CLI` | `--enable-features=Glic,GlicMultiWindow,GlicLauncher,GlicRolloutEligibility` | - | Enforces feature switches across browser sessions |

#### Known Pitfalls & Solutions

1. **Session Seed Reset (`safe_seed_session: cn`)**:
   - *Problem*: Chromium's variations service queries Google's seed servers periodically and resets `safe_seed_session_consistency_country` to the IP's actual geolocation (e.g. `cn`).
   - *Solution*: `glic-switch` configures the Chromium internal `variations_permanent_overridden_country: "us"` pref and starts Chrome with `--variations-override-country=us`, locking the session consistency country.

2. **Profile-level Multi-Instance Invalidation (`multi_instance: false`)**:
   - *Problem*: Multi-instance support is bound to individual Profile preferences (`Default/Preferences`) and runtime eligibility evaluation. Updating only `Local State` causes Chrome to discard the setting during sync.
   - *Solution*: `glic-switch` patches all Profile `Preferences` files (`rollout_eligibility: true`, `previously_not_allowed: false`, `multi_instance_enabled_by_tier: true`) and passes runtime feature overrides.

3. **Data Loss Prevention in `Local State`**:
   - *Problem*: Serializing a partial struct to `Local State` deletes thousands of unrelated Chrome keys (bookmarks, sync settings, extensions).
   - *Solution*: `glic-switch` utilizes raw JSON map decoding to preserve every unmanaged key and structure byte-for-byte.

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

Do not run with `sudo`. The tool needs to access your user's Chrome config, which doesn't require elevated permissions.

### Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Star History

[![Star History Chart](https://api.star-history.com/svg?repos=fxw-labs/glic-switch&type=Date)](https://star-history.com/#fxw-labs/glic-switch&Date)

### License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
