#!/bin/sh
# Baut Binärdatei und Installationspaket: deploy/package.sh VERSION → dist/pbsdisplay-linux-amd64.tar.gz
set -eu
cd "$(dirname "$0")/.."
V=${1:?Version fehlt}
O=$PWD/dist/pbsdisplay
mkdir -p dist
go vet ./...
GOOS=windows go build -o /dev/null ./service
! command -v node >/dev/null || for f in service/web/js/*.js; do node --check --input-type=module < "$f"; done
go test ./...
(cd firmware && PYTHONDONTWRITEBYTECODE=1 python3 test_ui.py)
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=$V" -o "$O" ./service
T=$(mktemp -d)
trap 'rm -rf "${T:?}"' EXIT
mkdir "$T/pbsdisplay"
cp "$O" service/install.sh service/config.json service/pbsdisplay.service LICENSE "$T/pbsdisplay/"
chmod 0755 "$T/pbsdisplay/install.sh"
echo "$V" > "$T/pbsdisplay/VERSION"
tar --owner=0 --group=0 -C "$T" -czf dist/pbsdisplay-linux-amd64.tar.gz pbsdisplay
