#!/bin/bash

# RT-950 Firmware Encryption Tool - Multi-platform Build Script
# This script builds binaries for macOS, Linux, and Windows

set -e

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
APP_NAME="rt950crypt"
DIST_DIR="dist"
VERSION=$(git describe --tags --always --dirty 2>/dev/null || echo "dev")

echo -e "${BLUE}Building ${APP_NAME} v${VERSION}${NC}"
echo ""

# Create dist directory
rm -rf "$DIST_DIR"
mkdir -p "$DIST_DIR"

# Build function
build() {
    local GOOS=$1
    local GOARCH=$2
    local OUTPUT=$3

    echo -e "${GREEN}Building for ${GOOS}/${GOARCH}...${NC}"

    GOOS=$GOOS GOARCH=$GOARCH go build \
        -ldflags "-s -w -X main.version=${VERSION}" \
        -o "${DIST_DIR}/${OUTPUT}" \
        .

    echo "  ✓ ${OUTPUT}"
}

# macOS builds
build darwin amd64 "${APP_NAME}-darwin-amd64"
build darwin arm64 "${APP_NAME}-darwin-arm64"

# Linux builds
build linux amd64 "${APP_NAME}-linux-amd64"
build linux arm64 "${APP_NAME}-linux-arm64"

# Windows builds
build windows amd64 "${APP_NAME}-windows-amd64.exe"

echo ""
echo -e "${GREEN}Build complete!${NC}"
echo ""
echo "Binaries created in ${DIST_DIR}/:"
ls -lh "${DIST_DIR}/"

# Create checksums
echo ""
echo -e "${BLUE}Generating checksums...${NC}"
cd "${DIST_DIR}"
shasum -a 256 * > checksums.txt
cd ..
echo "  ✓ checksums.txt"

echo ""
echo -e "${GREEN}All done! 🎉${NC}"
