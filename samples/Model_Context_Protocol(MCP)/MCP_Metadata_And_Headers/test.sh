#!/usr/bin/env bash
# Demo / smoke test for the Partner Shipment Tracking sample.
# Start ShipmentTrackingMCPServer (9110) first, then PartnerGatewayMCPServer (9111).
GW=${GW:-http://localhost:9111/mcp}
BE=${BE:-http://localhost:9110/mcp}
KEY=${KEY:-partner-demo-key-2026}
ACC='Accept: application/json, text/event-stream'
command -v curl >/dev/null || { echo 'curl is required'; exit 2; }
fail=0

call() { # name, tracking, correlationId, tenant, expected status text
  local out
  out=$(curl -s -i -X POST "$GW" -H 'Content-Type: application/json' -H "$ACC" -d \
   "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"tools/call\",\"params\":{\"name\":\"track_shipment\",\"arguments\":{\"tracking_number\":\"$2\"},\"_meta\":{\"correlationId\":\"$3\",\"tenant\":\"$4\"}}}")
  echo "== $1"; echo "$out" | grep -iE '^(X-|data:)' | cut -c1-240
  if echo "$out" | grep -q "$5" && echo "$out" | grep -qi "X-Correlation-Id: $3"; then echo "PASS"; else echo "FAIL"; fail=1; fi
  echo
}

call "TRK1001, big tenant (limit 1000)" TRK1001 corr-123 acme-logistics 'IN_TRANSIT'
call "TRK1002, small tenant (limit 100)" TRK1002 corr-456 small-shop 'DELIVERED'
call "Unknown shipment"                  TRK9999 corr-789 small-shop 'NOT_FOUND'

echo "== Backend without API key (expect 401)"
code=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$BE" -H 'Content-Type: application/json' -H "$ACC" -d '{"jsonrpc":"2.0","id":1,"method":"tools/list"}')
echo "HTTP $code"; [ "$code" = 401 ] && echo PASS || { echo FAIL; fail=1; }
echo
echo "== Backend with API key, custom headers and _meta (response headers are shown)"
out=$(curl -s -i -X POST "$BE" -H 'Content-Type: application/json' -H "$ACC" -H "Authorization: Bearer $KEY" -d \
 '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"get_shipment_status","arguments":{"tracking_number":"TRK1001"},"_meta":{"correlationId":"direct-1","tenant":"acme-logistics","source":"curl"}}}')
echo "$out" | grep -iE '^(HTTP|X-)'
if echo "$out" | grep -q '^HTTP/[0-9.]* 200' && echo "$out" | grep -qi 'X-Request-Id: bk-direct-1' && echo "$out" | grep -qi 'X-RateLimit-Limit: 1000'; then echo PASS; else echo FAIL; fail=1; fi
echo
if [ "$fail" = 0 ]; then echo "All scenarios passed."; else echo "Some scenarios FAILED."; fi
exit $fail
