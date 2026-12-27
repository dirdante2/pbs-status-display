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

LED: unacknowledged alarm = fast red blinking (150 ms); running backup = slow pulse (4 s, PWM); first minute after power-on = steady; `"blink"` = slow blinking (500 ms); otherwise off.

## Alarm flow

0. After power-on the display and the red button light stay on for 1 minute, the buzzer beeps short, short, long.
1. A new alarm starts the buzzer, the blinking LED and the alarm page for `AlarmSeconds`.
2. Without interaction buzzer and display go off after that time; the LED keeps blinking, even if the cause
   has disappeared meanwhile.
3. First short press shows the alarm view (`2: Quittieren`) for another 60 s. It neither restarts nor stops the buzzer.
4. Second short press while the alarm view is visible acknowledges all current alarms and shows the start page.
5. New alarms reset the acknowledgement. Acknowledgements live in RAM and are lost on controller restart.

The web page lists active and unacknowledged alarms and can acknowledge them as well.

Consequences of a worse alarm are not reported separately: failed backups or verifications of a missing datastore, a full
pool that is dead, error counters of a degraded pool (unless data is damaged). Disk, pool and datastore alarms stay side by side.

There are no alarms during the first 60 seconds after the service starts, so that network, disks and datastores can come up. The
display gets its first pages after that. A network card without link raises an alarm after 30 seconds.

### Connection alarm "USB / Host"

If the controller receives no data for `OfflineSeconds` (host frozen, cable, service dead), it raises the
alarm and beeps until acknowledged (two presses) or data returns, at most 10 minutes; the LED keeps blinking. The display goes off after `AlarmSeconds`. The first check starts 5 minutes after controller
start. On an orderly end (shutdown, reboot, service stop) the service sends `"off"` (firmware 1.5.0 or later): no alarm until
data returns, the display shows `PBS OFFLINE` / `Keine Verbindung` for `IdleSeconds` and again on a press. The controller
remembers this in flash, so a short loss of USB power does not matter. Older firmware only gets 5 minutes of grace (`"bye"`).
While the connection is lost, only this alarm is shown; other unacknowledged alarms return with the data if their cause persists.
A frozen host sends nothing and therefore triggers the alarm. The controller needs power for this, so use a
USB header that stays powered, or accept that the alarm only covers a running machine.

## Data collection

Every 2 s (once a minute when nobody looks, see power saving):

- `/proc` (CPU, RAM, uptime), hwmon (CPU, RAM-module and NIC temperatures), RAPL (CPU package power), network counters
- optional total power from a Shelly plug or power strip, Gen2 or later (local RPC `Switch.GetStatus`, every 5 s)

About once a minute:

- `proxmox-backup-manager datastore list` and `task list` (last 1000 tasks, window `TaskHours`)
- `zpool list`, `zpool status -jp --json-int` (ZFS ≥ 2.3, scrub/resilver progress and error counters)
- `/proc/mdstat` (rebuild, resync or check of a software RAID)
- `smartctl -n standby` per configured disk (sleeping disks are not woken)

Continuously: `zpool iostat -Hpy 4 1` for read/write rate per pool.

Notes:

- RAM is an estimate: used memory minus the part of the ZFS ARC above `c_min`.
- RAPL measures only the CPU package, not the whole server; use a Shelly plug for that.
- Every finished backup or verify task with a status other than OK counts as failed, warnings included.
- Running activities on the start page come from the task list, ZFS and `/proc/mdstat`, so they lag up to a minute. Open
  consoles do not count.
- Datastore usage comes from `statfs` on the datastore path. A datastore counts as failed if its ZFS pool is
  `SUSPENDED`, `FAULTED` or `UNAVAIL`, its `.chunks` folder is missing (not mounted) or access takes over 5 s. On a
  `DEGRADED` pool it is still OK. Datastores in PBS maintenance mode `offline` are not checked.
- Missing values and hanging commands are shown as such but are not a reliable failure detection.

**Power saving** (`idle.go`): if the display is off and no web request came in for 15 s, measurements,
`zpool iostat` and the Shelly poll drop to once a minute. Measured on a Celeron G6900: 0.38 s CPU per minute idle,
0.71 s active.

## Configuration

