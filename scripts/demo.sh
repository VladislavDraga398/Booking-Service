#!/usr/bin/env bash
set -euo pipefail

API_BASE="${API_BASE:-http://localhost:8083}"
EMAIL="${EMAIL:-alice+$(date +%s)@example.com}"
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
echo "EMAIL=$EMAIL"
echo "START_AT=$START_AT"
echo "END_AT=$END_AT"

USER_RESP=$(curl -sS -X POST "$API_BASE/api/v1/users" \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"$EMAIL\"}" \
  -w "\n%{http_code}")

USER_STATUS=$(printf '%s\n' "$USER_RESP" | tail -n 1)
USER_JSON=$(printf '%s\n' "$USER_RESP" | sed '$d')
if [[ "$USER_STATUS" != "201" ]]; then
  echo "Expected user create status 201, got $USER_STATUS"
  printf '%s\n' "$USER_JSON"
  exit 1
fi

USER_ID=$(printf '%s\n' "$USER_JSON" | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])')
[ -n "$USER_ID" ] || { echo "USER_ID parse failed"; exit 1; }

echo "USER_ID=$USER_ID"
print_json "User response:" "$USER_JSON"

RESOURCE_RESP=$(curl -sS -X POST "$API_BASE/api/v1/resources" \
  -H "X-User-ID: $USER_ID" \
  -H "Content-Type: application/json" \
  -d "{\"name\":\"$RESOURCE_NAME\",\"location\":\"$RESOURCE_LOCATION\"}" \
  -w "\n%{http_code}")

RESOURCE_STATUS=$(printf '%s\n' "$RESOURCE_RESP" | tail -n 1)
RESOURCE_JSON=$(printf '%s\n' "$RESOURCE_RESP" | sed '$d')
if [[ "$RESOURCE_STATUS" != "201" ]]; then
  echo "Expected resource create status 201, got $RESOURCE_STATUS"
  printf '%s\n' "$RESOURCE_JSON"
  exit 1
fi

RESOURCE_ID=$(printf '%s\n' "$RESOURCE_JSON" | python3 -c 'import sys,json; print(json.load(sys.stdin)["id"])')
[ -n "$RESOURCE_ID" ] || { echo "RESOURCE_ID parse failed"; exit 1; }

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
echo "Create overlapping booking (should be 409):"
OVERLAP_CREATE_RESP=$(curl -sS -X POST "$API_BASE/api/v1/bookings" \
  -H "X-User-ID: $USER_ID" \
  -H "Content-Type: application/json" \
  -d "{\"resource_id\":\"$RESOURCE_ID\",\"start_at\":\"$START_AT\",\"end_at\":\"$END_AT\"}" \
  -w "\n%{http_code}")

OVERLAP_CREATE_STATUS=$(printf '%s\n' "$OVERLAP_CREATE_RESP" | tail -n 1)
OVERLAP_CREATE_BODY=$(printf '%s\n' "$OVERLAP_CREATE_RESP" | sed '$d')
if [[ "$OVERLAP_CREATE_STATUS" != "409" ]]; then
  echo "Expected overlap booking status 409, got $OVERLAP_CREATE_STATUS"
  printf '%s\n' "$OVERLAP_CREATE_BODY"
  exit 1
fi
print_json "Overlap conflict response:" "$OVERLAP_CREATE_BODY"

echo "Suggest slots:"
SLOTS_RESP=$(curl -sS "$API_BASE/api/v1/resources/$RESOURCE_ID/slots?start_at=$START_AT&end_at=$END_AT&limit=3" \
  -H "X-User-ID: $USER_ID" \
  -w "\n%{http_code}")
SLOTS_STATUS=$(printf '%s\n' "$SLOTS_RESP" | tail -n 1)
SLOTS_JSON=$(printf '%s\n' "$SLOTS_RESP" | sed '$d')
if [[ "$SLOTS_STATUS" != "200" ]]; then
  echo "Expected suggest slots status 200, got $SLOTS_STATUS"
  printf '%s\n' "$SLOTS_JSON"
  exit 1
fi
print_json "Suggested slots response:" "$SLOTS_JSON"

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

echo "List my bookings:"
LIST_BOOKINGS_JSON=$(curl -sS "$API_BASE/api/v1/bookings" -H "X-User-ID: $USER_ID")
printf '%s\n' "$LIST_BOOKINGS_JSON" | pretty_json
echo ""

echo "List my cancelled bookings:"
LIST_CANCELLED_JSON=$(curl -sS "$API_BASE/api/v1/bookings?status=cancelled" -H "X-User-ID: $USER_ID")
printf '%s\n' "$LIST_CANCELLED_JSON" | pretty_json
echo ""

echo "List my bookings by resource:"
LIST_RESOURCE_JSON=$(curl -sS "$API_BASE/api/v1/bookings?resource_id=$RESOURCE_ID" -H "X-User-ID: $USER_ID")
printf '%s\n' "$LIST_RESOURCE_JSON" | pretty_json
echo ""

echo "List my bookings in time window (from/to):"
LIST_WINDOW_JSON=$(curl -sS "$API_BASE/api/v1/bookings?from=$START_AT&to=$END_AT" -H "X-User-ID: $USER_ID")
printf '%s\n' "$LIST_WINDOW_JSON" | pretty_json
echo ""

BOB_EMAIL="bob+$(date +%s)@example.com"
OTHER_USER_RESP=$(curl -sS -X POST "$API_BASE/api/v1/users" \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"$BOB_EMAIL\"}" \
  -w "\n%{http_code}")
OTHER_USER_STATUS=$(printf '%s\n' "$OTHER_USER_RESP" | tail -n 1)
OTHER_USER_JSON=$(printf '%s\n' "$OTHER_USER_RESP" | sed '$d')
if [[ "$OTHER_USER_STATUS" != "201" ]]; then
  echo "Expected other user create status 201, got $OTHER_USER_STATUS"
  printf '%s\n' "$OTHER_USER_JSON"
  exit 1
fi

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

REBOOK_RESP=$(curl -sS -X POST "$API_BASE/api/v1/bookings" \
  -H "X-User-ID: $USER_ID" \
  -H "Content-Type: application/json" \
  -d "{\"resource_id\":\"$RESOURCE_ID\",\"start_at\":\"$START_AT\",\"end_at\":\"$END_AT\"}" \
  -w "\n%{http_code}")

REBOOK_STATUS=$(printf '%s\n' "$REBOOK_RESP" | tail -n 1)
REBOOK_BODY=$(printf '%s\n' "$REBOOK_RESP" | sed '$d')
if [[ "$REBOOK_STATUS" != "201" ]]; then
  echo "Expected rebook status 201 after cancel, got $REBOOK_STATUS"
  printf '%s\n' "$REBOOK_BODY"
  exit 1
fi
echo "Rebook status: $REBOOK_STATUS"
