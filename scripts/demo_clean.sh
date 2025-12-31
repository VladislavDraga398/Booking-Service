#!/usr/bin/env bash
set -euo pipefail

EMAIL="${EMAIL:-alice@example.com}"

if [[ -z "$EMAIL" ]]; then
  echo "EMAIL is required"
  exit 1
fi

SAFE_EMAIL=${EMAIL//\'/\'\'}

echo "Cleaning demo data for EMAIL=$EMAIL"
docker compose exec -T db psql -U booking -d booking \
  -c "DELETE FROM users WHERE email = '${SAFE_EMAIL}';"
