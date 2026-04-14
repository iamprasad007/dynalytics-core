#!/bin/bash

# Keycloak Setup Script for Dynalytics
# This script automates Keycloak realm and client setup

set -e

KUBECONFIG=$HOME/.kube/config
export KUBECONFIG

KEYCLOAK_POD=$(kubectl get pods -n dynalytics-core -l app=keycloak -o jsonpath='{.items[0].metadata.name}')
KEYCLOAK_URL="http://localhost:8081"
ADMIN_USER="admin"
ADMIN_PASS="admin123"
REALM_NAME="dynalytics"
CLIENT_NAME="dynalytics-core"

echo "=========================================="
echo "Keycloak Setup for Dynalytics"
echo "=========================================="
echo ""

# Step 1: Port forward to Keycloak
echo "[1/5] Setting up port forward to Keycloak..."
kubectl port-forward -n dynalytics-core pod/$KEYCLOAK_POD 8081:8080 &
PORT_FORWARD_PID=$!
sleep 2

# Step 2: Get admin token
echo "[2/5] Getting admin token..."
ADMIN_TOKEN=$(curl -s -X POST \
  "$KEYCLOAK_URL/realms/master/protocol/openid-connect/token" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "client_id=admin-cli" \
  -d "username=$ADMIN_USER" \
  -d "password=$ADMIN_PASS" \
  -d "grant_type=password" | jq -r '.access_token')

if [ -z "$ADMIN_TOKEN" ] || [ "$ADMIN_TOKEN" = "null" ]; then
  echo "❌ Failed to get admin token"
  kill $PORT_FORWARD_PID 2>/dev/null || true
  exit 1
fi
echo "✓ Got admin token"

# Step 3: Create realm
echo "[3/5] Creating '$REALM_NAME' realm..."
REALM_RESPONSE=$(curl -s -X POST \
  "$KEYCLOAK_URL/admin/realms" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "realm": "'$REALM_NAME'",
    "enabled": true,
    "displayName": "Dynalytics Realm"
  }')

if echo "$REALM_RESPONSE" | jq -e '.realm' > /dev/null 2>&1; then
  echo "✓ Realm created successfully"
elif curl -s -X GET "$KEYCLOAK_URL/admin/realms/$REALM_NAME" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq -e '.realm' > /dev/null 2>&1; then
  echo "✓ Realm already exists"
else
  echo "❌ Failed to create realm"
  kill $PORT_FORWARD_PID 2>/dev/null || true
  exit 1
fi

# Step 4: Create client
echo "[4/5] Creating '$CLIENT_NAME' client..."
CLIENT_RESPONSE=$(curl -s -X POST \
  "$KEYCLOAK_URL/admin/realms/$REALM_NAME/clients" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "clientId": "'$CLIENT_NAME'",
    "name": "Dynalytics Core Application",
    "enabled": true,
    "publicClient": false,
    "standardFlowEnabled": true,
    "implicitFlowEnabled": false,
    "directAccessGrantsEnabled": true,
    "redirectUris": [
      "http://localhost:8080/*",
      "http://dynalytics-core-svc.dynalytics-core.svc.cluster.local/*"
    ],
    "webOrigins": [
      "http://localhost:8080",
      "http://dynalytics-core-svc.dynalytics-core.svc.cluster.local"
    ],
    "attributes": {
      "access.token.lifespan": "3600"
    }
  }')

if echo "$CLIENT_RESPONSE" | jq -e '.id' > /dev/null 2>&1; then
  CLIENT_ID=$(echo "$CLIENT_RESPONSE" | jq -r '.id')
  echo "✓ Client created: $CLIENT_ID"
elif CLIENT_ID=$(curl -s -X GET "$KEYCLOAK_URL/admin/realms/$REALM_NAME/clients?clientId=$CLIENT_NAME" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq -r '.[0].id' 2>/dev/null); then
  if [ -n "$CLIENT_ID" ] && [ "$CLIENT_ID" != "null" ]; then
    echo "✓ Client already exists: $CLIENT_ID"
  else
    echo "❌ Failed to create client"
    kill $PORT_FORWARD_PID 2>/dev/null || true
    exit 1
  fi
else
  echo "❌ Failed to create client"
  kill $PORT_FORWARD_PID 2>/dev/null || true
  exit 1
fi

# Step 5: Get client secret
echo "[5/5] Getting client credentials..."
CLIENT_SECRET=$(curl -s -X GET \
  "$KEYCLOAK_URL/admin/realms/$REALM_NAME/clients/$CLIENT_ID/client-secret" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq -r '.value')

echo ""
echo "=========================================="
echo "✓ Setup Complete!"
echo "=========================================="
echo ""
echo "Realm: $REALM_NAME"
echo "Client ID: $CLIENT_NAME"
echo "Client Secret: $CLIENT_SECRET"
echo ""
echo "JWKS URL: http://keycloak-svc.dynalytics-core.svc.cluster.local/realms/$REALM_NAME/protocol/openid-connect/certs"
echo "Issuer: http://keycloak-svc.dynalytics-core.svc.cluster.local/realms/$REALM_NAME"
echo ""
echo "Admin Console: $KEYCLOAK_URL/admin"
echo "Realm URL: $KEYCLOAK_URL/realms/$REALM_NAME"
echo ""

# Cleanup
kill $PORT_FORWARD_PID 2>/dev/null || true

echo "ℹ️  To access Keycloak Admin Console:"
echo "   kubectl port-forward -n dynalytics-core svc/keycloak-svc 8081:80"
echo "   Then visit: http://localhost:8081/admin"
echo ""
