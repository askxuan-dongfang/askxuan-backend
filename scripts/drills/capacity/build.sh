#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../../.."
: "${CAPACITY_BUILD_DIR:?set to an absolute scratch directory}"
mkdir -p "$CAPACITY_BUILD_DIR/bin"
case "$(docker info --format '{{.Architecture}}')" in
  aarch64|arm64) arch=arm64 ;;
  x86_64|amd64) arch=amd64 ;;
  *) echo "Unsupported Docker architecture" >&2; exit 1 ;;
esac
for service in platform/gateway platform/auth content/master content/booking operation/marketing commerce/diy; do
  name=${service##*/}
  GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -trimpath -o "$CAPACITY_BUILD_DIR/bin/$name-service" "./services/$service-service"
done
(cd services/content/quiet-service && GOWORK=off GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -trimpath -o "$CAPACITY_BUILD_DIR/bin/quiet-service" .)
GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "$CAPACITY_BUILD_DIR/bin/load-linux" scripts/drills/capacity/load.go
