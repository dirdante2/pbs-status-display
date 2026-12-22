#!/bin/sh
# Copies the firmware to an RP2040 Zero that already runs MicroPython. Needs mpremote (pipx install mpremote).
# Stop the host service first if it uses this controller: systemctl stop pbsdisplay
set -eu
cd "$(dirname "$0")"
command -v mpremote >/dev/null || { echo "mpremote missing: pipx install mpremote" >&2; exit 1; }
mpremote fs cp ui.py :ui.py
mpremote fs cp main.py :main.py
mpremote reset
echo "Firmware installed"
