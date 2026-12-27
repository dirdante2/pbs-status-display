#!/bin/sh
# Installer and updater for pbsdisplay on a Proxmox Backup Server (amd64, run as root).
#
#   curl -fsSL https://github.com/dirdante2/pbs-status-display/releases/latest/download/install.sh | sh
#   curl -fsSL .../install.sh | sh -s -- --local     new installation: web page on this host only (SSH tunnel)
#
# Next to an unpacked release (or in the package of deploy/deploy.sh) it installs the binary beside it,
# otherwise it downloads the release and verifies its checksum. An existing config.json is kept. If the new
# version does not keep running, the previous one is restored.
#
# Used by the web page: --from-app --version X.Y.Z (progress goes to update.json), --auto if nobody clicked.
set -eu

REPO=https://github.com/dirdante2/pbs-status-display/releases
PKG=pbsdisplay-linux-amd64.tar.gz
# The variables are for tests only.
D=${PBSDISPLAY_DIR:-/opt/pbsdisplay}
UNIT=${PBSDISPLAY_UNITS:-/etc/systemd/system}/pbsdisplay.service
STABLE=${PBSDISPLAY_STABLE:-12}

only_local=0 app=0 auto=false version='' tmp='' swapped=0 fresh=0 finished=0 old=''

say() { echo "$*"; }

# Progress for the web page. The values are plain words, numbers and versions, no quoting needed.
note() {
    test $app = 1 || return 0
    printf '{"Version":"%s","From":"%s","Step":"%s","Error":"%s","Time":%s,"Auto":%s}\n' "$version" "$old" "$1" "${2:-}" "$(date +%s)" "$auto" > "$D/update.json.neu"
    chmod 0600 "$D/update.json.neu"
    mv "$D/update.json.neu" "$D/update.json"
}

error=internal
die() { error=$1; shift; echo "Error: $*" >&2; exit 1; }

fetch() {
    if command -v curl >/dev/null; then curl -fsSL --connect-timeout 20 --max-time 300 -o "$2" "$1"; else wget -q -T 60 -O "$2" "$1"; fi || die download "download failed: $1"
}

rollback() {
    echo "Restoring the previous version" >&2
    mv "$D/pbsdisplay.alt" "$D/pbsdisplay" &&
        cp -p "$D/config.json.alt" "$D/config.json" &&
        cp -p "$tmp/VERSION.alt" "$D/VERSION" &&
        cp -p "$tmp/unit.alt" "$UNIT" &&
        systemctl daemon-reload &&
        systemctl restart pbsdisplay
}

finish() {
    code=$?
    trap - EXIT
    set +e
    if test $finished = 0; then
        if test $swapped = 1 && test $fresh = 0; then
            if rollback; then note rolled_back "$error"; else note failed "$error"; fi
        else
            note failed "$error"
        fi
        test $code != 0 || code=1
    fi
    test -z "$tmp" || rm -rf "${tmp:?}"
    exit $code
}

# The service counts as running when it keeps the same process for $STABLE seconds.
stable() {
    sleep 2
    pid=$(systemctl show -p MainPID --value pbsdisplay)
    test "${pid:-0}" != 0 || return 1
    i=0
    while test $i -lt "$STABLE"; do
        systemctl is-active -q pbsdisplay || return 1
        test "$(systemctl show -p MainPID --value pbsdisplay)" = "$pid" || return 1
        sleep 1
        i=$((i + 1))
    done
}

