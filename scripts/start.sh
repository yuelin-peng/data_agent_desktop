#!/usr/bin/env bash

# DataAgent Desktop v3.0.0 — Wails v3 Application Launcher
# Usage: bash scripts/start.sh [dev|build|test|open]
#
# This is a DESKTOP APPLICATION. It runs in its own native window.
# It does NOT open in a web browser. It does NOT require a backend server.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

cd "$PROJECT_ROOT"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
BOLD='\033[1m'
NC='\033[0m'

print_header() {
    printf '%b\n' ""
    printf '%b\n' "${BOLD}${BLUE}╔══════════════════════════════════════════════════════╗${NC}"
    printf '%b\n' "${BOLD}${BLUE}║${NC}  ${BOLD}DataAgent Desktop${NC} v3.0.0 — Wails v3              ${BLUE}║${NC}"
    printf '%b\n' "${BOLD}${BLUE}║${NC}  Natural Language Database Query Tool               ${BLUE}║${NC}"
    printf '%b\n' "${BOLD}${BLUE}╚══════════════════════════════════════════════════════╝${NC}"
    printf '%b\n' ""
    printf '%b\n' "  ${CYAN}This is a desktop application.${NC}"
    printf '%b\n' "  It opens in its own native window — not a browser."
    printf '%b\n' ""
}

check_cmd() {
    command -v "$1" >/dev/null 2>&1
}

check_go() {
    check_cmd go
}

check_node() {
    check_cmd node
}

check_npm() {
    check_cmd npm
}

check_wails() {
    check_cmd wails3
}

check_deps() {
    if [ ! -d "frontend/node_modules" ]; then
        printf '%b\n' "${YELLOW}  ⚠ Frontend dependencies missing. Installing...${NC}"
        cd frontend
        npm install
        cd ..
        printf '%b\n' "${GREEN}  ✓ Dependencies installed${NC}"
        printf '%b\n' ""
    fi
}

dev_mode() {
    printf '%b\n' "${CYAN}▶ Development Mode${NC}"
    printf '%b\n' ""

    check_deps

    printf '%b\n' "${BLUE}  Launching Wails v3 dev server...${NC}"
    printf '%b\n' ""
    wails3 dev -config ./build/config.yml
}

build_mode() {
    printf '%b\n' "${CYAN}▶ Build Mode${NC}"
    printf '%b\n' ""

    check_deps

    printf '%b\n' "${BLUE}  Building Wails v3 application...${NC}"
    printf '%b\n' ""
    wails3 build -config ./build/config.yml
    printf '%b\n' ""
    printf '%b\n' "${GREEN}✓ Build complete${NC}"
    printf '%b\n' ""
    printf '%b\n' "  ${BOLD}Output:${NC}"
    printf '%b\n' "    bin/            (built application)"
    printf '%b\n' ""
}

test_mode() {
    printf '%b\n' "${CYAN}▶ Test Mode${NC}"
    printf '%b\n' ""

    printf '%b\n' "${BLUE}  Running test suite...${NC}"
    printf '%b\n' ""
    ./scripts/test.sh
}

print_usage() {
    printf '%b\n' "Usage: bash scripts/start.sh [dev|build|test]"
    printf '%b\n' ""
    printf '%b\n' "Commands:"
    printf '%b\n' "  dev    Launch the application in development mode (default)"
    printf '%b\n' "  build  Build the Wails v3 application for production"
    printf '%b\n' "  test   Run the full test suite"
    printf '%b\n' ""
    printf '%b\n' "Examples:"
    printf '%b\n' "  bash scripts/start.sh           # Start dev mode"
    printf '%b\n' "  bash scripts/start.sh dev       # Start dev mode"
    printf '%b\n' "  bash scripts/start.sh build     # Build application"
    printf '%b\n' "  bash scripts/start.sh test      # Run tests"
    printf '%b\n' ""
    printf '%b\n' "Requirements:"
    printf '%b\n' "  • Go 1.26+"
    printf '%b\n' "  • Node.js 18+"
    printf '%b\n' "  • npm"
    printf '%b\n' "  • Wails v3 CLI (wails3)"
    printf '%b\n' ""
}

# Validate environment
validate_env() {
    if ! check_go; then
        printf '%b\n' "${RED}✗ Go is required but not installed.${NC}"
        printf '%b\n' "  Install Go 1.26+ from https://go.dev/dl/"
        exit 1
    fi

    if ! check_node; then
        printf '%b\n' "${RED}✗ Node.js is required but not installed.${NC}"
        printf '%b\n' "  Install Node.js 18+ from https://nodejs.org/"
        exit 1
    fi

    if ! check_npm; then
        printf '%b\n' "${RED}✗ npm is required but not installed.${NC}"
        exit 1
    fi

    GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
    NODE_VERSION=$(node --version | sed 's/v//')
    printf '%b\n' "${GREEN}  ✓ Go ${GO_VERSION} found${NC}"
    printf '%b\n' "${GREEN}  ✓ Node.js ${NODE_VERSION} found${NC}"

    if ! check_wails; then
        printf '%b\n' "${YELLOW}  ⚠ Wails v3 CLI not found. Install with:${NC}"
        printf '%b\n' "     go install github.com/wailsapp/wails/v3/cmd/wails3@latest"
    fi
}

# Main
print_header
validate_env

MODE="${1:-dev}"

case "$MODE" in
    dev|start)
        dev_mode
        ;;
    build)
        build_mode
        ;;
    test)
        test_mode
        ;;
    help|--help|-h)
        print_usage
        exit 0
        ;;
    *)
        printf '%b\n' "${RED}✗ Unknown command: $MODE${NC}"
        print_usage
        exit 1
        ;;
esac
