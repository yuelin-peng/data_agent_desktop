#!/bin/bash
# Test Database Teardown Script (Idempotent)
# Stops and removes ephemeral database containers

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
ENV_FILE="${PROJECT_ROOT}/.env.test"

echo "🧹 Test Database Teardown"
echo "========================"
echo ""

# Function: Stop and remove a container
remove_container() {
    local container_name=$1
    local display_name=$2

    if docker ps -a --format '{{.Names}}' | grep -q "^${container_name}$"; then
        echo "  🛑 Stopping ${display_name} container..."
        docker stop "${container_name}" >/dev/null 2>&1 || true
        echo "  🗑️  Removing ${display_name} container..."
        docker rm "${container_name}" >/dev/null 2>&1 || true
        echo "  ✅ ${display_name} removed"
    else
        echo "  ✓ ${display_name} container not found (already cleaned up)"
    fi
}

# Stop all test containers
remove_container "test-mysql" "MySQL"
remove_container "test-postgres" "PostgreSQL"
remove_container "test-sqlserver" "SQL Server"

# Remove environment file if it exists
if [ -f "${ENV_FILE}" ]; then
    echo ""
    echo "  🗑️  Removing test configuration file..."
    rm -f "${ENV_FILE}"
    echo "  ✅ Configuration file removed"
fi

echo ""
echo "🎉 All test database containers stopped and removed."

# Optional: Show remaining containers
echo ""
echo "📋 Remaining Docker containers:"
if docker ps --format '  {{.Names}} ({{.Image}})' | grep -q .; then
    docker ps --format '  {{.Names}} ({{.Image}})'
else
    echo "  (none)"
fi
