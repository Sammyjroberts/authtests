#!/bin/bash

echo "=== Keto Authorization Testing Script ==="
echo ""

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Wait for services to be ready
echo "Waiting for services to be ready..."
sleep 5

# 1. Test Keto is running
echo -e "${BLUE}1. Testing Keto health check...${NC}"
curl -s http://localhost:4466/health/ready
echo -e "\n"

# 2. Load initial permissions
echo -e "${BLUE}2. Loading initial permissions...${NC}"
cd keto && ./load-permissions.sh && cd ..
echo ""

# 3. Test permission checks directly with Keto
echo -e "${BLUE}3. Testing direct Keto permission checks...${NC}"

echo "Checking if alice@example.com owns project-readme..."
curl -X POST http://localhost:4466/relation-tuples/check \
  -H "Content-Type: application/json" \
  -d '{
    "namespace": "files",
    "object": "project-readme",
    "relation": "owners",
    "subject_id": "alice@example.com"
  }' | jq .
echo ""

echo "Checking if charlie@example.com can view project-readme (should be allowed via group)..."
curl -X POST http://localhost:4466/relation-tuples/check \
  -H "Content-Type: application/json" \
  -d '{
    "namespace": "files",
    "object": "project-readme",
    "relation": "view",
    "subject_id": "charlie@example.com"
  }' | jq .
echo ""

echo "Checking if eve@example.com can view project-readme (should be denied)..."
curl -X POST http://localhost:4466/relation-tuples/check \
  -H "Content-Type: application/json" \
  -d '{
    "namespace": "files",
    "object": "project-readme",
    "relation": "view",
    "subject_id": "eve@example.com"
  }' | jq .
echo ""

# 4. Test Echo service endpoints
echo -e "${BLUE}4. Testing Echo service with authorization...${NC}"

echo "Testing public endpoint (should work without auth)..."
curl -s http://localhost:3001/ping | jq .
echo ""

echo "Testing protected file endpoint WITHOUT auth (should fail)..."
curl -s -X GET http://localhost:3001/files/project-readme | jq .
echo ""

echo "Testing protected file endpoint WITH auth as alice@example.com (should succeed)..."
curl -s -X GET http://localhost:3001/files/project-readme \
  -H "X-Auth-Request-Email: alice@example.com" | jq .
echo ""

echo "Testing protected file endpoint WITH auth as eve@example.com (should be forbidden)..."
curl -s -X GET http://localhost:3001/files/project-readme \
  -H "X-Auth-Request-Email: eve@example.com" | jq .
echo ""

echo "Testing file edit as bob@example.com (should succeed - bob is admin)..."
curl -s -X PUT http://localhost:3001/files/project-readme \
  -H "X-Auth-Request-Email: bob@example.com" \
  -H "Content-Type: application/json" \
  -d '{"content": "Updated content"}' | jq .
echo ""

echo "Testing file delete as charlie@example.com (should fail - charlie is only member)..."
curl -s -X DELETE http://localhost:3001/files/project-readme \
  -H "X-Auth-Request-Email: charlie@example.com" | jq .
echo ""

# 5. Test permission check endpoint
echo -e "${BLUE}5. Testing permission check endpoint...${NC}"
curl -s -X POST http://localhost:3001/permissions/check \
  -H "X-Auth-Request-Email: alice@example.com" \
  -H "Content-Type: application/json" \
  -d '{
    "namespace": "files",
    "object": "secret-config",
    "relation": "view"
  }' | jq .
echo ""

# 6. Test group permissions
echo -e "${BLUE}6. Testing group permissions...${NC}"
echo "Testing group view as bob@example.com (admin of developers group)..."
curl -s -X GET http://localhost:3001/groups/developers \
  -H "X-Auth-Request-Email: bob@example.com" | jq .
echo ""

echo "Testing add member to group as charlie@example.com (should fail - not admin)..."
curl -s -X POST http://localhost:3001/groups/developers/members \
  -H "X-Auth-Request-Email: charlie@example.com" \
  -H "Content-Type: application/json" \
  -d '{"user_id": "new@example.com"}' | jq .
echo ""

# 7. Test organization permissions
echo -e "${BLUE}7. Testing organization permissions...${NC}"
echo "Testing org view as charlie@example.com (member of acme-corp)..."
curl -s -X GET http://localhost:3001/organizations/acme-corp \
  -H "X-Auth-Request-Email: charlie@example.com" | jq .
echo ""

echo -e "${GREEN}=== Testing complete! ===${NC}"
echo ""
echo "You can also:"
echo "1. Visit http://localhost:8082 for the Keto UI"
echo "2. Check Keto logs: docker-compose logs keto"
echo "3. List all permissions: curl http://localhost:4466/relation-tuples | jq ."