#!/usr/bin/env bash
set -eu
for service in gateway booking marketing diy auth master; do
  /bin-capacity/"$service"-service -f /conf/"$service".yaml &
done
/bin-capacity/quiet-service &
wait -n
exit 1
