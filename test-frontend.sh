#!/bin/bash

echo "=== Frontend Integration Test ==="
echo ""

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}1. Building frontend...${NC}"
cd apps/test-front-end
if pnpm install && pnpm build; then
    echo -e "${GREEN}✓ Frontend build successful${NC}"
else
    echo -e "${RED}✗ Frontend build failed${NC}"
    exit 1
fi
cd ../..

echo ""
echo -e "${BLUE}2. Starting frontend service...${NC}"
if docker-compose build frontend && docker-compose up -d frontend; then
    echo -e "${GREEN}✓ Frontend service started${NC}"
else
    echo -e "${RED}✗ Frontend service failed to start${NC}"
    exit 1
fi

echo ""
echo -e "${BLUE}3. Testing API with proper user ID...${NC}"

echo "Testing file access with user ID:"
curl -s http://localhost:3001/files/project-readme \
  -H "X-Auth-Request-Subject: a25c9c3e-f2d3-4225-b17f-de8c42d27109" | jq .

echo ""
echo "Testing permission check:"
curl -s -X POST http://localhost:3001/permissions/check \
  -H "X-Auth-Request-Subject: a25c9c3e-f2d3-4225-b17f-de8c42d27109" \
  -H "Content-Type: application/json" \
  -d '{"namespace": "files", "object": "project-readme", "relation": "viewers"}' | jq .

echo ""
echo -e "${GREEN}=== Setup Complete! ===${NC}"
echo ""
echo "Next steps:"
echo "1. Visit http://localhost:5173 for the frontend application"
echo "2. The frontend will redirect to Kratos/Hydra for authentication"
echo "3. After login, you'll be able to test protected API endpoints"
echo "4. User permissions are now based on Kratos user IDs instead of email"
echo ""
echo "Services running:"
echo "- Frontend: http://localhost:5173"
echo "- API Gateway (APISIX): http://localhost:9080"
echo "- Auth UI (Kratos): http://localhost:4455"
echo "- Keto UI: http://localhost:8082"
echo ""
echo "Current user ID in permissions: a25c9c3e-f2d3-4225-b17f-de8c42d27109"