# Software

Two parts:

- **`pbsdisplay`** – Go service on the PBS host (Linux amd64, no dependencies besides system tools).
  Collects data, builds the screen pages, talks to the controller over USB-CDC and serves the web page.
- **Firmware** – MicroPython on the RP2040 Zero (`firmware/main.py`, `firmware/ui.py`).
  Draws the pages, handles button, LED, buzzer and alarm acknowledgement.

The menu logic exists twice with identical behaviour: `firmware/ui.py` on the controller and its Go port
`service/ui.go` for the virtual display. Both are covered by the same test cases (`firmware/test_ui.py`, `service/ui_test.go`).

## Operation

| Action | Effect |
|---|---|
| Short press, display off | wake up, show start page (alarms) |
| Short press | next main page, or next sub page inside a sub menu |
| Hold 1 s | open the page's sub menu; hold again to go back |
| 60 s without a press | display off (`IdleSeconds`) |

Layout 256 × 64: an 8 px header (title, `>` = has sub menu, page `x/n`, `!n` = number of alarms),
below three lines of 8 × 16 characters, 32 per line. A page with a single short word is drawn large (`OK`).
In a sub menu the header shows the main page as well, e.g. `3>2/4`.

LED: unacknowledged alarm = fast red blinking (150 ms); running backup = slow pulse (4 s, PWM); otherwise off.

## Alarm flow

1. A new alarm starts the buzzer, the blinking LED and the alarm page for `AlarmSeconds`.
2. Without interaction buzzer and display go off after that time; the LED keeps blinking, even if the cause
   has disappeared meanwhile.
3. First short press shows the alarm view (`2: Quittieren`) for another 60 s. It neither restarts nor stops the buzzer.
4. Second short press while the alarm view is visible acknowledges all current alarms and shows the start page.
5. New alarms reset the acknowledgement. Acknowledgements live in RAM and are lost on controller restart.

The web page lists active and unacknowledged alarms separately.

### Connection alarm "USB / Host"

If the controller receives no data for `OfflineSeconds` (host frozen, cable, service dead), it raises the
alarm and beeps until acknowledged twice or data returns. The first check starts 5 minutes after controller
start. On an orderly shutdown (systemd stop, reboot) the service sends `"bye"`, which also grants 5 minutes of grace.
A frozen host sends nothing and therefore triggers the alarm. The controller needs power for this, so use a
USB header that stays powered, or accept that the alarm only covers a running machine.

## Data collection

Every 2 s (once a minute when nobody looks, see power saving):

- `/proc` (CPU, RAM, uptime), hwmon (CPU, RAM-module and NIC temperatures), RAPL (CPU package power), network counters
- optional total power from a Shelly plug or power strip, Gen2 or later (local RPC `Switch.GetStatus`, every 5 s)

About once a minute:

- `proxmox-backup-manager datastore list` and `task list` (last 1000 tasks, window `TaskHours`)
- `zpool list`, `zpool status -jp --json-int` (ZFS ≥ 2.3, scrub/resilver progress and error counters)
- `smartctl -n standby` per configured disk (sleeping disks are not woken)

Continuously: `zpool iostat -Hpy 4 1` for read/write rate per pool.

Notes:

- RAM is an estimate: used memory minus the part of the ZFS ARC above `c_min`.
- RAPL measures only the CPU package, not the whole server; use a Shelly plug for that.
- Every finished backup or verify task with a status other than OK counts as failed, warnings included.
- Datastore usage comes from `statfs` on the datastore path. If the pool is missing, this measures the
  filesystem below instead. Missing pools are only detected through the `Pools` list.
- Missing values and hanging commands are shown as such but are not a reliable failure detection.

**Power saving** (`idle.go`): if the display is off and no web request came in for 15 s, measurements,
`zpool iostat` and the Shelly poll drop to once a minute. Measured on a Celeron G6900: 0.38 s CPU per minute idle,
0.71 s active.

## Configuration

`/opt/pbsdisplay/config.json`. Most fields can be edited on the web page `/einstellungen` or `/alarme`;
saving writes the file atomically and applies immediately, no restart needed.

