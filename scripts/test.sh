#!/bin/bash

# DataAgent Desktop — Test Script
# Usage: ./scripts/test.sh [all|unit|integration|security|contract|e2e|frontend|ts]

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

cd "$PROJECT_ROOT"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

PASS_COUNT=0
FAIL_COUNT=0

print_header() {
    echo -e "${BLUE}================================${NC}"
    echo -e "${BLUE}  DataAgent-Desktop Test Suite${NC}"
    echo -e "${BLUE}================================${NC}"
    echo ""
}

print_summary() {
    echo ""
    echo -e "${BLUE}================================${NC}"
    echo -e "${BLUE}  Test Summary${NC}"
    echo -e "${BLUE}================================${NC}"
    echo -e "${GREEN}  Passed: $PASS_COUNT${NC}"
    if [ "$FAIL_COUNT" -gt 0 ]; then
        echo -e "${RED}  Failed: $FAIL_COUNT${NC}"
    else
        echo -e "${YELLOW}  Failed: $FAIL_COUNT${NC}"
    fi
    echo ""
    
    if [ "$FAIL_COUNT" -gt 0 ]; then
        echo -e "${RED}✗ Some tests failed${NC}"
        exit 1
    else
        echo -e "${GREEN}✓ All tests passed!${NC}"
    fi
}

increment_pass() {
    PASS_COUNT=$((PASS_COUNT + 1))
}

increment_fail() {
    FAIL_COUNT=$((FAIL_COUNT + 1))
}

run_go_tests() {
    local pattern="$1"
    local name="$2"
    
    echo -e "${CYAN}▶ Running $name...${NC}"
    
    if go test "$pattern" -v 2>&1; then
        echo -e "${GREEN}  ✓ $name passed${NC}"
        increment_pass
    else
        echo -e "${RED}  ✗ $name failed${NC}"
        increment_fail
    fi
    echo ""
}

run_frontend_tests() {
    echo -e "${CYAN}▶ Running frontend tests...${NC}"

    if [ ! -d "frontend" ]; then
        echo -e "${YELLOW}  ⚠ frontend directory not found. Skipping frontend tests.${NC}"
        return
    fi

    cd frontend

    if [ ! -d "node_modules" ]; then
        echo -e "${YELLOW}  ⚠ node_modules not found. Installing dependencies...${NC}"
        if ! npm install 2>&1; then
            echo -e "${RED}  ✗ npm install failed${NC}"
            cd ..
            increment_fail
            return
        fi
        echo -e "${GREEN}  ✓ Dependencies installed${NC}"
    fi

    # Use vitest run to avoid watch mode hanging
    if npx vitest run 2>&1; then
        echo -e "${GREEN}  ✓ Frontend tests passed${NC}"
        increment_pass
    else
        echo -e "${RED}  ✗ Frontend tests failed${NC}"
        increment_fail
    fi
    cd ..
    echo ""
}

run_typescript_tests() {
    echo -e "${CYAN}▶ Running TypeScript contract/integration tests...${NC}"

    if [ ! -f "vitest.config.ts" ] && [ ! -f "vitest.config.js" ]; then
        echo -e "${YELLOW}  ⚠ No vitest config found. Skipping TypeScript tests.${NC}"
        return
    fi

    if [ ! -d "node_modules" ]; then
        echo -e "${YELLOW}  ⚠ Root node_modules not found. Installing dependencies...${NC}"
        if ! npm install 2>&1; then
            echo -e "${RED}  ✗ npm install failed${NC}"
            increment_fail
            return
        fi
        echo -e "${GREEN}  ✓ Dependencies installed${NC}"
    fi

    # Run root-level vitest tests (contract, integration TS tests)
    if npx vitest run --config vitest.config.ts 2>&1; then
        echo -e "${GREEN}  ✓ TypeScript tests passed${NC}"
        increment_pass
    else
        echo -e "${RED}  ✗ TypeScript tests failed${NC}"
        increment_fail
    fi
    echo ""
}

