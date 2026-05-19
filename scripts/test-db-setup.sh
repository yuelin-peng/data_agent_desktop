#!/bin/bash
# Test Database Setup Script (Idempotent)
# Starts ephemeral database containers for integration testing
# Automatically resolves port conflicts and reuses existing containers

set -euo pipefail

# Configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
ENV_FILE="${PROJECT_ROOT}/.env.test"

# Default ports
MYSQL_PORT=3306
POSTGRES_PORT=5432
SQLSERVER_PORT=1433

# Container names
MYSQL_CONTAINER="test-mysql"
POSTGRES_CONTAINER="test-postgres"
SQLSERVER_CONTAINER="test-sqlserver"

echo "🔧 Test Database Setup (Idempotent Mode)"
echo "========================================="
echo ""

# Function: Check if a port is available (more reliable cross-platform check)
check_port() {
    local port=$1
    # Try to connect to the port without sending data
    # If it succeeds, the port is in use
    if (true >/dev/tcp/localhost/${port}) 2>/dev/null; then
        return 1  # Port is in use (connection succeeded)
    fi
    
    # Fallback: check with lsof (macOS/Linux)
    if command -v lsof >/dev/null 2>&1; then
        if lsof -Pi ":${port}" -sTCP:LISTEN -t >/dev/null 2>&1; then
            return 1  # Port is in use
        fi
    fi
    
    # Fallback: check with netstat
    if command -v netstat >/dev/null 2>&1; then
        if netstat -an 2>/dev/null | grep -E "[:\.]${port}[[:space:]]" | grep -q "LISTEN"; then
            return 1  # Port is in use
        fi
    fi
    
    # Fallback: check with ss (Linux)
    if command -v ss >/dev/null 2>&1; then
        if ss -tln 2>/dev/null | grep -q ":${port}[[:space:]]"; then
            return 1  # Port is in use
        fi
    fi
    
    return 0  # Port appears to be available
}

# Function: Find next available port starting from a base port
find_available_port() {
    local base_port=$1
    local port=$base_port
    local max_attempts=20
    local attempts=0

    while [ $attempts -lt $max_attempts ]; do
        if check_port "$port"; then
            echo "$port"
            return 0
        fi
        port=$((port + 1))
        attempts=$((attempts + 1))
    done

    echo "ERROR: Could not find available port starting from ${base_port}" >&2
    return 1
}

# Function: Stop and remove a container if it exists (handles both running and stopped)
remove_container() {
    local container_name=$1
    if docker ps -a --format '{{.Names}}' | grep -q "^${container_name}$"; then
        echo "  🔄 Removing existing container '${container_name}'..."
        docker stop "${container_name}" >/dev/null 2>&1 || true
        docker rm "${container_name}" >/dev/null 2>&1 || true
    fi
}

# Function: Wait for a container to be healthy
wait_for_health() {
    local container_name=$1
    local port=$2
    local max_attempts=30
    local attempts=0

    echo "  ⏳ Waiting for ${container_name} to be ready on port ${port}..."

    while [ $attempts -lt $max_attempts ]; do
        if docker inspect --format='{{.State.Status}}' "${container_name}" 2>/dev/null | grep -q "running"; then
            # Try to connect to the port
            if nc -z localhost "${port}" 2>/dev/null; then
                echo "  ✅ ${container_name} is ready!"
                return 0
            fi
        fi
        sleep 1
        attempts=$((attempts + 1))
        echo -n "."
    done

    echo ""
    echo "  ❌ ERROR: ${container_name} failed to start within ${max_attempts} seconds" >&2
    docker logs "${container_name}" --tail 20 >&2 || true
    return 1
}

# Function: Start MySQL container
start_mysql() {
    echo "📦 Setting up MySQL..."

    # Check if running container already exists with our name
    if docker ps --format '{{.Names}}' | grep -q "^${MYSQL_CONTAINER}$"; then
        echo "  ✓ MySQL container already running"
        # Get the actual port it's using (take first line only, handle IPv4/IPv6)
        local mapped_port=$(docker port "${MYSQL_CONTAINER}" 3306/tcp | head -1 | sed 's/.*://')
        MYSQL_PORT=${mapped_port:-$MYSQL_PORT}
        echo "  📍 Using port: ${MYSQL_PORT}"
        return 0
    fi

    # Remove existing stopped container if present
    remove_container "${MYSQL_CONTAINER}"

    # Find available port
    local port
    port=$(find_available_port "$MYSQL_PORT")
    MYSQL_PORT=$port

    echo "  🚀 Starting MySQL on port ${MYSQL_PORT}..."
    docker run -d \
        --name "${MYSQL_CONTAINER}" \
        -e MYSQL_ROOT_PASSWORD=password \
        -e MYSQL_DATABASE=test \
        -p "${MYSQL_PORT}:3306" \
        --health-cmd="mysqladmin ping -h localhost -u root -ppassword" \
        --health-interval=2s \
        --health-timeout=5s \
        --health-retries=10 \
        mysql:8.0 \
        --default-authentication-plugin=mysql_native_password \
        >/dev/null

    wait_for_health "${MYSQL_CONTAINER}" "${MYSQL_PORT}"
}

