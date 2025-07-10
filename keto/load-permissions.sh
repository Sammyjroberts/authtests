#!/bin/bash
# Script to load initial permissions into Keto

echo "Waiting for Keto to be ready..."
until curl -f http://localhost:4466/health/ready > /dev/null 2>&1; do
  sleep 2
done

echo "Loading initial permissions..."
for tuple in $(cat init-permissions.json | jq -c '.[]'); do
  echo "Creating relation tuple: $tuple"
  curl -X PUT \
    http://localhost:4467/admin/relation-tuples \
    -H "Content-Type: application/json" \
    -d "$tuple"
  echo ""
done

echo "Initial permissions loaded successfully!"