| Field | Default | Meaning |
|---|---|---|
| `Device` | `virtuell` | `virtuell` = display only on the web page; otherwise `/dev/serial/by-id/…` (preferred) or `/dev/ttyACM…` |
| `Listen` | `127.0.0.1:8787` | web address; file only |
| `Interface` | empty | network interface whose IPv4 address is shown; empty = default IPv4 route |
| `Shelly` | empty | base URL of a Shelly plug, e.g. `http://192.0.2.20`; empty = off |
| `ShellyChannel` | `0` | channel of the Shelly, counted from 0 (power strip: 0 to 3) |
| `Pools` | `[]` | expected ZFS pools; missing ones raise an alarm |
| `Disks` | auto | expected disks, `/dev/disk/by-id/…`; new internal disks (`ata-`, `nvme-`, `scsi-`) are added automatically |
| `Ignored` | `[]` | disks deselected on the web page; never re-added |
| `NICs` / `IgnoredNICs` | auto | same for physical network cards |
| `IdleSeconds` | 60 | display timeout |
| `AlarmSeconds` | 60 | alarm display and buzzer duration |
| `OfflineSeconds` | 20 | connection alarm after this time without data |
| `TaskHours` | 24 | time window for failed tasks |
| `CPUAlarmC` / `DiskAlarmC` / `RAMTempC` / `NICTempC` | 90 / 55 / 70 / 80 | temperature thresholds in °C |
| `FullPercent` / `PoolFullPercent` / `RootFullPercent` / `RAMPercent` | 90 / 90 / 90 / 95 | usage thresholds in % |

The service runs as root (RAPL, SMART, PBS commands) and needs `stty`, `proxmox-backup-manager`,
and if used `smartctl` and `zpool` in its PATH.

## Web pages

| Path | Content |
|---|---|
| `/` | virtual display with button, LED and buzzer; all screen pages; current settings |
| `/einstellungen` | settings form: device, timeouts, interface, Shelly, pools, NICs, disks |
| `/einrichten` | set up the controller: hardware test, firmware, versions |
| `/alarme` | all alarm types with trigger, current state and threshold |
| `/status`, `/display`, `/config` | JSON for the pages above |
| `/shelly?url=` | channels of a Shelly with name and power, for the settings form (read only) |
| `POST /key` | button on the web page (`down` / `up`), virtual display or controller with firmware 1.1.0 or later |

There is no login. Keep `Listen` on localhost and tunnel if needed:

```sh
ssh -N -L 8787:127.0.0.1:8787 root@<pbs-host>
```

## USB protocol

USB-CDC, 115200 baud raw, one JSON line per direction, every 2 s.

Host → controller (max. 8000 bytes; if larger, trailing sub pages and then trailing main pages are dropped):

```json
[
  [["ALARME", "OK", "", "", []],
   ["SPEICHER", "2 Stores, max 61.3%", "ZFS 1 Pools ok", "", [["STORE backup", "61.3% belegt", "4.21 TiB frei", ""]]]],
  ["Backup vm/101 14.12 00:37:36"],
  60, 60, 20, 1
]
```

Fields: pages `[title, line1, line2, line3, [sub pages]]`, active alarms, `IdleSeconds`, `AlarmSeconds`,
`OfflineSeconds`, backup running (1/0). Texts are ASCII.

Controller → host:

```json
{"display": true, "buzzer": false, "blink": true, "confirm": false, "page": 0, "sub": -1, "pending": ["Backup vm/101 14.12 00:37:36"]}
```

The answer also contains `"version"`, the firmware version. After connecting, the service first sends only `"?"`, which
the firmware answers with its state. The hardware test never reads USB, so it must not receive full packets; the service
recognises it by its page messages and only listens. Firmware before 1.0.0 does not answer `"?"` and gets packets after 12 s.

From firmware 1.1.0 the answer also contains `"remote": true` and `"lines"` (text on the OLED, `null` = off). The service
sends `"short"` or `"long"` for the button on the web page and polls with `"?"` every 0.4 s while the page is open.

Without an answer within 2.5 s the service reconnects. On SIGTERM it sends `"bye"`.

## Installation

On the PBS as root:

```sh
curl -fsSL https://github.com/dirdante2/pbs-status-display/releases/latest/download/install.sh | sh
```

