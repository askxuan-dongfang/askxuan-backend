#!/usr/bin/env bash
# Generate the two inputs accepted by scripts/ops/refresh-quiet-proxy.sh.
set -euo pipefail
cd "$(dirname "$0")"
out=${1:?choose a new absolute output directory}
case "$out" in /*) ;; *) echo "Use an absolute path" >&2; exit 1 ;; esac
mkdir "$out"
cp diy-stock-retry.conf "$out/diy-stock-retry.conf"
cat upstreams.conf > "$out/quiet-limits.conf"
sed 's/zone=quiet_global:1m rate=30r\/s/zone=quiet_global:1m rate=1000r\/s/' ../quiet-limits.conf >> "$out/quiet-limits.conf"
sed -e 's@http://127.0.0.1:18196@http://askxuan_parks@g' \
    -e 's/limit_conn quiet_total 400;/limit_conn quiet_total 10000;/' \
    -e 's/zone=quiet_global burst=60/zone=quiet_global burst=1000/g' \
    ../quiet-locations.conf > "$out/quiet-locations.conf"
