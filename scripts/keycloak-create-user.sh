#!/bin/bash

# Create a test user in Keycloak

KUBECONFIG=$HOME/.kube/config
export KUBECONFIG

KEYCLOAK_POD=$(kubectl get pods -n dynalytics-core -l app=keycloak -o jsonpath='{.items[0].metadata.name}')
ADMIN_USER="admin"
ADMIN_PASS="admin123"
REALM_NAME="dynalytics"
TEST_USER="${1:-testuser}"
TEST_PASS="${2:-password123}"

echo "Creating test user: $TEST_USER"

# Setup port forward
kubectl port-forward -n dynalytics-core pod/$KEYCLOAK_POD 8081:8080 > /dev/null 2>&1 &
PORT_FORWARD_PID=$!
sleep 2

cleanup() {
  kill $PORT_FORWARD_PID 2>/dev/null || true
}
trap cleanup EXIT

KEYCLOAK_URL="http://localhost:8081"

# Get admin token
ADMIN_TOKEN=$(curl -s -X POST \
  "$KEYCLOAK_URL/realms/master/protocol/openid-connect/token" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "client_id=admin-cli" \
  -d "username=$ADMIN_USER" \
  -d "password=$ADMIN_PASS" \
  -d "grant_type=password" | jq -r '.access_token')

# Create user
USER_RESPONSE=$(curl -s -X POST \
  "$KEYCLOAK_URL/admin/realms/$REALM_NAME/users" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "'$TEST_USER'",
    "email": "'$TEST_USER'@dynalytics.local",
    "enabled": true,
    "emailVerified": true,
    "firstName": "Test",
    "lastName": "User"
  }')

USER_ID=$(curl -s -X GET "$KEYCLOAK_URL/admin/realms/$REALM_NAME/users?username=$TEST_USER" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq -r '.[0].id')

if [ -z "$USER_ID" ] || [ "$USER_ID" = "null" ]; then
  echo "❌ Failed to create user"
  exit 1
fi

# Set password
curl -s -X PUT \
  "$KEYCLOAK_URL/admin/realms/$REALM_NAME/users/$USER_ID/reset-password" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "type": "password",
    "value": "'$TEST_PASS'",
    "temporary": false
  }' > /dev/null

echo "✓ User created: $TEST_USER"
echo "✓ Password: $TEST_PASS"
echo ""
echo "Test login with:"
echo "  Username: $TEST_USER"
echo "  Password: $TEST_PASS"