run_playwright_tests() {
    echo -e "${CYAN}▶ Running Playwright E2E tests...${NC}"

    if [ ! -f "playwright.config.ts" ] && [ ! -f "playwright.config.js" ]; then
        echo -e "${YELLOW}  ⚠ No Playwright config found. Skipping E2E tests.${NC}"
        return
    fi

    if [ ! -d "node_modules" ]; then
        echo -e "${YELLOW}  ⚠ Root node_modules not found. Installing dependencies...${NC}"
        if ! npm install 2>&1; then
            echo -e "${RED}  ✗ npm install failed${NC}"
            increment_fail
            return
        fi
        echo -e "${GREEN}  ✓ Dependencies installed${NC}"
    fi

    if npx playwright test 2>&1; then
        echo -e "${GREEN}  ✓ Playwright E2E tests passed${NC}"
        increment_pass
    else
        echo -e "${RED}  ✗ Playwright E2E tests failed${NC}"
        increment_fail
    fi
    echo ""
}

run_unit_tests() {
    run_go_tests "./internal/..." "Unit Tests (internal packages)"
}

run_integration_tests() {
    # Optionally set up test databases first
    if [ "${SETUP_TEST_DBS:-}" = "true" ] || [ "${SETUP_TEST_DBS:-}" = "1" ]; then
        echo -e "${YELLOW}  🔄 Setting up test databases...${NC}"
        if bash scripts/test-db-setup.sh 2>&1; then
            echo -e "${GREEN}  ✓ Test databases ready${NC}"
        else
            echo -e "${RED}  ✗ Failed to set up test databases${NC}"
            increment_fail
            return
        fi
        echo ""
    fi

    run_go_tests "./tests/integration/..." "Integration Tests"

    # Tear down test databases if we set them up
    if [ "${SETUP_TEST_DBS:-}" = "true" ] || [ "${SETUP_TEST_DBS:-}" = "1" ]; then
        echo -e "${YELLOW}  🧹 Tearing down test databases...${NC}"
        bash scripts/test-db-teardown.sh >/dev/null 2>&1 || true
        echo ""
    fi
}

run_security_tests() {
    run_go_tests "./tests/security/..." "Security Tests"
}

run_contract_tests() {
    run_go_tests "./tests/contract/..." "Contract Tests"
}

run_go_e2e_tests() {
    run_go_tests "./tests/e2e/..." "Go E2E Tests"
}

run_all_tests() {
    echo -e "${BLUE}Running full test suite...${NC}"
    echo ""
    
    run_unit_tests
    run_contract_tests
    run_security_tests
    run_integration_tests
    run_go_e2e_tests
    run_frontend_tests
    run_typescript_tests
    # Playwright tests are slow; run only when explicitly requested
    # run_playwright_tests

    print_summary
}

print_usage() {
    echo "Usage: ./scripts/test.sh [all|unit|integration|security|contract|e2e|frontend|ts|playwright]"
    echo ""
    echo "Options:"
    echo "  all         Run all tests (default)"
    echo "  unit        Run Go unit tests for internal packages"
    echo "  integration Run integration tests (set SETUP_TEST_DBS=true to auto-start DBs)"
    echo "  security    Run security injection tests"
    echo "  contract    Run Go contract tests"
    echo "  e2e         Run Go end-to-end lifecycle tests"
    echo "  frontend    Run frontend UI component tests"
    echo "  ts          Run TypeScript contract/integration tests"
    echo "  playwright  Run Playwright E2E browser tests"
    echo ""
    echo "Environment Variables:"
    echo "  SETUP_TEST_DBS=true   Auto-start Docker test DBs for integration tests"
    echo ""
}

# Main
print_header

MODE="${1:-all}"

case "$MODE" in
    all)
        run_all_tests
        ;;
    unit)
        run_unit_tests
        print_summary
        ;;
    integration)
        run_integration_tests
        print_summary
        ;;
    security)
        run_security_tests
        print_summary
        ;;
    contract)
        run_contract_tests
        print_summary
        ;;
    e2e)
        run_go_e2e_tests
        print_summary
        ;;
    frontend)
        run_frontend_tests
        print_summary
        ;;
    ts|typescript)
        run_typescript_tests
        print_summary
        ;;
    playwright)
        run_playwright_tests
        print_summary
        ;;
    help|--help|-h)
        print_usage
        exit 0
        ;;
    *)
        echo -e "${RED}✗ Unknown test mode: $MODE${NC}"
        print_usage
        exit 1
        ;;
esac
