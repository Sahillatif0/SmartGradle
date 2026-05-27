#!/bin/bash

set -e

INSTALL_DIR="${HOME}/.local/bin"
REPO="smartgradle/cli"

echo "Installing SmartGradle..."

# Detect OS
if [[ "$OSTYPE" == "darwin"* ]]; then
    PLATFORM="darwin"
elif [[ "$OSTYPE" == "linux-gnu"* ]]; then
    PLATFORM="linux"
else
    echo "Unsupported OS: $OSTYPE"
    exit 1
fi

# Detect architecture
ARCH=$(uname -m)
case $ARCH in
    x86_64)
        ARCH="amd64"
        ;;
    arm64|aarch64)
        ARCH="arm64"
        ;;
    *)
        echo "Unsupported architecture: $ARCH"
        exit 1
        ;;
esac

VERSION=$(curl -s https://api.github.com/repos/${REPO}/releases/latest | grep -o '"tag_name":.*' | cut -d'"' -f4)
if [ -z "$VERSION" ]; then
    VERSION="v0.1.0"
fi

TARFILE="smartgradle-${PLATFORM}-${ARCH}.tar.gz"
URL="https://github.com/${REPO}/releases/download/${VERSION}/${TARFILE}"

mkdir -p "$INSTALL_DIR"

echo "Downloading ${TARFILE}..."
curl -fsSL "$URL" -o "/tmp/${TARFILE}"

echo "Extracting..."
tar -xzf "/tmp/${TARFILE}" -C "$INSTALL_DIR"
rm "/tmp/${TARFILE}"

echo "✓ SmartGradle installed to ${INSTALL_DIR}/smartgradle"

if command -v smartgradle &> /dev/null; then
    echo "Run 'smartgradle --version' to verify installation"
fi