# Function: Start PostgreSQL container
start_postgres() {
    echo "📦 Setting up PostgreSQL..."

    if docker ps --format '{{.Names}}' | grep -q "^${POSTGRES_CONTAINER}$"; then
        echo "  ✓ PostgreSQL container already running"
        local mapped_port=$(docker port "${POSTGRES_CONTAINER}" 5432/tcp | head -1 | sed 's/.*://')
        POSTGRES_PORT=${mapped_port:-$POSTGRES_PORT}
        echo "  📍 Using port: ${POSTGRES_PORT}"
        return 0
    fi

    remove_container "${POSTGRES_CONTAINER}"

    local port
    port=$(find_available_port "$POSTGRES_PORT")
    POSTGRES_PORT=$port

    echo "  🚀 Starting PostgreSQL on port ${POSTGRES_PORT}..."
    docker run -d \
        --name "${POSTGRES_CONTAINER}" \
        -e POSTGRES_PASSWORD=password \
        -e POSTGRES_DB=test \
        -p "${POSTGRES_PORT}:5432" \
        --health-cmd="pg_isready -U postgres" \
        --health-interval=2s \
        --health-timeout=5s \
        --health-retries=10 \
        postgres:16 \
        >/dev/null

    wait_for_health "${POSTGRES_CONTAINER}" "${POSTGRES_PORT}"
}

# Function: Start SQL Server container
start_sqlserver() {
    echo "📦 Setting up SQL Server..."

    if docker ps --format '{{.Names}}' | grep -q "^${SQLSERVER_CONTAINER}$"; then
        echo "  ✓ SQL Server container already running"
        local mapped_port=$(docker port "${SQLSERVER_CONTAINER}" 1433/tcp | head -1 | sed 's/.*://')
        SQLSERVER_PORT=${mapped_port:-$SQLSERVER_PORT}
        echo "  📍 Using port: ${SQLSERVER_PORT}"
        return 0
    fi

    remove_container "${SQLSERVER_CONTAINER}"

    local port
    port=$(find_available_port "$SQLSERVER_PORT")
    SQLSERVER_PORT=$port

    echo "  🚀 Starting SQL Server on port ${SQLSERVER_PORT}..."
    docker run -d \
        --name "${SQLSERVER_CONTAINER}" \
        -e "ACCEPT_EULA=Y" \
        -e "SA_PASSWORD=YourStrong@Passw0rd" \
        -e "MSSQL_PID=Developer" \
        -p "${SQLSERVER_PORT}:1433" \
        --health-cmd="/opt/mssql-tools/bin/sqlcmd -S localhost -U sa -P 'YourStrong@Passw0rd' -Q 'SELECT 1'" \
        --health-interval=2s \
        --health-timeout=5s \
        --health-retries=15 \
        mcr.microsoft.com/mssql/server:2022-latest \
        >/dev/null

    wait_for_health "${SQLSERVER_CONTAINER}" "${SQLSERVER_PORT}"
}

# Function: Save environment configuration
save_env_config() {
    echo ""
    echo "💾 Saving test configuration to ${ENV_FILE}..."

    cat > "${ENV_FILE}" <<EOF
# Auto-generated test database configuration
# Generated: $(date -u +"%Y-%m-%dT%H:%M:%SZ")
# This file is gitignored - do not commit

TEST_MYSQL_HOST=localhost
TEST_MYSQL_PORT=$(echo ${MYSQL_PORT} | tr -d '[:space:]')
TEST_MYSQL_USER=root
TEST_MYSQL_PASSWORD=password
TEST_MYSQL_DATABASE=test

TEST_POSTGRES_HOST=localhost
TEST_POSTGRES_PORT=$(echo ${POSTGRES_PORT} | tr -d '[:space:]')
TEST_POSTGRES_USER=postgres
TEST_POSTGRES_PASSWORD=password
TEST_POSTGRES_DATABASE=test

TEST_SQLSERVER_HOST=localhost
TEST_SQLSERVER_PORT=$(echo ${SQLSERVER_PORT} | tr -d '[:space:]')
TEST_SQLSERVER_USER=sa
TEST_SQLSERVER_PASSWORD=YourStrong@Passw0rd
TEST_SQLSERVER_DATABASE=master

# SQLite uses temporary files - no container needed
EOF

    echo "  ✅ Configuration saved"
}

# Function: Print connection info
print_connection_info() {
    echo ""
    echo "🎉 Test databases ready!"
    echo "========================"
    echo ""
    echo "  MySQL:      localhost:$(echo ${MYSQL_PORT} | tr -d '[:space:]')  (root/password)     [Container: ${MYSQL_CONTAINER}]"
    echo "  PostgreSQL: localhost:$(echo ${POSTGRES_PORT} | tr -d '[:space:]')  (postgres/password) [Container: ${POSTGRES_CONTAINER}]"
    echo "  SQL Server: localhost:$(echo ${SQLSERVER_PORT} | tr -d '[:space:]')  (sa/YourStrong@Passw0rd) [Container: ${SQLSERVER_CONTAINER}]"
    echo "  SQLite:     Temporary files (no container needed)"
    echo ""
    echo "📄 Connection details saved to: ${ENV_FILE}"
    echo ""
    echo "💡 Usage in tests:"
    echo "   import _ \"${ENV_FILE}\""
    echo "   // Or read env vars: TEST_MYSQL_PORT, TEST_POSTGRES_PORT, etc."
    echo ""
    echo "🧹 To stop all test containers:"
    echo "   ./scripts/test-db-teardown.sh"
}

# Main execution
main() {
    # Check if Docker is running
    if ! docker info >/dev/null 2>&1; then
        echo "❌ Error: Docker is not running or not accessible" >&2
        exit 1
    fi

    # Check if nc is available for health checks
    if ! command -v nc >/dev/null 2>&1; then
        echo "⚠️  Warning: 'nc' (netcat) not found. Health checks may be less reliable." >&2
        echo "   Install netcat for more robust container readiness detection." >&2
        echo ""
    fi

    # Start all databases
    start_mysql
    start_postgres
    start_sqlserver

    # Save configuration
    save_env_config

    # Print summary
    print_connection_info
}

# Run main function
main "$@"
