#!/bin/sh
# Installer and updater for pbsdisplay on a Proxmox Backup Server (amd64, run as root).
#
#   curl -fsSL https://github.com/dirdante2/pbs-status-display/releases/latest/download/install.sh | sh
#   curl -fsSL .../install.sh | sh -s -- --lan     new installation: web page reachable from the LAN (no login!)
#
# Next to an unpacked release (or in the package of deploy/deploy.sh) it installs the binary beside it,
# otherwise it downloads the latest release and verifies its checksum. An existing config.json is kept.
set -eu

URL=https://github.com/dirdante2/pbs-status-display/releases/latest/download
PKG=pbsdisplay-linux-amd64.tar.gz
D=/opt/pbsdisplay

die() { echo "Error: $*" >&2; exit 1; }
fetch() {
    if command -v curl >/dev/null; then curl -fsSL -o "$2" "$1"; else wget -qO "$2" "$1"; fi || die "download failed: $1"
}

main() {
    lan=0
    for a in "$@"; do
        case "$a" in
            --lan) lan=1 ;;
            *) die "unknown option: $a" ;;
        esac
    done
    test "$(id -u)" = 0 || die "please run as root"
    test "$(uname -m)" = x86_64 || die "only amd64 is supported"
    command -v systemctl >/dev/null || die "systemd is required"

    src=
    if test -f "$0" && test -f "$(dirname "$0")/pbsdisplay"; then
        src=$(cd "$(dirname "$0")" && pwd)
    else
        tmp=$(mktemp -d)
        trap 'rm -rf "${tmp:?}"' EXIT
        echo "Downloading latest release ..."
        fetch "$URL/$PKG" "$tmp/$PKG"
        fetch "$URL/SHA256SUMS" "$tmp/SHA256SUMS"
        (cd "$tmp" && grep " $PKG\$" SHA256SUMS | sha256sum -c --quiet -) || die "checksum mismatch"
        tar -C "$tmp" -xzf "$tmp/$PKG"
        src=$tmp/pbsdisplay
    fi

    install -d -m 0750 $D
    if test -e $D/config.json; then
        echo "Keeping $D/config.json"
        test $lan = 0 || echo "--lan ignored: edit Listen in $D/config.json"
    else
        install -m 0640 "$src/config.json" $D/config.json
        # Exactly one MicroPython controller plugged in: use it, otherwise the virtual display.
        set -- /dev/serial/by-id/usb-MicroPython_*
        if test $# = 1 && test -e "$1"; then
            sed -i "s|\"Device\": \"virtuell\"|\"Device\": \"$1\"|" $D/config.json
            echo "Controller found: $1"
        else
            echo "No single controller found, using the virtual display (change on the web page)"
        fi
        test $lan = 0 || sed -i 's|"Listen": "127.0.0.1:|"Listen": "0.0.0.0:|' $D/config.json
    fi
    install -m 0755 "$src/pbsdisplay" $D/pbsdisplay
    install -m 0644 "$src/VERSION" $D/VERSION
    install -m 0644 "$src/pbsdisplay.service" /etc/systemd/system/pbsdisplay.service
    systemctl daemon-reload
    systemctl enable -q pbsdisplay
    systemctl restart pbsdisplay
    sleep 2
    systemctl is-active -q pbsdisplay || { journalctl -u pbsdisplay -n 20 --no-pager >&2; die "service did not start"; }

    listen=$(sed -n 's/.*"Listen": *"\([^"]*\)".*/\1/p' $D/config.json)
    host=$(hostname -I | cut -d' ' -f1)
    echo "pbsdisplay $(cat $D/VERSION) is running"
    case "$listen" in
        127.0.0.1:*|localhost:*)
            echo "Web page (this host only): http://$listen"
            echo "From your PC: ssh -N -L 8787:$listen root@$host, then open http://127.0.0.1:8787" ;;
        *) echo "Web page: http://$host:${listen##*:}" ;;
    esac
    echo "New device? Test the hardware and install the firmware on the web page under /einrichten"
}
main "$@"
