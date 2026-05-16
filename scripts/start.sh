#!/usr/bin/env bash

# DataAgent Desktop — Native Application Launcher
# Usage: bash scripts/start.sh [dev|build|open]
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
    printf '%b\n' "${BOLD}${BLUE}║${NC}     ${BOLD}DataAgent Desktop${NC} — Native Application        ${BLUE}║${NC}"
    printf '%b\n' "${BOLD}${BLUE}║${NC}     Natural Language Database Query Tool           ${BLUE}║${NC}"
    printf '%b\n' "${BOLD}${BLUE}╚══════════════════════════════════════════════════════╝${NC}"
    printf '%b\n' ""
    printf '%b\n' "  ${CYAN}This is a desktop application.${NC}"
    printf '%b\n' "  It opens in its own native window — not a browser."
    printf '%b\n' ""
}

check_cmd() {
    command -v "$1" >/dev/null 2>&1
}

check_wails3() {
    check_cmd wails3
}

check_node() {
    check_cmd node
}

check_go() {
    check_cmd go
}

dev_mode() {
    printf '%b\n' "${CYAN}▶ Development Mode${NC}"
    printf '%b\n' ""

    if ! check_go; then
        printf '%b\n' "${RED}✗ Go is required but not installed.${NC}"
        printf '%b\n' "  Install Go 1.26+ from https://go.dev/dl/"
        exit 1
    fi

    if ! check_node; then
        printf '%b\n' "${RED}✗ Node.js is required but not installed.${NC}"
        printf '%b\n' "  Install Node.js 16+ from https://nodejs.org/"
        exit 1
    fi

    # Install frontend deps if missing (use subshell so cd is safe)
    if [ ! -d "frontend/node_modules" ]; then
        printf '%b\n' "${YELLOW}  ⚠ Frontend dependencies missing. Installing...${NC}"
        (cd frontend && npm install)
        printf '%b\n' "${GREEN}  ✓ Dependencies installed${NC}"
        printf '%b\n' ""
    fi

    # Prefer wails3 dev if available
    if check_wails3; then
        printf '%b\n' "${GREEN}  ✓ Wails3 CLI found${NC}"
        printf '%b\n' "${BLUE}  Launching native desktop window...${NC}"
        printf '%b\n' ""
        wails3 dev -config ./build/config.yml
    else
        printf '%b\n' "${YELLOW}  ⚠ Wails3 CLI not found.${NC}"
        printf '%b\n' ""
        printf '%b\n' "  ${BOLD}To run as a native desktop window:${NC}"
        printf '%b\n' "    go install github.com/wailsapp/wails/v3/cmd/wails3@latest"
        printf '%b\n' ""
        printf '%b\n' "  ${BOLD}Falling back to Go desktop app shell...${NC}"
        printf '%b\n' ""

        # Build frontend first (use subshell so cd is safe)
        printf '%b\n' "${BLUE}  Building frontend for embedding...${NC}"
        (cd frontend && npm run build)
        printf '%b\n' "${GREEN}  ✓ Frontend built${NC}"
        printf '%b\n' ""

        # Run the desktop app entry point
        printf '%b\n' "${BLUE}  Starting desktop application...${NC}"
        printf '%b\n' ""
        go run main.go
    fi
}

build_mode() {
    printf '%b\n' "${CYAN}▶ Build Mode${NC}"
    printf '%b\n' ""

    if ! check_go; then
        printf '%b\n' "${RED}✗ Go is required but not installed.${NC}"
        exit 1
    fi

    if ! check_node; then
        printf '%b\n' "${RED}✗ Node.js is required but not installed.${NC}"
        exit 1
    fi

    if ! check_wails3; then
        printf '%b\n' "${RED}✗ Wails3 CLI is required for building.${NC}"
        printf '%b\n' "  Install: go install github.com/wailsapp/wails/v3/cmd/wails3@latest"
        exit 1
    fi

    printf '%b\n' "${BLUE}  Building standalone executable...${NC}"
    printf '%b\n' ""
    wails3 build -config ./build/config.yml
    printf '%b\n' ""
    printf '%b\n' "${GREEN}✓ Build complete${NC}"
    printf '%b\n' ""
    printf '%b\n' "  ${BOLD}Output:${NC}"
    printf '%b\n' "    bin/DataAgent (macOS / Linux)"
    printf '%b\n' "    bin/DataAgent.exe (Windows)"
}

open_mode() {
    printf '%b\n' "${CYAN}▶ Open Built Application${NC}"
    printf '%b\n' ""

    if [ -f "bin/DataAgent" ]; then
        printf '%b\n' "${GREEN}  ✓ Found built application${NC}"
        printf '%b\n' "${BLUE}  Launching...${NC}"
        ./bin/DataAgent
    elif [ -f "bin/DataAgent.app/Contents/MacOS/DataAgent" ]; then
        printf '%b\n' "${GREEN}  ✓ Found macOS app bundle${NC}"
        printf '%b\n' "${BLUE}  Launching...${NC}"
        open "bin/DataAgent.app"
    else
        printf '%b\n' "${YELLOW}  ⚠ No built application found.${NC}"
        printf '%b\n' ""
        printf '%b\n' "  Run ${BOLD}bash scripts/start.sh build${NC} first."
        exit 1
    fi
}

print_usage() {
    printf '%b\n' "Usage: bash scripts/start.sh [dev|build|open]"
    printf '%b\n' ""
    printf '%b\n' "Commands:"
    printf '%b\n' "  dev    Launch in development mode with hot reload (default)"
    printf '%b\n' "  build  Build a standalone desktop executable"
    printf '%b\n' "  open   Open the previously built application"
    printf '%b\n' ""
    printf '%b\n' "Examples:"
    printf '%b\n' "  bash scripts/start.sh              # Start dev mode"
    printf '%b\n' "  bash scripts/start.sh dev          # Start dev mode"
    printf '%b\n' "  bash scripts/start.sh build        # Build executable"
    printf '%b\n' "  bash scripts/start.sh open         # Run built app"
    printf '%b\n' ""
    printf '%b\n' "Requirements:"
    printf '%b\n' "  • Go 1.26+"
    printf '%b\n' "  • Node.js 16+"
    printf '%b\n' "  • Wails3 CLI (optional, for native window)"
    printf '%b\n' ""
}

# Main
print_header

MODE="${1:-dev}"

case "$MODE" in
    dev|start)
        dev_mode
        ;;
    build)
        build_mode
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
