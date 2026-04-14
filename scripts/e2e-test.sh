#!/bin/bash

# Complete end-to-end Keycloak + Dynalytics test

set -e

KUBECONFIG=$HOME/.kube/config
export KUBECONFIG

echo "=========================================="
echo "Dynalytics + Keycloak E2E Test"
echo "=========================================="
echo ""

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 1. Check services are running
echo -e "${BLUE}[1/6] Checking services...${NC}"
KEYCLOAK_READY=$(kubectl get deployment keycloak -n dynalytics-core -o jsonpath='{.status.readyReplicas}')
APP_READY=$(kubectl get deployment dynalytics-core -n dynalytics-core -o jsonpath='{.status.readyReplicas}')

if [ "$KEYCLOAK_READY" = "1" ]; then
  echo -e "${GREEN}✓ Keycloak running${NC}"
else
  echo "❌ Keycloak not ready (ready: $KEYCLOAK_READY/1)"
  exit 1
fi

if [ "$APP_READY" -ge "1" ]; then
  echo -e "${GREEN}✓ Dynalytics-core running${NC}"
else
  echo "❌ Dynalytics-core not ready (ready: $APP_READY/2)"
  exit 1
fi

# 2. Port forward services
echo -e "${BLUE}[2/6] Setting up port forwarding...${NC}"
kubectl port-forward -n dynalytics-core svc/keycloak-svc 8081:80 > /dev/null 2>&1 &
KEYCLOAK_PF=$!

kubectl port-forward -n dynalytics-core svc/dynalytics-core-svc 8080:80 > /dev/null 2>&1 &
APP_PF=$!

sleep 3
echo -e "${GREEN}✓ Port forwarding active${NC}"

cleanup() {
  kill $KEYCLOAK_PF $APP_PF 2>/dev/null || true
}
trap cleanup EXIT

# 3. Test health endpoint
echo -e "${BLUE}[3/6] Testing /health endpoint...${NC}"
HEALTH=$(curl -s http://localhost:8080/health | jq -r '.success')
if [ "$HEALTH" = "true" ]; then
  echo -e "${GREEN}✓ Health check passed${NC}"
else
  echo "❌ Health check failed"
  exit 1
fi

# 4. Create test user
echo -e "${BLUE}[4/6] Creating test user...${NC}"
TEST_USER="testuser_$(date +%s)"
TEST_PASS="TestPass123!"

ADMIN_TOKEN=$(curl -s -X POST \
  "http://localhost:8081/realms/master/protocol/openid-connect/token" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "client_id=admin-cli" \
  -d "username=admin" \
  -d "password=admin123" \
  -d "grant_type=password" | jq -r '.access_token')

USER_RESPONSE=$(curl -s -X POST \
  "http://localhost:8081/admin/realms/dynalytics/users" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "'$TEST_USER'",
    "email": "'$TEST_USER'@test.local",
    "enabled": true,
    "emailVerified": true
  }')

USER_ID=$(curl -s -X GET "http://localhost:8081/admin/realms/dynalytics/users?username=$TEST_USER" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq -r '.[0].id')

curl -s -X PUT \
  "http://localhost:8081/admin/realms/dynalytics/users/$USER_ID/reset-password" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "type": "password",
    "value": "'$TEST_PASS'",
    "temporary": false
  }' > /dev/null

echo -e "${GREEN}✓ Test user created: $TEST_USER${NC}"

# 5. Get JWT token
echo -e "${BLUE}[5/6] Getting JWT token...${NC}"
TOKEN=$(curl -s -X POST \
  "http://localhost:8081/realms/dynalytics/protocol/openid-connect/token" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -u "dynalytics-core:gnsF7uU9OoXmnSUrww0GZBisPfIRGB8d" \
  -d "username=$TEST_USER" \
  -d "password=$TEST_PASS" \
  -d "grant_type=password" | jq -r '.access_token')

if [ -z "$TOKEN" ] || [ "$TOKEN" = "null" ]; then
  echo "❌ Failed to get token"
  exit 1
fi

echo -e "${GREEN}✓ Token obtained${NC}"
echo "  Token (first 50 chars): ${TOKEN:0:50}..."

# 6. Test protected endpoint
echo -e "${BLUE}[6/6] Testing protected endpoint (/api/me)...${NC}"
ME_RESPONSE=$(curl -s -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/me)
SUCCESS=$(echo "$ME_RESPONSE" | jq -r '.success')

if [ "$SUCCESS" = "true" ]; then
  echo -e "${GREEN}✓ Protected endpoint test passed${NC}"
  echo ""
  echo "User Info:"
  echo "$ME_RESPONSE" | jq '.data'
else
  echo "❌ Protected endpoint test failed"
  echo "Response: $ME_RESPONSE"
  exit 1
fi

echo ""
echo "=========================================="
echo -e "${GREEN}✓ All tests passed!${NC}"
echo "=========================================="
echo ""
echo "Test Summary:"
echo "  - Keycloak: Running ✓"
echo "  - Dynalytics-core: Running ✓"
echo "  - Health endpoint: OK ✓"
echo "  - JWT authentication: OK ✓"
echo "  - Protected endpoint: OK ✓"
echo ""
echo "Test user credentials:"
echo "  Username: $TEST_USER"
echo "  Password: $TEST_PASS"
echo ""
