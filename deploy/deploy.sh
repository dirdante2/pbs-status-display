#!/bin/sh
# Lokaler Build X.Y.Z.A und Ausrollen per SSH auf den PBS-Host.
# Ziel: HOST=<ssh-alias> in deploy/.env (nicht in Git) oder als Umgebungsvariable.
# A zählt je Deploy hoch (dist/build-nummer, nicht in Git); X.Y.Z steht in main.go.
set -eu
cd "$(dirname "$0")/.."
test -f deploy/.env && . ./deploy/.env
HOST=${HOST:?HOST fehlt: in deploy/.env setzen (HOST=ssh-alias)}
BASE=$(sed -n 's/^var version = "\(.*\)"$/\1/p' main.go)
N=$(( $(cat dist/build-nummer 2>/dev/null || echo 0) + 1 ))
V="$BASE.$N"
go test .
(cd firmware && python3 test_ui.py)
mkdir -p dist
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=$V" -o dist/pbsdisplay .
echo "$N" > dist/build-nummer
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
mkdir -p "$T/pbsdisplay/dist"
cp install.sh config.json pbsdisplay.service "$T/pbsdisplay/"
cp dist/pbsdisplay "$T/pbsdisplay/dist/"
echo "$V" > "$T/pbsdisplay/VERSION"
tar -C "$T" -czf "$T/p.tgz" pbsdisplay
scp -q "$T/p.tgz" "$HOST:/tmp/pbsdisplay-paket.tgz"
ssh "$HOST" 'set -e; d=$(mktemp -d); tar -C "$d" -xzf /tmp/pbsdisplay-paket.tgz; sh "$d/pbsdisplay/install.sh"; rm -rf "$d" /tmp/pbsdisplay-paket.tgz
systemctl enable -q pbsdisplay; systemctl restart pbsdisplay; systemctl is-active pbsdisplay'
echo "Ausgerollt: $V"
