#!/bin/bash

# Verify and display Keycloak client details

KUBECONFIG=$HOME/.kube/config
export KUBECONFIG

KEYCLOAK_POD=$(kubectl get pods -n dynalytics-core -l app=keycloak -o jsonpath='{.items[0].metadata.name}')
ADMIN_USER="admin"
ADMIN_PASS="admin123"
REALM_NAME="dynalytics"
CLIENT_NAME="dynalytics-core"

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

# Get client details
CLIENT_ID=$(curl -s -X GET "$KEYCLOAK_URL/admin/realms/$REALM_NAME/clients?clientId=$CLIENT_NAME" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq -r '.[0].id')

if [ -z "$CLIENT_ID" ] || [ "$CLIENT_ID" = "null" ]; then
  echo "❌ Client not found"
  exit 1
fi

# Get full client details
curl -s -X GET "$KEYCLOAK_URL/admin/realms/$REALM_NAME/clients/$CLIENT_ID" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq '.'
