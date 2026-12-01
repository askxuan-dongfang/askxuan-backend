#!/usr/bin/env bash
# Stop exactly one node in the disposable compose project during mixed traffic.
set -euo pipefail
cd "$(dirname "$0")"
: "${CAPACITY_BUILD_DIR:?build directory required}"
users=${1:-10000}
out=$(mktemp -d "$CAPACITY_BUILD_DIR/mixed-$users.XXXXXX")
compose=(docker compose -p askxuan-capacity -f compose.yaml)
"${compose[@]}" start blue green amber >/dev/null
restore() { "${compose[@]}" start blue >/dev/null; }
trap restore EXIT
"${compose[@]}" run --rm --no-deps driver -users "$users" -http-connections "${CAPACITY_HTTP_CONNECTIONS:-0}" -ramp "${CAPACITY_RAMP:-60s}" -hold "${CAPACITY_HOLD:-180s}" -write-spread "${CAPACITY_WRITE_SPREAD:-40s}" -ring-probes="${CAPACITY_RING_PROBES:-false}" -wait-for-calls="${CAPACITY_CALL_WAIT:-true}" -out "/results/${out##*/}" -fault &
pid=$!
echo "Run directory: $out"
while [[ ! -e "$out/cut-request" ]]; do
  if ! kill -0 "$pid" 2>/dev/null; then wait "$pid"; exit 1; fi
  sleep 1
done
"${compose[@]}" kill -s SIGKILL blue >/dev/null
date -u +%FT%TZ > "$out/cut-done"
result=0
wait "$pid" || result=$?
python3 verify.py "$out" || result=1
exit "$result"
