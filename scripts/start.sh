#!/usr/bin/env bash

# DataAgent Desktop — Wails v3 Application Launcher
# Usage: bash scripts/start.sh [dev|build|test|run]
#
# This is a Wails v3 desktop application with a Go backend
# and a React/Vite frontend. The frontend is embedded into
# the Go binary at build time.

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
    printf '%b\n' "${BOLD}${BLUE}║${NC}  ${BOLD}DataAgent Desktop${NC} — Wails v3 Application        ${BLUE}║${NC}"
    printf '%b\n' "${BOLD}${BLUE}║${NC}  Natural Language Database Query Tool               ${BLUE}║${NC}"
    printf '%b\n' "${BOLD}${BLUE}╚══════════════════════════════════════════════════════╝${NC}"
    printf '%b\n' ""
    printf '%b\n' "  ${CYAN}Go backend + React frontend (embedded)${NC}"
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

validate_env() {
    local missing=()

    if ! check_go; then
        missing+=("Go")
    else
        GO_VERSION=$(go version | awk '{print $3}')
        printf '%b\n' "${GREEN}  ✓ ${GO_VERSION} found${NC}"
    fi

    if ! check_node; then
        missing+=("Node.js")
    else
        NODE_VERSION=$(node --version)
        printf '%b\n' "${GREEN}  ✓ Node.js ${NODE_VERSION} found${NC}"
    fi

    if ! check_npm; then
        missing+=("npm")
    else
        printf '%b\n' "${GREEN}  ✓ npm found${NC}"
    fi

    if [ ${#missing[@]} -gt 0 ]; then
        printf '%b\n' ""
        printf '%b\n' "${RED}✗ Missing required tools:${NC}"
        for tool in "${missing[@]}"; do
            printf '%b\n' "  • ${tool}"
        done
        printf '%b\n' ""
        printf '%b\n' "  Install Go from https://go.dev/dl/"
        printf '%b\n' "  Install Node.js from https://nodejs.org/"
        exit 1
    fi
}

build_frontend() {
    printf '%b\n' "${CYAN}▶ Building frontend...${NC}"

    if [ ! -d "frontend" ]; then
        printf '%b\n' "${RED}✗ frontend directory not found.${NC}"
        exit 1
    fi

    cd frontend

    if [ ! -d "node_modules" ]; then
        printf '%b\n' "${YELLOW}  ⚠ Frontend dependencies missing. Installing...${NC}"
        npm install
        printf '%b\n' "${GREEN}  ✓ Frontend dependencies installed${NC}"
    fi

    npm run build
    cd ..

    if [ ! -d "frontend/dist" ]; then
        printf '%b\n' "${RED}✗ Frontend build failed: frontend/dist not found.${NC}"
        exit 1
    fi

    printf '%b\n' "${GREEN}  ✓ Frontend built${NC}"
    printf '%b\n' ""
}

dev_mode() {
    printf '%b\n' "${CYAN}▶ Development Mode${NC}"
    printf '%b\n' ""

    build_frontend

    # Prefer wails dev if available (provides hot reload)
    if check_cmd wails; then
        printf '%b\n' "${BLUE}  Launching with wails dev...${NC}"
        printf '%b\n' ""
        wails dev
    else
        printf '%b\n' "${YELLOW}  ⚠ wails CLI not found. Using go run . (no hot reload)${NC}"
        printf '%b\n' "${BLUE}  Launching application...${NC}"
        printf '%b\n' ""
        go run .
    fi
}

build_mode() {
    printf '%b\n' "${CYAN}▶ Build Mode${NC}"
    printf '%b\n' ""

    build_frontend

    printf '%b\n' "${BLUE}  Building Go binary...${NC}"
    printf '%b\n' ""

    mkdir -p build/bin

    if check_cmd wails; then
        wails build
    else
        go build -o build/bin/DataAgent-Desktop .
    fi

    printf '%b\n' ""
    printf '%b\n' "${GREEN}✓ Build complete${NC}"
    printf '%b\n' ""
    printf '%b\n' "  ${BOLD}Output:${NC}"
    printf '%b\n' "    build/bin/       (application binary)"
    printf '%b\n' "    frontend/dist/   (embedded frontend assets)"
}

test_mode() {
    printf '%b\n' "${CYAN}▶ Test Mode${NC}"
    printf '%b\n' ""

    if [ -x "scripts/test.sh" ]; then
        scripts/test.sh all
    else
        printf '%b\n' "${RED}✗ scripts/test.sh not found or not executable.${NC}"
        exit 1
    fi
}

run_mode() {
    printf '%b\n' "${CYAN}▶ Run Built Application${NC}"
    printf '%b\n' ""

    if [ ! -d "frontend/dist" ]; then
        printf '%b\n' "${YELLOW}  ⚠ No frontend build found. Building first...${NC}"
        printf '%b\n' ""
        build_frontend
    fi

    printf '%b\n' "${BLUE}  Launching application...${NC}"
    printf '%b\n' ""
    go run .
}

print_usage() {
    printf '%b\n' "Usage: bash scripts/start.sh [dev|build|test|run]"
    printf '%b\n' ""
    printf '%b\n' "Commands:"
    printf '%b\n' "  dev    Build frontend and run in development mode (default)"
    printf '%b\n' "  build  Build frontend and compile production binary"
    printf '%b\n' "  test   Run the full test suite"
    printf '%b\n' "  run    Run the application (builds frontend if needed)"
    printf '%b\n' ""
    printf '%b\n' "Examples:"
    printf '%b\n' "  bash scripts/start.sh           # Start dev mode"
    printf '%b\n' "  bash scripts/start.sh dev       # Start dev mode"
    printf '%b\n' "  bash scripts/start.sh build     # Build production binary"
    printf '%b\n' "  bash scripts/start.sh test      # Run all tests"
    printf '%b\n' "  bash scripts/start.sh run       # Run the application"
    printf '%b\n' ""
    printf '%b\n' "Requirements:"
    printf '%b\n' "  • Go 1.26+"
    printf '%b\n' "  • Node.js 18+"
    printf '%b\n' "  • npm"
    printf '%b\n' ""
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
    run|open)
        run_mode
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
