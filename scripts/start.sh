#!/usr/bin/env bash

# NextGen Text2SQL Desktop v2.0.0 — Electron Application Launcher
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
    printf '%b\n' "${BOLD}${BLUE}║${NC}  ${BOLD}NextGen Text2SQL Desktop${NC} v2.0.0 — Electron       ${BLUE}║${NC}"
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

check_node() {
    check_cmd node
}

check_npm() {
    check_cmd npm
}

check_deps() {
    if [ ! -d "node_modules" ]; then
        printf '%b\n' "${YELLOW}  ⚠ Dependencies missing. Installing...${NC}"
        npm install --ignore-scripts --legacy-peer-deps
        printf '%b\n' "${GREEN}  ✓ Dependencies installed${NC}"
        printf '%b\n' ""
    fi
}

dev_mode() {
    printf '%b\n' "${CYAN}▶ Development Mode${NC}"
    printf '%b\n' ""

    check_deps

    if [ ! -f "out/main/index.js" ]; then
        printf '%b\n' "${YELLOW}  ⚠ No build found. Building first...${NC}"
        printf '%b\n' ""
        npm run build
        printf '%b\n' ""
    fi

    printf '%b\n' "${BLUE}  Launching Electron...${NC}"
    printf '%b\n' "${YELLOW}  (Run 'npm run build' first if you need fresh code)${NC}"
    printf '%b\n' ""
    npx electron out/main/index.js
}

build_mode() {
    printf '%b\n' "${CYAN}▶ Build Mode${NC}"
    printf '%b\n' ""

    check_deps

    printf '%b\n' "${BLUE}  Building Electron application...${NC}"
    printf '%b\n' ""
    npm run build
    printf '%b\n' ""
    printf '%b\n' "${GREEN}✓ Build complete${NC}"
    printf '%b\n' ""
    printf '%b\n' "  ${BOLD}Output:${NC}"
    printf '%b\n' "    out/main/       (main process)"
    printf '%b\n' "    out/preload/    (preload scripts)"
    printf '%b\n' "    out/renderer/   (renderer process)"
}

test_mode() {
    printf '%b\n' "${CYAN}▶ Test Mode${NC}"
    printf '%b\n' ""

    check_deps

    printf '%b\n' "${BLUE}  Running test suite...${NC}"
    printf '%b\n' ""
    npm test
}

open_mode() {
    printf '%b\n' "${CYAN}▶ Open Built Application${NC}"
    printf '%b\n' ""

    if [ ! -f "out/main/index.js" ]; then
        printf '%b\n' "${YELLOW}  ⚠ No built application found.${NC}"
        printf '%b\n' ""
        printf '%b\n' "  Run ${BOLD}bash scripts/start.sh build${NC} first."
        exit 1
    fi

    printf '%b\n' "${GREEN}  ✓ Found built application${NC}"
    printf '%b\n' "${BLUE}  Launching...${NC}"
    printf '%b\n' ""
    npx electron out/main/index.js
}

print_usage() {
    printf '%b\n' "Usage: bash scripts/start.sh [dev|build|test|open]"
    printf '%b\n' ""
    printf '%b\n' "Commands:"
    printf '%b\n' "  dev    Launch the built application (default)"
    printf '%b\n' "  build  Build the Electron application for production"
    printf '%b\n' "  test   Run the test suite"
    printf '%b\n' "  open   Open the previously built application"
    printf '%b\n' ""
    printf '%b\n' "Examples:"
    printf '%b\n' "  bash scripts/start.sh           # Start dev mode"
    printf '%b\n' "  bash scripts/start.sh dev       # Start dev mode"
    printf '%b\n' "  bash scripts/start.sh build     # Build application"
    printf '%b\n' "  bash scripts/start.sh test      # Run tests"
    printf '%b\n' "  bash scripts/start.sh open      # Run built app"
    printf '%b\n' ""
    printf '%b\n' "Requirements:"
    printf '%b\n' "  • Node.js 16.13+"
    printf '%b\n' "  • npm"
    printf '%b\n' ""
}

# Validate environment
validate_env() {
    if ! check_node; then
        printf '%b\n' "${RED}✗ Node.js is required but not installed.${NC}"
        printf '%b\n' "  Install Node.js 16.13+ from https://nodejs.org/"
        exit 1
    fi

    if ! check_npm; then
        printf '%b\n' "${RED}✗ npm is required but not installed.${NC}"
        exit 1
    fi

    NODE_VERSION=$(node --version | sed 's/v//')
    printf '%b\n' "${GREEN}  ✓ Node.js ${NODE_VERSION} found${NC}"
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
    open|run)
        open_mode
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
