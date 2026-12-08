#!/usr/bin/env bash
# Local end-to-end promotion test: dev -> test -> qa, production and sandbox.
#
# For each environment it starts that environment's production and sandbox
# backends, deploys the API (placeholders filled from env/<env>.properties),
# then for each key type gets a PRODUCTION / SANDBOX token, waits until the
# gateway routes to the new backend, and runs the test cases through the
# gateway. Results go to results/e2e-results.md.
#
#   SYNAPSE_DIR=<pack>/repository/deployment/server/synapse-configs/default
#               also check the deployed endpoint XML (local pack only)
#   TIMEOUT_TEST=1  also prove each endpoint timeout fires
#               (slow: waits timeout + ~20s per endpoint)
set -uo pipefail
cd "$(dirname "$0")/.."

ENVS=${ENVS:-"dev test qa"}
OUT=results/e2e-results.md
mkdir -p results
pass=0; fail=0

prop() { sed -nE "s/^[[:space:]]*$2[[:space:]]*[=:][[:space:]]*(.*)$/\1/p" "env/$1.properties" | head -1; }

row() { # env case expected actual
  local ok=FAIL
  [[ "$4" == $3 ]] && ok=PASS && pass=$((pass+1)) || fail=$((fail+1))
  printf '| %s | %s | `%s` | `%s` | %s |\n' "$1" "$2" "$3" "$4" "$ok" | tee -a "$OUT"
}

# req METHOD URL [curl args...] -> "<http code> <body on one line>"
req() {
  local m=$1 u=$2 o; shift 2
  o=$(curl -sk -m 150 -X "$m" -w $'\n%{http_code}' "$@" "$u")
  echo "${o##*$'\n'} $(printf '%s' "${o%$'\n'*}" | tr -d '\n')"
}

start_backend() { # name url
  local port=${2##*:}
  lsof -tiTCP:"$port" -sTCP:LISTEN | xargs kill 2>/dev/null; sleep 1
  (BACKEND_ENV=$1 PORT=$port nohup ./bin/hello-backend > "results/backend-$1.log" 2>&1 &)
}

{
  echo "# HelloAPI promotion test results"
  echo
  echo "Run: $(date '+%Y-%m-%d %H:%M:%S %Z')"
  echo
  echo "| Env | Case | Expected | Actual | Result |"
  echo "|---|---|---|---|---|"
} > "$OUT"

for e in $ENVS; do
  echo ">>> [$e]"
  for kt in production sandbox; do start_backend "$e-$kt" "$(prop "$e" $kt.endpoint.url)"; done
  sleep 1

  ./bin/apim-agent -env "$e" 2>&1 | grep -vE '^\[[1-3]\]' | sed "s/^/    /"

  for kt in production sandbox; do
    url=$(prop "$e" $kt.endpoint.url); tmo=$(prop "$e" $kt.endpoint.timeout.ms); tag="$e-$kt"; KT=$(echo $kt | tr a-z A-Z)
    read -r TOKEN BASE < <(APIM_ENV=$e KEY_TYPE=$KT TOKEN_ONLY=1 ./scripts/verify.sh)
    H="Authorization: Bearer $TOKEN"

    # 3.2.x redeploys asynchronously: wait until the gateway reaches the new backend.
    for i in $(seq 1 30); do
      [[ "$(req GET "$BASE/health" -H "$H")" == *"\"backend\":\"$tag\""* ]] && break; sleep 2
    done
    echo "    $KT token -> gateway routes to $tag backend (after ~$((i*2))s)"

    r=$(req GET "$BASE/greet?name=$e" -H "$H")
    row "$e" "$KT token: GET /greet routed to $url" "200 *\"backend\":\"$tag\"*Hello, $e*" "$r"
    r=$(req GET "$BASE/health" -H "$H")
    row "$e" "$KT token: GET /health" "200 *\"status\":\"UP\"*" "$r"
    r=$(req POST "$BASE/echo" -H "$H" -H 'Content-Type: application/json' -d "{\"env\":\"$e\",\"n\":1}")
    row "$e" "$KT token: POST /echo JSON body passthrough" "200 *\"received\":{\"env\":\"$e\",\"n\":1}*" "$r"
    r=$(req GET "$BASE/status?code=503" -H "$H")
    row "$e" "$KT token: GET /status?code=503 passthrough" "503 *\"status\":503*" "$r"
    r=$(req GET "$BASE/greet?delayMs=3000" -H "$H")
    row "$e" "$KT token: GET /greet 3s delay (< ${tmo}ms timeout)" "200 *Hello*" "$r"

    if [ -n "${SYNAPSE_DIR:-}" ]; then
      f="$SYNAPSE_DIR/endpoints/HelloAPI--v1.0.0_API${kt}Endpoint.xml"
      # The endpoint file is persisted a little after the in-memory redeploy.
      for i in $(seq 1 15); do grep -q "uri-template=\"$url\"" "$f" && break; sleep 2; done
      row "$e" "$kt endpoint XML: no unreplaced \${...}" "0" "$(grep -c '\${' "$f")"
      row "$e" "$kt endpoint XML: url + timeout from properties" "uri-template=\"$url\" <duration>$tmo</duration>" \
        "$(grep -o 'uri-template="[^"]*"' "$f") $(grep -o '<duration>[0-9]*</duration>' "$f")"
    fi

    if [ -n "${TIMEOUT_TEST:-}" ]; then
      delay=$((tmo + 20000)); start=$(date +%s)
      r=$(req GET "$BASE/greet?delayMs=$delay" -H "$H")
      row "$e" "$KT token: ${delay}ms backend vs ${tmo}ms timeout (gave up after $(( $(date +%s) - start ))s)" "500 *101504*Send timeout*" "$r"
    fi
  done

  r=$(req GET "$BASE/greet")
  row "$e" "GET /greet without token" "401 *900902*" "$r"
  r=$(req GET "$BASE/greet" -H "Authorization: Bearer invalid-token")
  row "$e" "GET /greet invalid token" "401 *900901*" "$r"
  r=$(req GET "$BASE/notdefined" -H "$H")
  row "$e" "GET /notdefined (no such resource)" "404 *No matching resource*" "$r"
done

{
  echo
  echo "**$pass passed, $fail failed**"
} | tee -a "$OUT"
[ "$fail" -eq 0 ]
