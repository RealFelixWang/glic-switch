# glic-switch

One command to enable Google Gemini in Chrome.

## Why?

Chrome's Gemini feature (Glic) requires specific config fields that Chrome resets on every launch. `glic-switch` patches the config before each start, so Gemini stays enabled.

## Install

### Homebrew (macOS/Linux)

```bash
brew tap yourname/tap
brew install glic-switch
```

### Manual Download

Download from [GitHub Releases](https://github.com/yourname/glic-switch/releases) and add to your PATH.

### Build from Source

```bash
git clone https://github.com/yourname/glic-switch.git
cd glic-switch
make install
```

## Usage

```bash
# Enable Gemini + launch Chrome
glic-switch on

# Disable Gemini + launch Chrome
glic-switch off

# Check current config status
glic-switch status

# Launch Chrome without changing config
glic-switch launch
```

### Options

```bash
--json        # JSON output (for scripts)
--dry-run     # Preview changes without writing
--version     # Show version
```

## How It Works

```
glic-switch on
  → Stop Chrome
  → Patch Local State config
  → Launch Chrome
  → Gemini available!
```

## Supported

- **OS:** macOS, Linux, Windows
- **Chrome:** 147+ (Glic feature requirement)

## License

MIT
