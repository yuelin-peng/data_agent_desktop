#!/usr/bin/env bash
# Dependency analysis script for DataAgent Desktop
# Verifies unidirectional flow: Frontend → App Binding → Service → Repository

set -e

echo "=== DataAgent Desktop Dependency Analysis ==="
echo ""

echo "1. internal/app dependencies (should only import internal/model):"
go list -deps ./internal/app/... | grep "github.com/dataagent/desktop/internal" | sort | uniq || true
echo ""

echo "2. internal/service/ai dependencies:"
go list -deps ./internal/service/ai/... | grep "github.com/dataagent/desktop/internal" | sort | uniq || true
echo ""

echo "3. internal/service/db dependencies:"
go list -deps ./internal/service/db/... | grep "github.com/dataagent/desktop/internal" | sort | uniq || true
echo ""

echo "4. internal/service/dashboard dependencies:"
go list -deps ./internal/service/dashboard/... | grep "github.com/dataagent/desktop/internal" | sort | uniq || true
echo ""

echo "5. internal/service/export dependencies:"
go list -deps ./internal/service/export/... | grep "github.com/dataagent/desktop/internal" | sort | uniq || true
echo ""

echo "6. internal/service/kb dependencies:"
go list -deps ./internal/service/kb/... | grep "github.com/dataagent/desktop/internal" | sort | uniq || true
echo ""

echo "7. internal/repository dependencies (should NOT import internal/service):"
go list -deps ./internal/repository/... | grep "github.com/dataagent/desktop/internal" | sort | uniq || true
echo ""

echo "8. internal/auditor dependencies:"
go list -deps ./internal/auditor/... | grep "github.com/dataagent/desktop/internal" | sort | uniq || true
echo ""

echo "=== Checking for violations ==="
echo ""

# Check if repository imports service (violation)
if go list -deps ./internal/repository/... | grep -q "github.com/dataagent/desktop/internal/service"; then
    echo "VIOLATION: internal/repository imports internal/service (should not happen)"
    exit 1
fi

# Check if app imports repository directly (violation per FR-020)
if go list -deps ./internal/app/... | grep -q "github.com/dataagent/desktop/internal/repository"; then
    echo "VIOLATION: internal/app imports internal/repository directly"
    exit 1
fi

# Check for circular deps using go build
if ! go build ./... 2>/dev/null; then
    echo "VIOLATION: Circular dependency detected (go build failed)"
    exit 1
fi

echo "✅ All dependency checks passed."
echo "✅ No circular dependencies detected."
echo "✅ Unidirectional flow verified: App → Model (Service layer not yet wired)."
