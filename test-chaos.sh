#!/bin/bash

# Simple test script for chaos engineering tool
# This automates the testing process described in the README

BASE_URL="http://localhost:8080"
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${YELLOW}Chaos Engineering Tool - Test Script${NC}\n"

# Function to check if server is running
check_server() {
    if ! curl -s "$BASE_URL/chaos/status" > /dev/null 2>&1; then
        echo -e "${RED}[ERROR] Server is not running at $BASE_URL${NC}"
        echo "Please start the server first: go run main.go"
        exit 1
    fi
}

# Test 1: Check status
test_status() {
    echo -e "${YELLOW}[Test 1] Checking chaos status...${NC}"
    curl -s "$BASE_URL/chaos/status" | jq .
    echo ""
}

# Test 2: Test normal endpoint without chaos
test_normal() {
    echo -e "${YELLOW}[Test 2] Testing /hello without chaos...${NC}"
    for i in {1..3}; do
        echo -n "Request $i: "
        time curl -s "$BASE_URL/hello?name=Test" | jq -r .message
    done
    echo ""
}

# Test 3: Enable chaos
test_enable() {
    echo -e "${YELLOW}[Test 3] Enabling chaos injection...${NC}"
    curl -s -X POST "$BASE_URL/chaos/enable" | jq .
    echo ""
}

# Test 4: Configure chaos
test_config() {
    echo -e "${YELLOW}[Test 4] Configuring chaos (latency: 200-800ms, error rate: 30%)...${NC}"
    curl -s -X POST "$BASE_URL/chaos/config" \
        -H "Content-Type: application/json" \
        -d '{"latency_min_ms": 200, "latency_max_ms": 800, "error_rate": 0.3}' | jq .
    echo ""
}

# Test 5: Test with chaos active
test_with_chaos() {
    echo -e "${YELLOW}[Test 5] Testing /hello with chaos active (10 requests)...${NC}"
    echo "Watch for delays and occasional 500 errors:"
    echo ""
    
    success=0
    failures=0
    
    for i in {1..10}; do
        echo -n "Request $i: "
        response=$(curl -s -w "\n%{http_code}" "$BASE_URL/hello?name=Chaos" 2>&1)
        http_code=$(echo "$response" | tail -n 1)
        
        if [ "$http_code" = "200" ]; then
            echo -e "${GREEN}[OK] Success${NC} (HTTP $http_code)"
            ((success++))
        else
            echo -e "${RED}[FAIL] Failed${NC} (HTTP $http_code)"
            ((failures++))
        fi
        sleep 0.2
    done
    
    echo ""
    echo -e "Results: ${GREEN}$success successful${NC}, ${RED}$failures failed${NC}"
    echo ""
}

# Test 6: Disable chaos
test_disable() {
    echo -e "${YELLOW}[Test 6] Disabling chaos injection...${NC}"
    curl -s -X POST "$BASE_URL/chaos/disable" | jq .
    echo ""
}

# Test 7: Verify chaos is disabled
test_verify_disabled() {
    echo -e "${YELLOW}[Test 7] Verifying chaos is disabled (5 quick requests)...${NC}"
    for i in {1..5}; do
        echo -n "Request $i: "
        curl -s "$BASE_URL/hello?name=Normal" | jq -r .message
    done
    echo ""
}

# Main execution
main() {
    check_server
    
    if command -v jq &> /dev/null; then
        test_status
        test_normal
        test_enable
        test_config
        test_with_chaos
        test_disable
        test_verify_disabled
        
        echo -e "${GREEN}All tests completed!${NC}"
        echo ""
        echo "Tips:"
        echo "  - Adjust chaos config with: curl -X POST $BASE_URL/chaos/config -d '{...}'"
        echo "  - Check status anytime with: curl $BASE_URL/chaos/status"
        echo "  - Enable/disable chaos with: curl -X POST $BASE_URL/chaos/enable|disable"
    else
        echo -e "${RED}[ERROR] 'jq' is not installed. Please install it for better JSON output.${NC}"
        echo "On macOS: brew install jq"
        echo "On Linux: apt-get install jq or yum install jq"
    fi
}

main