main() {
    while test $# -gt 0; do
        case "$1" in
            --local) only_local=1 ;;
            --lan) ;; # default since 0.5.0
            --from-app) app=1 ;;
            --auto) auto=true ;;
            --version) shift; version=${1:-} ;;
            *) echo "Error: unknown option: $1" >&2; exit 1 ;;
        esac
        shift
    done
    case "$version" in *[!0-9.]*) echo "Error: invalid version" >&2; exit 1 ;; esac
    old=$(cat "$D/VERSION" 2>/dev/null || true)
    trap finish EXIT
    trap 'exit 143' TERM INT HUP
    test "$(id -u)" = 0 || die root "please run as root"
    test "$(uname -m)" = x86_64 || die arch "only amd64 is supported"
    command -v systemctl >/dev/null || die systemd "systemd is required"

    tmp=$(mktemp -d)
    if test -f "$0" && test -f "$(dirname "$0")/pbsdisplay" && test -f "$(dirname "$0")/pbsdisplay.service"; then
        src=$(cd "$(dirname "$0")" && pwd)
    else
        url=${PBSDISPLAY_URL:-$REPO/latest/download}
        test -z "$version" || url=${PBSDISPLAY_URL:-$REPO/download/v$version}
        note download
        say "Downloading ${version:-latest release} ..."
        fetch "$url/$PKG" "$tmp/$PKG"
        fetch "$url/SHA256SUMS" "$tmp/SHA256SUMS"
        (cd "$tmp" && grep " $PKG\$" SHA256SUMS | sha256sum -c --quiet -) || die checksum "checksum mismatch"
        tar -C "$tmp" -xzf "$tmp/$PKG" || die package "cannot unpack"
        src=$tmp/pbsdisplay
    fi
    new=$(cat "$src/VERSION") || die package "VERSION is missing"
    test -z "$version" || test "$new" = "$version" || die package "package contains $new instead of $version"
    version=$new

    note install
    install -d -m 0750 "$D"
    if test -e "$D/config.json"; then
        say "Keeping $D/config.json"
        test $only_local = 0 || say "--local ignored: edit Listen in $D/config.json"
    else
        install -m 0640 "$src/config.json" "$D/config.json"
        # Exactly one MicroPython controller plugged in: use it, otherwise the virtual display.
        set -- /dev/serial/by-id/usb-MicroPython_*
        if test $# = 1 && test -e "$1"; then
            sed -i "s|\"Device\": \"virtuell\"|\"Device\": \"$1\"|" "$D/config.json"
            say "Display found: $1"
        else
            say "No display found, using the one on the web page (change in the settings)"
        fi
        test $only_local = 1 || sed -i 's|"Listen": "127.0.0.1:|"Listen": "0.0.0.0:|' "$D/config.json"
    fi

    install -m 0755 "$src/pbsdisplay" "$D/pbsdisplay.neu"
    if test -e "$D/pbsdisplay" && test -e "$UNIT"; then
        cp -p "$D/pbsdisplay" "$D/pbsdisplay.alt"
        cp -p "$D/config.json" "$D/config.json.alt"
        echo "${old:-unknown}" > "$tmp/VERSION.alt"
        cp -p "$UNIT" "$tmp/unit.alt"
    else
        fresh=1
    fi
    sync
    swapped=1
    mv "$D/pbsdisplay.neu" "$D/pbsdisplay"
    install -m 0644 "$src/VERSION" "$D/VERSION"
    install -m 0644 "$src/pbsdisplay.service" "$UNIT"
    note check
    systemctl daemon-reload
    systemctl enable -q pbsdisplay
    systemctl restart pbsdisplay || die start "service did not start"
    say "Checking the service ..."
    stable || { journalctl -u pbsdisplay -n 20 --no-pager >&2 || true; die start "service did not keep running"; }
    finished=1
    note ok

    listen=$(sed -n 's/.*"Listen": *"\([^"]*\)".*/\1/p' "$D/config.json")
    # address of the default route; a host may have several
    host=$(ip -4 route get 1.1.1.1 2>/dev/null | sed -n 's/.* src \([0-9.]*\).*/\1/p' | head -n 1)
    test -n "$host" || host=$(hostname -I | cut -d' ' -f1)
    say "pbsdisplay $version is running"
    case "$listen" in
        127.0.0.1:*|localhost:*)
            say "Web page (this host only): http://$listen"
            say "From your PC: ssh -N -L 8787:$listen root@$host, then open http://127.0.0.1:8787" ;;
        *) say "Web page: http://$host:${listen##*:}" ;;
    esac
    test -e "$D/auth.json" || say "Open it now and choose a password. Whoever opens it first sets it."
}
main "$@"
