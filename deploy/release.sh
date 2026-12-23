#!/bin/sh
# Veröffentlicht den gepushten Stand als GitHub-Release vX.Y.Z (X.Y.Z aus service/main.go).
# Mit --dry-run nur bauen, die Dateien liegen dann in dist/release.
set -eu
cd "$(dirname "$0")/.."
V=$(sed -n 's/^var version = "\(.*\)"$/\1/p' service/main.go)
NOTES=$(awk -v h="## $V " 'index($0,h)==1{f=1;next} /^## /{f=0} f' CHANGELOG.md)
test -n "$NOTES" || { echo "CHANGELOG.md: Abschnitt „## $V – Datum“ fehlt" >&2; exit 1; }
awk '/^## /{f=($0=="## Unveröffentlicht")} f&&/^- /{exit 1}' CHANGELOG.md || { echo "CHANGELOG.md: Punkte unter „Unveröffentlicht“ zuerst in „## $V – Datum“ übernehmen" >&2; exit 1; }
if test "${1:-}" != --dry-run; then
    test -z "$(git status --porcelain)" || { echo "Arbeitsbaum nicht sauber" >&2; exit 1; }
    git fetch -q origin main
    test "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" || { echo "HEAD ist nicht der gepushte Stand von main" >&2; exit 1; }
    test -z "$(git ls-remote --tags origin "refs/tags/v$V")" || { echo "v$V gibt es schon" >&2; exit 1; }
fi
sh deploy/package.sh "$V"
R=$PWD/dist/release
rm -rf "${R:?}"
mkdir -p "$R"
cp dist/pbsdisplay-linux-amd64.tar.gz service/install.sh "$R/"
find firmware hardware/enclosure -name __pycache__ | grep . && { echo "__pycache__ zuerst entfernen" >&2; exit 1; }
(cd firmware && python3 -m zipfile -c "$R/firmware.zip" main.py ui.py demo_data.py flash.sh hardware-test)
for k in pc-bay panel-cutout; do (cd hardware/enclosure && python3 -m zipfile -c "$R/enclosure-$k.zip" $k); done
(cd "$R" && sha256sum * > "$PWD/../SHA256SUMS" && mv ../SHA256SUMS .)
if test "${1:-}" = --dry-run; then ls -l "$R"; exit; fi
gh release create "v$V" "$R"/* --target "$(git rev-parse HEAD)" --title "$V" --notes "$NOTES"