`/opt/pbsdisplay/config.json`. Most fields can be edited on the web page;
saving writes the file atomically and applies immediately, no restart needed.

| Field | Default | Meaning |
|---|---|---|
| `Device` | `virtuell` | `virtuell` = display only on the web page; otherwise `/dev/serial/by-id/…` (preferred) or `/dev/ttyACM…` |
| `Listen` | `127.0.0.1:8787` | web address; file only. New installations: `0.0.0.0:8787`, with `--local`: `127.0.0.1:8787` |
| `Language` | `de` | `de` or `en`, for web page, alarms and OLED |
| `Order` / `Hidden` | `[]` | page IDs in display order / hidden pages, e.g. `speicher/store:backup` |
| `Interface` | empty | network interface whose IPv4 address is shown; empty = default IPv4 route |
| `Shelly` | empty | base URL of a Shelly plug, e.g. `http://192.0.2.20`; empty = off |
| `ShellyChannel` | `0` | channel of the Shelly, counted from 0 (power strip: 0 to 3) |
| `Pools` | `[]` | expected ZFS pools; missing ones raise an alarm |
| `Disks` | auto | expected disks, `/dev/disk/by-id/…`; new internal disks (`ata-`, `nvme-`, `scsi-`) are added automatically |
| `Ignored` | `[]` | disks deselected on the web page; never re-added |
| `NICs` / `IgnoredNICs` | auto | same for physical network cards |
| `Average` | `false` | `true`: CPU load, clock, power, network and pool rates as an average over 10 s instead of live values |
| `AutoUpdate` | `false` | `true`: install a new app version right after the daily check |
| `AutoFirmware` | `false` | `true`: after an automatic update, also update the display firmware |
| `IdleSeconds` | 60 | display timeout |
| `AlarmSeconds` | 60 | alarm display and buzzer duration |
| `OfflineSeconds` | 20 | connection alarm after this time without data |
| `TaskHours` | 24 | time window for failed tasks |
| `ServerName` / `ServerAddress` / `DisplayURL` | empty | own details for webhook messages; empty = not sent |
| `Webhooks` | `[]` | receivers, see [Webhooks](#webhooks); contains tokens |
| `CPUAlarmC` / `DiskAlarmC` / `RAMTempC` / `NICTempC` | 90 / 55 / 70 / 80 | temperature thresholds in °C |
| `FullPercent` / `PoolFullPercent` / `RootFullPercent` / `RAMPercent` | 90 / 90 / 90 / 95 | usage thresholds in % |

Version 0.3.0 and older reject the fields added in 0.5.0. For a manual downgrade restore `config.json.alt`.

The service runs as root (RAPL, SMART, PBS commands) and needs `stty`, `proxmox-backup-manager`,
and if used `smartctl` and `zpool` in its PATH.

## Web page

Static files in `service/web/` (HTML, CSS, ES modules, no build step, nothing loaded from outside), embedded in the binary.
Texts are in `web/i18n/de.json` and `en.json`. The service sends messages as codes, only OLED and alarm texts are translated in
Go (`lang.go`).

| Address | Content |
|---|---|
| `/#/` | state, alarms with acknowledgement, values, live display with button, LED and buzzer |
| `/#/pages`, `/#/pages/edit` | all display pages / order and visibility |
| `/#/alarms`, `/#/alarms/edit` | alarm types with state / thresholds |
| `/#/settings/…` | appearance and language, monitoring, power metering, display device, server details, webhooks, access, update |

The old addresses `/einstellungen`, `/einrichten` and `/alarme` redirect.

All data is under `/api/`. Without a session only `session`, `setup` and `login` answer, everything else returns 401. Every POST
needs JSON and the page's own origin.

### Password

Chosen on first opening (only through an IP address, `localhost` or the host's own name). `auth.json` next to the config holds
a PBKDF2-SHA256 hash and the key for signed cookies (30 days, survives a restart). Changing the password signs out all other
devices. After failed attempts there is a short, growing delay. Forgotten:

```sh
/opt/pbsdisplay/pbsdisplay -reset-password
```

Works without a restart; the next visitor chooses a new password.

### Webhooks

Up to 10 receivers, each with its own events, message and data. Events: new alarm, alarm resolved, backup or verification
completed, new app version, service started, and a status report on a schedule (weekdays or days of the month, local time; if
the server is off then, one report follows after the next start). All messages are sent as HTTP POST.

The message is one text field with placeholders such as `{{message}}`:

| Message | Sent as | Ticked data |
|---|---|---|
| Free text | text; with a secret as `{"version":1,"id":…,"type":…,"data":{"text":…}}` | added as lines below |
| Starts with `{` | JSON object, checked when saving | added as further keys, own keys win |

`urgency` is `info`, `notice`, `warning` or `error`; `type` is `alarm`, `resolved`, `job`, `update`, `start`, `schedule` or `test`. An optional token
is sent as `X-Webhook-Token` and `Authorization: Bearer`. The web page never shows it again.
With a secret every message is signed: `X-Webhook-Signature` = HMAC-SHA256 (hex) over `v1\n<timestamp>\n<event id>\n<event>\n<test 0 or 1>\n<body>`,
the parts are sent as `X-Webhook-Timestamp`, `-Event-Id`, `-Event`, `-Test` and `-Version: 1`. Repeats keep the event id.

Placeholders, identical to the keys of added data (`<name>`: letters and digits, everything else becomes `_`):

| Group | Keys |
|---|---|
| Message | `title` `message` `urgency` `type` `time` `alarm` `target`, `details` = all ticked data as lines, then they are not added again |
| Server details | `server_name` `server_address` `display_url` |
| System | `system_hostname` `system_version` `system_uptime` `system_cpu` (%) `system_temp` (°C) `system_power` (W) `system_ram` (%) `system_ram_used_gib` `system_ram_total_gib` |
| Storage | `root_pct` `root_free_gib` `store_<name>_state` `store_<name>_pct` `store_<name>_free_gib` `pool_<name>_state` `pool_<name>_pct` |
| Disks | `disk_<name>_state` `disk_<name>_temp` (°C) |
| Backups | `backup_running` `backup_ok` `backup_failed` `backup_active` |
| Network | `network_interface` `network_ip` `network_in` `network_out` (MB/s) `nic_<name>_link` `nic_<name>_speed` |
| Power | `power_watt` `power_kwh` `power_volt` |

- `store_<name>_state` is `OK`, `MISSING` (failed or not mounted) or `OFFLINE` (disabled in PBS); `pool_<name>_state` is the
  state from `zpool list`.
- Values that are missing are left out: the field in JSON, the line in free text.
- In JSON, placeholders belong inside strings and always stay strings. Added data keeps numbers as numbers.
- *Resolved* is sent after 2 minutes without the cause. Values that cannot be read do not count as resolved. Failed backups
  never send *resolved*.
- Failed deliveries are repeated for 24 hours (10 s, 1 min, 5 min, then every 15 min), in order, at most 100 waiting. HTTP 400, 413,
  415 and 422 discard the message.
- `webhook.json` next to the config keeps what was already reported, so a restart sends nothing twice.
- A server that is down or frozen cannot send anything. That case is covered by the display's own alarm.

### Update

1. The service checks GitHub at every start and once a day, the button checks immediately. Nothing about the server is sent. A new version shows
   up in the side bar with its changes on the update page; it is installed on click, or right after the check if
   *Update the app automatically* (`AutoUpdate`, off by default) is on. A version that was rolled back is never installed
   automatically again, a failed one after 12 hours at the earliest. The page also lists the changes of
   the running and earlier versions (`CHANGELOG.md`, embedded).
2. *Update* starts the embedded `install.sh` as its own systemd unit `pbsdisplay-update`, so it survives the restart.
3. The installer downloads exactly this version, verifies SHA-256, saves the old version, replaces it and restarts the service.
4. Not stable for 12 s → back to the previous version. Progress is in `update.json`, the log in `journalctl -u pbsdisplay-update`.
5. Afterwards the new version updates the display firmware once, if a connected display reports an older one.
   After an automatic update only if *Also update the display* (`AutoFirmware`, off by default) is on.

After an installation by command or `deploy.sh`, the firmware is not touched; the page offers a button.

### Tunnel

```sh
ssh -N -L 8787:127.0.0.1:8787 root@<pbs-host>
```

## USB protocol

USB-CDC, 115200 baud raw, one JSON line per direction, every 2 s.

Host → controller (max. 8000 bytes; if larger, failed-task and alarm sub pages are dropped first, then trailing pages):

```json
[
  [["ALARME", "OK", "", "", []],
   ["SPEICHER", "2 Stores, max 61.3%", "ZFS 1 Pools ok", "", [["STORE backup", "61.3% belegt", "4.21 TiB frei", ""]]]],
  ["Backup vm/101 14.12 00:37:36"],
  60, 60, 20, 1, "de", "bs"
]
```

Fields: pages `[title, line1, line2, line3, [sub pages]]`, active alarms, `IdleSeconds`, `AlarmSeconds`,
`OfflineSeconds`, backup running (1/0), language (firmware 1.2.0 or later, older ones ignore it), running jobs for the header icons (`b` backup, `v` verify,
`s` sync; firmware 1.3.0 or later). Texts are ASCII.

Controller → host:

```json
{"display": true, "buzzer": false, "blink": true, "confirm": false, "page": 0, "sub": -1, "pending": ["Backup vm/101 14.12 00:37:36"]}
```

The answer also contains `"version"`, the firmware version. After connecting, the service first sends only `"?"`, which
the firmware answers with its state. The hardware test never reads USB, so it must not receive full packets; the service
recognises it by its page messages and only listens. Firmware before 1.0.0 does not answer `"?"` and gets packets after 12 s.

From firmware 1.1.0 the answer also contains `"remote": true` and `"lines"` (text on the OLED, `null` = off; characters 1–4 in the
header are the icons backup, verify, sync, alarm). The service
sends `"short"` or `"long"` for the button on the web page, `"blink"` (firmware 1.4.0 or later) to blink the button for 10 s, and polls with `"?"` every 0.4 s while the page is open.

Without an answer within 2.5 s the service reconnects. On SIGTERM it sends `"bye"` and `"off"`, after that nothing more.

## Installation

On the PBS as root:

```sh
curl -fsSL https://github.com/dirdante2/pbs-status-display/releases/latest/download/install.sh | sh
```

The installer downloads the latest release, verifies its SHA-256 checksum, installs to `/opt/pbsdisplay`, enables the
systemd unit and starts it. If exactly one MicroPython controller is plugged in, a new installation uses it, otherwise
the virtual display. Running the command again updates; an existing `config.json` is kept. If the new version does not keep
running for 12 seconds, the previous one is restored (`pbsdisplay.alt`, `config.json.alt`).

- No curl: `wget -qO- <same URL> | sh`
- Web page on the host only: append `-s -- --local` to `sh`. Only for a new installation, later edit `Listen`.
- Without internet on the host: copy `pbsdisplay-linux-amd64.tar.gz` from the release there, unpack it and run `sh pbsdisplay/install.sh`.
- Log: `journalctl -u pbsdisplay -f`

Uninstall:

```sh
systemctl disable --now pbsdisplay
rm /etc/systemd/system/pbsdisplay.service
rm -r /opt/pbsdisplay
```

### Building it yourself

Go ≥ 1.24, no cgo, Linux workstation:

```sh
sh deploy/package.sh 0.2.0-local     # tests, then dist/pbsdisplay-linux-amd64.tar.gz
```

`deploy/deploy.sh` builds `X.Y.Z.A`, copies the package to the host via SSH and installs it. Target host in
`deploy/.env` (`HOST=<ssh alias>`, not in Git). It stops if a change is missing in `CHANGELOG.md`. `deploy/release.sh` publishes the pushed state as a GitHub release.

## Versions

App and firmware have separate versions. The app version (`service/main.go`) belongs to the service, the firmware version
(`VERSION` in `firmware/main.py`) is reported by the controller itself. Both appear on the web page only. Raise the firmware version whenever `main.py` or `ui.py` changes, the web page compares it with the
firmware built into the service.

## Firmware

The easy way is the web page (*Settings → Display device*): it installs the hardware test or the firmware on a controller that already runs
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
Settings changes stay in memory and are not written to the file. An update is only simulated. `-demo-setup` does the same, but
starts with the first-run setup and requires signing in.
