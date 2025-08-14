#!/bin/bash

# APISIX Configuration Apply Script
# This script applies the OIDC configuration to APISIX

# Configuration
APISIX_ADMIN_URL="${APISIX_ADMIN_URL:-http://localhost:9091}"
API_KEY="${APISIX_API_KEY:-edd1c9f034335f136f87ad84b625c8f1}"
CONFIG_FILE="${1:-apisix-oidc-config.json}"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${YELLOW}Applying APISIX OIDC Configuration...${NC}"
echo "Admin URL: $APISIX_ADMIN_URL"
echo "Config File: $CONFIG_FILE"
echo ""

# Check if config file exists
if [ ! -f "$CONFIG_FILE" ]; then
    echo -e "${RED}Error: Configuration file '$CONFIG_FILE' not found!${NC}"
    exit 1
fi

# Function to apply route configuration
apply_route() {
    local route_id=$1
    local route_config=$2
    
    echo -e "${YELLOW}Applying route: $route_id${NC}"
    
    response=$(curl -s -o /dev/null -w "%{http_code}" -X PUT \
        "$APISIX_ADMIN_URL/apisix/admin/routes/$route_id" \
        -H "X-API-KEY: $API_KEY" \
        -H "Content-Type: application/json" \
        -d "$route_config")
    
    if [ "$response" -eq 200 ] || [ "$response" -eq 201 ]; then
        echo -e "${GREEN}✓ Route $route_id applied successfully${NC}"
        return 0
    else
        echo -e "${RED}✗ Failed to apply route $route_id (HTTP $response)${NC}"
        return 1
    fi
}

# Parse and apply each route from the config file
routes=$(jq -c '.routes[]' "$CONFIG_FILE" 2>/dev/null)

if [ $? -ne 0 ]; then
    echo -e "${RED}Error: Failed to parse configuration file!${NC}"
    exit 1
fi

success_count=0
fail_count=0

while IFS= read -r route; do
    route_id=$(echo "$route" | jq -r '.id')
    
    if apply_route "$route_id" "$route"; then
        ((success_count++))
    else
        ((fail_count++))
    fi
    
    echo ""
done <<< "$routes"

# Summary
echo "================================"
echo -e "${GREEN}Successfully applied: $success_count routes${NC}"
if [ $fail_count -gt 0 ]; then
    echo -e "${RED}Failed: $fail_count routes${NC}"
else
    echo -e "${GREEN}All routes applied successfully!${NC}"
fi

# Test the configuration
echo ""
echo -e "${YELLOW}Testing APISIX Admin API...${NC}"
test_response=$(curl -s "$APISIX_ADMIN_URL/apisix/admin/routes" -H "X-API-KEY: $API_KEY" | jq '.total' 2>/dev/null)

if [ -n "$test_response" ]; then
    echo -e "${GREEN}✓ APISIX Admin API is responding. Total routes: $test_response${NC}"
else
    echo -e "${RED}✗ Could not verify APISIX Admin API${NC}"
fi