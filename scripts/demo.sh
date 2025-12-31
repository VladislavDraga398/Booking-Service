#!/usr/bin/env bash
set -euo pipefail

API_BASE="${API_BASE:-http://localhost:8083}"
EMAIL="${EMAIL:-alice@example.com}"
RESOURCE_NAME="${RESOURCE_NAME:-Room A}"
RESOURCE_LOCATION="${RESOURCE_LOCATION:-Floor 3}"
DEMO_PRETTY="${DEMO_PRETTY:-}"

pretty_json() {
  if command -v jq >/dev/null 2>&1; then
    jq .
  else
    python3 -m json.tool
  fi
}

print_json() {
  local label="$1"
  local payload="$2"

  if [[ "$DEMO_PRETTY" != "1" ]]; then
    return
  fi

  echo "$label"
  printf '%s\n' "$payload" | pretty_json
  echo ""
}

read -r START_AT END_AT < <(
python3 - <<'PY'
from datetime import datetime, timedelta, timezone
start = datetime.now(timezone.utc) + timedelta(minutes=10)
end = start + timedelta(minutes=15)
print(start.isoformat().replace("+00:00", "Z"), end.isoformat().replace("+00:00", "Z"))
PY
)

echo "API_BASE=$API_BASE"
echo "START_AT=$START_AT"
echo "END_AT=$END_AT"

USER_JSON=$(curl -sS -X POST "$API_BASE/api/v1/users" \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"$EMAIL\"}")

USER_ID=$(printf '%s\n' "$USER_JSON" | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])')

echo "USER_ID=$USER_ID"
print_json "User response:" "$USER_JSON"

RESOURCE_JSON=$(curl -sS -X POST "$API_BASE/api/v1/resources" \
  -H "X-User-ID: $USER_ID" \
  -H "Content-Type: application/json" \
  -d "{\"name\":\"$RESOURCE_NAME\",\"location\":\"$RESOURCE_LOCATION\"}")

RESOURCE_ID=$(printf '%s\n' "$RESOURCE_JSON" | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])')

echo "RESOURCE_ID=$RESOURCE_ID"
print_json "Resource response:" "$RESOURCE_JSON"

BOOKING_RESP=$(curl -sS -X POST "$API_BASE/api/v1/bookings" \
  -H "X-User-ID: $USER_ID" \
  -H "Content-Type: application/json" \
  -d "{\"resource_id\":\"$RESOURCE_ID\",\"start_at\":\"$START_AT\",\"end_at\":\"$END_AT\"}" \
  -w "\n%{http_code}")

BOOKING_STATUS=$(printf '%s\n' "$BOOKING_RESP" | tail -n 1)
BOOKING_JSON=$(printf '%s\n' "$BOOKING_RESP" | sed '$d')
if [[ "$BOOKING_STATUS" != "201" ]]; then
  echo "Expected booking create status 201, got $BOOKING_STATUS"
  printf '%s\n' "$BOOKING_JSON"
  exit 1
fi

BOOKING_ID=$(printf '%s\n' "$BOOKING_JSON" | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])')

echo "BOOKING_ID=$BOOKING_ID"
BOOKING_GET_RESP=$(curl -sS "$API_BASE/api/v1/bookings/$BOOKING_ID" \
  -H "X-User-ID: $USER_ID" \
  -w "\n%{http_code}")

BOOKING_GET_STATUS=$(printf '%s\n' "$BOOKING_GET_RESP" | tail -n 1)
BOOKING_GET_JSON=$(printf '%s\n' "$BOOKING_GET_RESP" | sed '$d')
if [[ "$BOOKING_GET_STATUS" != "200" ]]; then
  echo "Expected booking get status 200, got $BOOKING_GET_STATUS"
  printf '%s\n' "$BOOKING_GET_JSON"
  exit 1
fi

BOOKING_GET_ID=$(printf '%s\n' "$BOOKING_GET_JSON" | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])')
if [[ "$BOOKING_GET_ID" != "$BOOKING_ID" ]]; then
  echo "Expected booking id $BOOKING_ID, got $BOOKING_GET_ID"
  exit 1
fi

print_json "Booking response:" "$BOOKING_JSON"

echo "Get booking by id:"
GET_BOOKING_JSON=$(curl -sS "$API_BASE/api/v1/bookings/$BOOKING_ID" \
  -H "X-User-ID: $USER_ID")