The installer downloads the latest release, verifies its SHA-256 checksum, installs to `/opt/pbsdisplay`, enables the
systemd unit and starts it. If exactly one MicroPython controller is plugged in, a new installation uses it, otherwise
the virtual display. Run the same command again to update; an existing `config.json` is kept.

- No curl: `wget -qO- <same URL> | sh`
- Web page reachable from the LAN (no login!): append `-s -- --lan` to `sh`. Only for a new installation, later edit `Listen`.
- Without internet on the host: copy `pbsdisplay-linux-amd64.tar.gz` from the release there, unpack it and run `sh pbsdisplay/install.sh`.
- Log: `journalctl -u pbsdisplay -f`

Uninstall:

```sh
systemctl disable --now pbsdisplay
rm /etc/systemd/system/pbsdisplay.service
rm -r /opt/pbsdisplay
```

### Building it yourself

Go ≥ 1.19, no cgo, Linux workstation:

```sh
sh deploy/package.sh 0.2.0-local     # tests, then dist/pbsdisplay-linux-amd64.tar.gz
```

`deploy/deploy.sh` builds `X.Y.Z.A`, copies the package to the host via SSH and installs it. Target host in
`deploy/.env` (`HOST=<ssh alias>`, not in Git). `deploy/release.sh` publishes the pushed state as a GitHub release.

## Versions

App and firmware have separate versions. The app version (`service/main.go`) belongs to the service, the firmware version
(`VERSION` in `firmware/main.py`) is reported by the controller itself. Both appear on the web page only. Raise the firmware version whenever `main.py` or `ui.py` changes, the setup page compares it with the
firmware built into the service.

## Firmware

The easy way is the web page `/einrichten`: it installs the hardware test or the firmware on a controller that already runs
MicroPython. The files are built into the service. It stops the running program over USB, transfers the files, checks their
SHA-256 on the board, restarts it and waits for the new program to answer. An unknown `main.py` is never overwritten.

By hand from a PC:

For a new board, run the [standalone hardware test](../firmware/hardware-test/README.md) after installing MicroPython. Hold the external button for two seconds to exit the repeating test before copying the production files.

1. Install MicroPython for the RP2040 Zero (hold BOOTSEL while plugging in, copy the `.uf2`).
2. Stop the service on the host first, the controller uses USB-CDC exclusively.
3. Copy `ui.py` first, then `main.py`:

```sh
sh firmware/flash.sh
```

The script needs [mpremote](https://docs.micropython.org/en/latest/reference/mpremote.html) (`pipx install mpremote`).
On Windows run the same steps by hand:

```sh
mpremote fs cp firmware/ui.py :ui.py
mpremote fs cp firmware/main.py :main.py
mpremote reset
```

For a first test, leave the buzzer disconnected. Check the SH1122 init sequence in `main.py` against your
module. Pins: SPI0 SCK GP6, MOSI GP7, CS GP5, DC GP4, RST GP3, button GP2 (to GND, internal pull-up),
buzzer GP1, LED GP0 (PWM), see [wiring](wiring.md).

### Standalone demo on the OLED

For simulated values on the RP2040, copy firmware/demo_data.py and firmware/ui.py to the board. In a separate copy of firmware/main.py set DEMO = True and upload that copy as main.py. Reset the controller. The six demo menus refresh every two seconds. A simulated backup runs for 60 seconds followed by 30 seconds idle. The display sleeps after 60 seconds without a button press.

Demo mode ignores live PBS data and disables the host-loss alarm. Before connecting to a real PBS host, upload the original firmware/main.py with DEMO = False using the steps above and reset. The unused demo_data.py has no effect in normal operation.

## Tests

```sh
go test ./...
python3 firmware/test_ui.py
```

Before relying on it, compare the values with the PBS web interface. To test the connection alarm, stop the
service while the controller stays powered, wait for the alarm, check the LED after 60 s, press twice,
start the service again and check reconnection. Do not pull real disks for testing.

## Demo mode

`-demo` uses made-up data (two datastores, a pool with a running scrub, three disks, a bond of two NICs,
a Shelly plug) and the virtual display. After one minute a backup fails to show the alarm flow.
Settings changes stay in memory and are not written to the file.
