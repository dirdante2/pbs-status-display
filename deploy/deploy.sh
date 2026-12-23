#!/bin/sh
# Lokaler Build X.Y.Z.A und Ausrollen per SSH auf den PBS-Host.
# Ziel: HOST=<ssh-alias> in deploy/.env (nicht in Git) oder als Umgebungsvariable.
# A zählt je Deploy hoch (dist/build-nummer, nicht in Git); X.Y.Z steht in service/main.go.
set -eu
cd "$(dirname "$0")/.."
ZIEL=${HOST:-}
test -f deploy/.env && . ./deploy/.env
HOST=${ZIEL:-${HOST:-}}
HOST=${HOST:?HOST fehlt: in deploy/.env setzen (HOST=ssh-alias)}
# Jede Änderung gehört in CHANGELOG.md: Ist die App anders als beim letzten Ausrollen, muss es die Liste auch sein.
CODE=$(find service firmware -type f ! -name '*_test.go' ! -name 'test_*.py' ! -name '*.pyc' | LC_ALL=C sort | xargs sha256sum | sha256sum | cut -c1-64)
LISTE=$(sha256sum < CHANGELOG.md | cut -c1-64)
if test -f dist/letzter-stand; then
    read -r CODE_ALT LISTE_ALT < dist/letzter-stand
    test "$CODE" = "$CODE_ALT" || test "$LISTE" != "$LISTE_ALT" || { echo "CHANGELOG.md: Eintrag für die Änderungen seit dem letzten Ausrollen fehlt" >&2; exit 1; }
fi
BASE=$(sed -n 's/^var version = "\(.*\)"$/\1/p' service/main.go)
N=$(( $(cat dist/build-nummer 2>/dev/null || echo 0) + 1 ))
V="$BASE.$N"
sh deploy/package.sh "$V"
echo "$N" > dist/build-nummer
scp -q dist/pbsdisplay-linux-amd64.tar.gz "$HOST:/tmp/pbsdisplay-paket.tgz"
ssh "$HOST" 'set -e; d=$(mktemp -d); tar -C "$d" -xzf /tmp/pbsdisplay-paket.tgz; sh "$d/pbsdisplay/install.sh"; rm -rf "${d:?}" /tmp/pbsdisplay-paket.tgz'
echo "Ausgerollt: $V"
echo "$CODE $LISTE" > dist/letzter-stand
