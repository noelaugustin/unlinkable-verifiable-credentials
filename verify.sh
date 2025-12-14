#!/bin/bash

# Verification script for Unlinkable Verifiable Credentials
# This script verifies that the implementation is working correctly

set -e

echo "🔍 Unlinkable Verifiable Credentials - Verification"
echo "=================================================="
echo ""

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Track failures
FAILURES=0

# Test function
run_test() {
    local name=$1
    shift
    echo -n "Testing $name... "
    if "$@" > /dev/null 2>&1; then
        echo -e "${GREEN}✓${NC}"
    else
        echo -e "${RED}✗${NC}"
        FAILURES=$((FAILURES + 1))
    fi
}

echo "1️⃣  Checking Go installation..."
if ! command -v go &> /dev/null; then
    echo -e "${RED}✗ Go is not installed${NC}"
    exit 1
fi
GO_VERSION=$(go version | awk '{print $3}')
echo -e "${GREEN}✓ Go installed: $GO_VERSION${NC}"
echo ""

echo "2️⃣  Building packages..."
if go build ./pkg/... 2>&1; then
    echo -e "${GREEN}✓ All packages build successfully${NC}"
else
    echo -e "${RED}✗ Build failed${NC}"
    exit 1
fi
echo ""

echo "3️⃣  Running tests..."
if go test ./pkg/... 2>&1 | grep -q "FAIL"; then
    echo -e "${RED}✗ Some tests failed${NC}"
    FAILURES=$((FAILURES + 1))
else
    echo -e "${GREEN}✓ All tests pass${NC}"
fi
echo ""

echo "4️⃣  Building binaries..."
if make build > /dev/null 2>&1; then
    echo -e "${GREEN}✓ Binaries built successfully${NC}"
    echo "   - bin/issuer"
    echo "   - bin/verifier"
    echo "   - bin/wallet"
else
    echo -e "${RED}✗ Binary build failed${NC}"
    FAILURES=$((FAILURES + 1))
fi
echo ""

echo "5️⃣  Running example..."
if go run examples/basic/main.go > /dev/null 2>&1; then
    echo -e "${GREEN}✓ Example runs successfully${NC}"
else
    echo -e "${RED}✗ Example failed${NC}"
    FAILURES=$((FAILURES + 1))
fi
echo ""

echo "6️⃣  Checking file structure..."
run_test "credential.go exists" test -f pkg/credential/credential.go
run_test "bbsplus.go exists" test -f pkg/crypto/bbsplus/bbsplus.go
run_test "prf/pseudonym.go exists" test -f pkg/crypto/prf/pseudonym.go
run_test "policy.go exists" test -f pkg/policy/policy.go
run_test "presentation.go exists" test -f pkg/protocol/presentation/presentation.go
echo ""

echo "7️⃣  Checking documentation..."
run_test "README.md exists" test -f README.md
run_test "HANDOVER.md exists" test -f HANDOVER.md
run_test "STATUS.md exists" test -f STATUS.md
run_test "specs.md exists" test -f specs.md
run_test "TODO.md exists" test -f TODO.md
run_test "FEASIBILITY_REPORT.md exists" test -f FEASIBILITY_REPORT.md
run_test "IMPLEMENTATION_PLAN.md exists" test -f IMPLEMENTATION_PLAN.md
run_test "docs/architecture.md exists" test -f docs/architecture.md
run_test "docs/security.md exists" test -f docs/security.md
echo ""

echo "=================================================="
if [ $FAILURES -eq 0 ]; then
    echo -e "${GREEN}✅ All verification checks passed!${NC}"
    echo ""
    echo "Your implementation is ready to use:"
    echo "  • All packages build correctly"
    echo "  • All tests pass"
    echo "  • Example demonstrates working system"
    echo "  • Documentation is complete"
    echo ""
    echo "Next steps:"
    echo "  1. Read HANDOVER.md for complete status"
    echo "  2. Run 'go run examples/basic/main.go' to see demo"
    echo "  3. Check TODO.md for remaining work"
    exit 0
else
    echo -e "${RED}❌ $FAILURES verification check(s) failed${NC}"
    echo ""
    echo "Please review the errors above."
    exit 1
fi
