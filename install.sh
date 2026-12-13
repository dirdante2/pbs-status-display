#!/bin/sh
# Installation nach /opt/pbsdisplay.
set -eu
cd "$(dirname "$0")"
test "$(id -u)" = 0 || { echo "Bitte als root starten"; exit 1; }
test "$(uname -m)" = x86_64 || { echo "Paket nur für amd64"; exit 1; }
D=/opt/pbsdisplay
install -d -m 0750 $D
if ! test -e $D/config.json; then
    install -m 0640 config.json $D/config.json
fi
install -m 0755 dist/pbsdisplay $D/pbsdisplay
test -e VERSION && install -m 0644 VERSION $D/VERSION
install -m 0644 pbsdisplay.service /etc/systemd/system/pbsdisplay.service
systemctl daemon-reload
echo "Konfiguration prüfen ($D/config.json), dann systemctl enable --now pbsdisplay"
