#!/usr/bin/env bash
set -e

# glic-switch one-line installer for Linux and macOS
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/fxw-labs/glic-switch/main/install.sh | bash

REPO="fxw-labs/glic-switch"
BINARY="glic-switch"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

info() {
    printf "${BLUE}==>${NC} %s\n" "$1"
}

success() {
    printf "${GREEN}✅ %s${NC}\n" "$1"
}

warn() {
    printf "${YELLOW}⚠️  %s${NC}\n" "$1"
}

error() {
    printf "${RED}❌ %s${NC}\n" "$1" >&2
    exit 1
}

# 1. Detect OS
OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
case "$OS" in
    darwin)
        PLATFORM="darwin"
        ;;
    linux)
        PLATFORM="linux"
        ;;
    *)
        error "Unsupported operating system: $OS. glic-switch supports macOS, Linux, and Windows."
        ;;
esac

# 2. Detect Architecture
ARCH="$(uname -m)"
case "$ARCH" in
    x86_64|amd64)
        ARCH="amd64"
        ;;
    arm64|aarch64)
        ARCH="arm64"
        ;;
    *)
        error "Unsupported architecture: $ARCH. glic-switch supports amd64 and arm64."
        ;;
esac

info "Detected platform: ${PLATFORM}_${ARCH}"

# 3. Create temporary directory
TMP_DIR="$(mktemp -d 2>/dev/null || mktemp -d -t 'glic-switch')"
cleanup() {
    rm -rf "$TMP_DIR"
}
trap cleanup EXIT

# 4. Download latest archive
TAR_NAME="${BINARY}_${PLATFORM}_${ARCH}.tar.gz"
DOWNLOAD_URL="https://github.com/${REPO}/releases/latest/download/${TAR_NAME}"

info "Downloading ${DOWNLOAD_URL}..."
if command -v curl >/dev/null 2>&1; then
    curl -fsSL "$DOWNLOAD_URL" -o "${TMP_DIR}/${TAR_NAME}"
elif command -v wget >/dev/null 2>&1; then
    wget -q "$DOWNLOAD_URL" -O "${TMP_DIR}/${TAR_NAME}"
else
    error "Neither curl nor wget was found. Please install curl or wget."
fi

# 5. Extract binary
info "Extracting ${TAR_NAME}..."
tar -xzf "${TMP_DIR}/${TAR_NAME}" -C "${TMP_DIR}"

if [ ! -f "${TMP_DIR}/${BINARY}" ]; then
    error "Binary ${BINARY} not found in archive."
fi
chmod +x "${TMP_DIR}/${BINARY}"

# 6. Determine install directory
if [ -n "$INSTALL_DIR" ]; then
    TARGET_DIR="$INSTALL_DIR"
    mkdir -p "$TARGET_DIR"
elif [ -w "/usr/local/bin" ]; then
    TARGET_DIR="/usr/local/bin"
elif command -v sudo >/dev/null 2>&1 && [ -t 0 ]; then
    TARGET_DIR="/usr/local/bin"
    USE_SUDO=1
else
    TARGET_DIR="${HOME}/.local/bin"
    mkdir -p "$TARGET_DIR"
fi

info "Installing to ${TARGET_DIR}/${BINARY}..."
if [ "$USE_SUDO" = "1" ]; then
    sudo cp "${TMP_DIR}/${BINARY}" "${TARGET_DIR}/${BINARY}"
    sudo chmod +x "${TARGET_DIR}/${BINARY}"
else
    cp "${TMP_DIR}/${BINARY}" "${TARGET_DIR}/${BINARY}"
    chmod +x "${TARGET_DIR}/${BINARY}"
fi

# 7. Verification and PATH check
success "Successfully installed ${BINARY} to ${TARGET_DIR}/${BINARY}!"

if command -v "$BINARY" >/dev/null 2>&1; then
    VERSION="$("$BINARY" --version 2>/dev/null || true)"
    if [ -n "$VERSION" ]; then
        info "Installed version: ${VERSION}"
    fi
else
    warn "${TARGET_DIR} is not in your PATH."
    echo ""
    echo "To add it to your PATH, append the following line to your shell configuration file:"
    echo ""
    if [ -n "$ZSH_VERSION" ] || [ "$SHELL" = "*/zsh" ]; then
        echo "  echo 'export PATH=\"${TARGET_DIR}:\$PATH\"' >> ~/.zshrc && source ~/.zshrc"
    else
        echo "  echo 'export PATH=\"${TARGET_DIR}:\$PATH\"' >> ~/.bashrc && source ~/.bashrc"
    fi
    echo ""
fi

echo ""
success "Run 'glic-switch on' to enable Gemini in Chrome!"