printf '%s\n' "$GET_BOOKING_JSON" | pretty_json
echo ""

echo "Get booking (not found):"
curl -sS -o /dev/null -w "Get not found status: %{http_code}\n" \
  "$API_BASE/api/v1/bookings/11111111-2222-3333-4444-555555555555" \
  -H "X-User-ID: $USER_ID"

echo "Bookings for resource:"
BOOKINGS_JSON=$(curl -sS "$API_BASE/api/v1/resources/$RESOURCE_ID/bookings" \
  -H "X-User-ID: $USER_ID"
)

if [[ "$DEMO_PRETTY" == "1" ]]; then
  printf '%s\n' "$BOOKINGS_JSON" | pretty_json
else
  printf '%s\n' "$BOOKINGS_JSON"
fi
echo ""

CANCEL_RESP=$(curl -sS -w "\n%{http_code}" \
  -X PATCH "$API_BASE/api/v1/bookings/$BOOKING_ID/cancel" \
  -H "X-User-ID: $USER_ID"
)

CANCEL_STATUS=$(printf '%s\n' "$CANCEL_RESP" | tail -n 1)
if [[ "$CANCEL_STATUS" != "204" ]]; then
  CANCEL_BODY=$(printf '%s\n' "$CANCEL_RESP" | sed '$d')
  echo "Expected cancel status 204, got $CANCEL_STATUS"
  printf '%s\n' "$CANCEL_BODY"
  exit 1
fi
echo "Cancel status: $CANCEL_STATUS"

echo "Get booking after cancel:"
CANCELLED_JSON=$(curl -sS "$API_BASE/api/v1/bookings/$BOOKING_ID" \
  -H "X-User-ID: $USER_ID")
printf '%s\n' "$CANCELLED_JSON" | pretty_json
echo ""

BOB_EMAIL="bob+$(date +%s)@example.com"
OTHER_USER_JSON=$(curl -sS -X POST "$API_BASE/api/v1/users" \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"$BOB_EMAIL\"}")
OTHER_USER_ID=$(printf '%s' "$OTHER_USER_JSON" | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])')

[ -n "$OTHER_USER_ID" ] || { echo "OTHER_USER_ID parse failed"; exit 1; }

echo "OTHER_USER_ID=$OTHER_USER_ID"
echo "Other user response:"
printf '%s' "$OTHER_USER_JSON" | pretty_json
echo ""

echo "Get booking as other user (should be 404):"
curl -sS -o /dev/null -w "Other user get status: %{http_code}\n" \
  "$API_BASE/api/v1/bookings/$BOOKING_ID" \
  -H "X-User-ID: $OTHER_USER_ID"

CANCEL_AGAIN_RESP=$(curl -sS -w "\n%{http_code}" \
  -X PATCH "$API_BASE/api/v1/bookings/$BOOKING_ID/cancel" \
  -H "X-User-ID: $USER_ID"
)

CANCEL_AGAIN_STATUS=$(printf '%s\n' "$CANCEL_AGAIN_RESP" | tail -n 1)
if [[ "$CANCEL_AGAIN_STATUS" != "204" ]]; then
  CANCEL_AGAIN_BODY=$(printf '%s\n' "$CANCEL_AGAIN_RESP" | sed '$d')
  echo "Expected second cancel status 204, got $CANCEL_AGAIN_STATUS"
  printf '%s\n' "$CANCEL_AGAIN_BODY"
  exit 1
fi
echo "Cancel again status: $CANCEL_AGAIN_STATUS"

OVERLAP_RESP=$(curl -sS -X POST "$API_BASE/api/v1/bookings" \
  -H "X-User-ID: $USER_ID" \
  -H "Content-Type: application/json" \
  -d "{\"resource_id\":\"$RESOURCE_ID\",\"start_at\":\"$START_AT\",\"end_at\":\"$END_AT\"}" \
  -w "\n%{http_code}")

OVERLAP_STATUS=$(printf '%s\n' "$OVERLAP_RESP" | tail -n 1)
OVERLAP_BODY=$(printf '%s\n' "$OVERLAP_RESP" | sed '$d')
if [[ "$OVERLAP_STATUS" != "201" ]]; then
  echo "Expected overlap booking create status 201, got $OVERLAP_STATUS"
  printf '%s\n' "$OVERLAP_BODY"
  exit 1
fi
echo "Overlap booking status: $OVERLAP_STATUS"
