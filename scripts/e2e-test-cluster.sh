#!/bin/bash

# Complete E2E test running entirely from within the cluster

set -e

KUBECONFIG=$HOME/.kube/config
export KUBECONFIG

echo "=========================================="
echo "Dynalytics + Keycloak E2E Test (In-Cluster)"
echo "=========================================="
echo ""

# Create a test pod that will run all tests inside the cluster
TEST_POD=$(kubectl run -n dynalytics-core e2e-test-$RANDOM \
  --image=curlimages/curl \
  --restart=Never \
  --rm -i \
  --command -- sh << 'EOF'

KEYCLOAK_URL="http://keycloak-svc.dynalytics-core.svc.cluster.local"
APP_URL="http://dynalytics-core-svc.dynalytics-core.svc.cluster.local"
ADMIN_USER="admin"
ADMIN_PASS="admin123"
CLIENT_ID="dynalytics-core"
CLIENT_SECRET="gnsF7uU9OoXmnSUrww0GZBisPfIRGB8d"
TEST_USER="testuser"
TEST_PASS="TestPass123!"
REALM="dynalytics"

echo "[1/4] Getting admin token..."
ADMIN_TOKEN=$(curl -s -X POST \
  "$KEYCLOAK_URL/realms/master/protocol/openid-connect/token" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "client_id=admin-cli" \
  -d "username=$ADMIN_USER" \
  -d "password=$ADMIN_PASS" \
  -d "grant_type=password" | grep -o '"access_token":"[^"]*' | cut -d'"' -f4)

if [ -z "$ADMIN_TOKEN" ]; then
  echo "FAIL: Could not get admin token"
  exit 1
fi
echo "OK: Admin token obtained"

echo "[2/4] Getting JWT token for test user..."
sleep 2
TOKEN=$(curl -s -X POST \
  "$KEYCLOAK_URL/realms/$REALM/protocol/openid-connect/token" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -u "$CLIENT_ID:$CLIENT_SECRET" \
  -d "username=$TEST_USER" \
  -d "password=$TEST_PASS" \
  -d "grant_type=password" | grep -o '"access_token":"[^"]*' | cut -d'"' -f4)

if [ -z "$TOKEN" ]; then
  echo "FAIL: Could not get JWT token"
  exit 1
fi
echo "OK: JWT token obtained"
echo "    Token: ${TOKEN:0:50}..."

echo "[3/4] Testing /health endpoint..."
HEALTH=$(curl -s "$APP_URL/health")
if echo "$HEALTH" | grep -q '"success":true'; then
  echo "OK: Health endpoint responded"
else
  echo "FAIL: Health endpoint failed"
  exit 1
fi

echo "[4/4] Testing /api/me protected endpoint..."
ME=$(curl -s -H "Authorization: Bearer $TOKEN" "$APP_URL/api/me")
if echo "$ME" | grep -q '"success":true'; then
  echo "OK: Protected endpoint accessible"
  echo "    Response:"
  echo "$ME" | grep -o '"internal_id":"[^"]*' | cut -d'"' -f4 | sed 's/^/      internal_id: /'
  echo "$ME" | grep -o '"username":"[^"]*' | cut -d'"' -f4 | sed 's/^/      username: /'
  echo "$ME" | grep -o '"email":"[^"]*' | cut -d'"' -f4 | sed 's/^/      email: /'
else
  echo "FAIL: Protected endpoint failed"
  echo "     Response: $ME"
  exit 1
fi

echo ""
echo "=========================================="
echo "✓ ALL TESTS PASSED!"
echo "=========================================="

EOF
)

