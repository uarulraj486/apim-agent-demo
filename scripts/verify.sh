#!/usr/bin/env bash
# End-to-end check: subscribe a test app to HelloAPI via the Developer Portal REST API,
# get an access token and call the API through the gateway.
set -euo pipefail

# With APIM_ENV=<dev|test|qa>, hosts come from env/<APIM_ENV>.properties.
prop() { sed -nE "s/^[[:space:]]*$1[[:space:]]*[=:][[:space:]]*(.*)$/\1/p" "env/$APIM_ENV.properties" | head -1; }
if [ -n "${APIM_ENV:-}" ]; then
  APIM_URL=${APIM_URL:-$(prop apim.url)}
  GW_URL=${GW_URL:-$(prop gateway.url)}
fi
APIM_URL=${APIM_URL:-https://localhost:9453}
GW_URL=${GW_URL:-https://localhost:8253}
APIM_USER=${APIM_USER:-admin}
APIM_PASS=${APIM_PASS:-admin}
API_NAME=${API_NAME:-HelloAPI}
KEY_TYPE=${KEY_TYPE:-PRODUCTION}   # PRODUCTION or SANDBOX token/endpoint
APP_NAME=${APP_NAME:-HelloAgentVerifyApp}

json() { python3 -c "import sys,json;d=json.load(sys.stdin);print($1)"; }

# DevPortal API version: v3 on 4.x, v1 on 3.2.x
STORE=$APIM_URL/api/am/store/v3
[ "$(curl -sk -o /dev/null -w '%{http_code}' "$STORE/apis")" = 404 ] && STORE=$APIM_URL/api/am/store/v1

DCR=$(curl -sfk -u "$APIM_USER:$APIM_PASS" -H 'Content-Type: application/json' \
  -d "{\"clientName\":\"gh_apim_verify\",\"owner\":\"$APIM_USER\",\"grantType\":\"password refresh_token\",\"saasApp\":true}" \
  "$APIM_URL/client-registration/v0.17/register")
CID=$(echo "$DCR" | json 'd["clientId"]'); CSEC=$(echo "$DCR" | json 'd["clientSecret"]')
AT=$(curl -sfk -u "$CID:$CSEC" -d "grant_type=password&username=$APIM_USER&password=$APIM_PASS&scope=apim:subscribe apim:app_manage apim:sub_manage" \
  "$APIM_URL/oauth2/token" | json 'd["access_token"]')
H="Authorization: Bearer $AT"

API_ID=$(curl -sfk -H "$H" "$STORE/apis?query=name:$API_NAME" | json "[a['id'] for a in d['list'] if a['name']=='$API_NAME'][0]")
CONTEXT=$(curl -sfk -H "$H" "$STORE/apis/$API_ID" | json 'd["context"]')
VERSION=$(curl -sfk -H "$H" "$STORE/apis/$API_ID" | json 'd["version"]')

APP_ID=$(curl -sfk -H "$H" "$STORE/applications?query=$APP_NAME" | json "next((a['applicationId'] for a in d['list'] if a['name']=='$APP_NAME'),'')")
if [ -z "$APP_ID" ]; then
  APP_ID=$(curl -sfk -H "$H" -H 'Content-Type: application/json' \
    -d "{\"name\":\"$APP_NAME\",\"throttlingPolicy\":\"Unlimited\",\"tokenType\":\"JWT\"}" \
    "$STORE/applications" | json 'd["applicationId"]')
fi

curl -sk -o /dev/null -H "$H" -H 'Content-Type: application/json' \
  -d "{\"applicationId\":\"$APP_ID\",\"apiId\":\"$API_ID\",\"throttlingPolicy\":\"Unlimited\"}" \
  "$STORE/subscriptions" || true

KEYS=$(curl -sk -H "$H" "$STORE/applications/$APP_ID/keys/$KEY_TYPE")
CK=$(echo "$KEYS" | json 'd.get("consumerKey") or ""' 2>/dev/null || true)
if [ -z "$CK" ]; then
  KEYS=$(curl -sfk -H "$H" -H 'Content-Type: application/json' \
    -d "{\"keyType\":\"$KEY_TYPE\",\"grantTypesToBeSupported\":[\"client_credentials\"],\"validityTime\":3600}" \
    "$STORE/applications/$APP_ID/generate-keys")
  CK=$(echo "$KEYS" | json 'd["consumerKey"]')
fi
CS=$(echo "$KEYS" | json 'd["consumerSecret"]')

TOKEN=$(curl -sfk -u "$CK:$CS" -d 'grant_type=client_credentials' "$APIM_URL/oauth2/token" | json 'd["access_token"]')

# TOKEN_ONLY=1 prints "<token> <gateway base URL>" for other scripts and stops here.
if [ -n "${TOKEN_ONLY:-}" ]; then
  B="$GW_URL$CONTEXT"; [[ "$CONTEXT" == *"$VERSION"* ]] || B="$B/$VERSION"
  echo "$TOKEN $B"; exit 0
fi

# The DevPortal context usually already includes the version (/hello/1.0.0); add it if not.
URL="$GW_URL$CONTEXT/greet?name=Dev"
[[ "$CONTEXT" == *"$VERSION"* ]] || URL="$GW_URL$CONTEXT/$VERSION/greet?name=Dev"
echo "GET $URL"
curl -sk -w '\nHTTP %{http_code} in %{time_total}s\n' -H "Authorization: Bearer $TOKEN" "$URL${DELAY_MS:+&delayMs=$DELAY_MS}"
