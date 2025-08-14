#!/bin/bash

# Create OAuth2 client in Hydra for APISIX

echo "Creating OAuth2 client in Hydra..."

# Wait for Hydra to be ready
echo "Waiting for Hydra to be ready..."
until curl -f http://localhost:4445/health/ready > /dev/null 2>&1; do
  echo "Waiting for Hydra..."
  sleep 2
done

echo "Hydra is ready. Creating client..."

# Create the OAuth2 client
docker compose exec hydra hydra create oauth2-client \
  --endpoint http://127.0.0.1:4445 \
  --id b286e90e-bd01-4af9-baec-a62f5a975a59 \
  --secret "ndi_kHCFlDH_3e~IaKZWZ9JcjY" \
  --grant-type authorization_code \
  --grant-type refresh_token \
  --response-type code \
  --response-type id_token \
  --scope "openid" \
  --scope "offline_access" \
  --redirect-uri http://localhost:9080/callback \
  --redirect-uri http://localhost:5173 \
  --post-logout-callback http://localhost:5173 \
  --post-logout-callback http://localhost:9080 \
  --token-endpoint-auth-method client_secret_basic

if [ $? -eq 0 ]; then
    echo "✓ OAuth2 client created successfully!"
    echo ""
    echo "Client ID: b286e90e-bd01-4af9-baec-a62f5a975a59"
    echo "Redirect URI: http://localhost:9080/callback"
    echo "Post-logout URI: http://localhost:5173"
else
    echo "✗ Failed to create OAuth2 client"
    echo "Client might already exist. Checking..."
    
    # Try to get the client
    docker compose exec hydra hydra get oauth2-client b286e90e-bd01-4af9-baec-a62f5a975a59 \
      --endpoint http://127.0.0.1:4445
fi