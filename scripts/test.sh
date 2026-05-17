#!/bin/bash

# DataAgent Desktop — Test Script
# Usage: ./scripts/test.sh [all|unit|integration|security|contract|e2e|ui]

set -e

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
    if [ $FAIL_COUNT -gt 0 ]; then
        echo -e "${RED}  Failed: $FAIL_COUNT${NC}"
    else
        echo -e "${YELLOW}  Failed: $FAIL_COUNT${NC}"
    fi
    echo ""
    
    if [ $FAIL_COUNT -gt 0 ]; then
        echo -e "${RED}✗ Some tests failed${NC}"
        exit 1
    else
        echo -e "${GREEN}✓ All tests passed!${NC}"
    fi
}

run_go_tests() {
    local pattern="$1"
    local name="$2"
    
    echo -e "${CYAN}▶ Running $name...${NC}"
    
    if go test $pattern -v 2>&1; then
        echo -e "${GREEN}  ✓ $name passed${NC}"
        ((PASS_COUNT++))
    else
        echo -e "${RED}  ✗ $name failed${NC}"
        ((FAIL_COUNT++))
    fi
    echo ""
}

run_ui_tests() {
    echo -e "${CYAN}▶ Running UI tests...${NC}"

    if [ ! -d "frontend" ]; then
        echo -e "${YELLOW}  ⚠ frontend directory not found. Skipping UI tests.${NC}"
        return
    fi

    if [ ! -d "frontend/node_modules" ]; then
        echo -e "${YELLOW}  ⚠ node_modules not found. Installing dependencies...${NC}"
        cd frontend
        if ! npm install 2>&1; then
            echo -e "${RED}  ✗ npm install failed${NC}"
            cd ..
            ((FAIL_COUNT++))
            return
        fi
        cd ..
        echo -e "${GREEN}  ✓ Dependencies installed${NC}"
    fi

    cd frontend
    if npm test 2>&1; then
        echo -e "${GREEN}  ✓ UI tests passed${NC}"
        ((PASS_COUNT++))
    else
        echo -e "${RED}  ✗ UI tests failed${NC}"
        ((FAIL_COUNT++))
    fi
    cd ..
    echo ""
}

run_unit_tests() {
    run_go_tests "./internal/..." "Unit Tests (internal packages)"
}

run_coverage() {
    echo -e "${CYAN}▶ Running coverage analysis...${NC}"

    if go test -coverprofile=/tmp/coverage.out ./internal/... 2>&1; then
        echo -e "${GREEN}  ✓ Coverage report generated${NC}"
        COVERAGE=$(go tool cover -func=/tmp/coverage.out | grep "total:" | awk '{print $3}')
        echo -e "${GREEN}  ✓ Overall coverage: ${COVERAGE}${NC}"
        ((PASS_COUNT++))
    else
        echo -e "${RED}  ✗ Coverage analysis failed${NC}"
        ((FAIL_COUNT++))
    fi
    echo ""
}

run_integration_tests() {
    run_go_tests "./tests/integration/..." "Integration Tests"
}

run_security_tests() {
    run_go_tests "./tests/security/..." "Security Tests"
}

run_contract_tests() {
    run_go_tests "./tests/contract/..." "Contract Tests"
}

run_e2e_tests() {
    run_go_tests "./tests/e2e/..." "E2E Tests"
}

run_all_tests() {
    echo -e "${BLUE}Running full test suite...${NC}"
    echo ""
    
    run_unit_tests
    run_integration_tests
    run_security_tests
    run_contract_tests
    run_e2e_tests
    run_ui_tests

    print_summary
}

print_usage() {
    echo "Usage: ./scripts/test.sh [all|unit|integration|security|contract|e2e|ui]"
    echo ""
    echo "Options:"
    echo "  all         Run all tests (default)"
    echo "  unit        Run Go unit tests for internal packages"
    echo "  integration Run integration tests"
    echo "  security    Run security injection tests"
    echo "  contract    Run Wails binding contract tests"
    echo "  e2e         Run end-to-end lifecycle tests"
    echo "  ui          Run desktop UI component tests"
    echo "  coverage    Generate Go code coverage report"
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
        run_e2e_tests
        print_summary
        ;;
    ui|frontend)
        run_ui_tests
        print_summary
        ;;
    coverage)
        run_coverage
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
