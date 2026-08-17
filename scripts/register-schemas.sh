#!/usr/bin/env bash
# Registers the schemas for the demo producers against a running
# schema-registry. Run this once after starting the stack, before starting
# orders-service / users-service, so the gateway can validate their events.
set -euo pipefail

REGISTRY="${REGISTRY_ADDR:-http://localhost:8080}"

curl -sf -X POST "$REGISTRY/schemas" -d '{
  "event_type": "order.created",
  "version": 1,
  "required": ["order_id", "customer_id", "amount"],
  "fields": {
    "order_id": "string",
    "customer_id": "string",
    "amount": "number"
  }
}' | jq .

curl -sf -X POST "$REGISTRY/schemas" -d '{
  "event_type": "user.signup",
  "version": 1,
  "required": ["user_id", "email"],
  "fields": {
    "user_id": "string",
    "email": "string"
  }
}' | jq .

echo "schemas registered"
