# PBS Status Display

A small front-panel status display for a **Proxmox Backup Server** (PBS) that fits into a 3.5″ drive bay:
a 256 × 64 OLED, one illuminated push button, a red LED and a buzzer, driven by an RP2040 Zero over USB.

A Go service on the PBS host collects system, ZFS, SMART, network and backup-task data every two seconds
and sends ready-made screen pages to the controller. The controller handles the menu, alarms and
acknowledgement on its own, so it keeps alarming even if the host freezes.

The same service ships a web page with a **virtual display** that behaves exactly like the hardware, so
the whole thing is usable (and testable) without building anything.

> **Status:** software runs in production on one PBS. The hardware is a prototype: the enclosure exists as
> drafts and 3D-printed front tests, the firmware has not yet run on the final hardware.
> The user interface is German (`ALARME`, `SPEICHER`, …).

![Web page with the virtual display](docs/images/screenshot-status.png)

## What it shows

| Page | Content | Sub pages (hold 1 s) |
|---|---|---|
| Alarms (start page) | big `OK`, or number of active alarms | one per alarm |
| Overview | CPU load/temperature, RAM, ZFS ARC, power | CPU, power (Shelly plug), memory, host |
| Storage | datastores, root filesystem, ZFS pools, scrub/resilver progress | one per datastore and pool, with read/write rate |
| Backups | running / OK / failed backup and verify tasks | one per failed task |
| Disks | SMART status and hottest disk | one per disk |
| Network | IPv4, traffic | one per physical NIC: link, speed, bond, temperature |

<p>
<img src="docs/images/oled-ok.png" width="49%" alt="OLED start page OK">
<img src="docs/images/oled-overview.png" width="49%" alt="OLED overview page">
<img src="docs/images/oled-zfs.png" width="49%" alt="OLED ZFS sub page">
<img src="docs/images/oled-alarm.png" width="49%" alt="OLED alarm page">
</p>

## Alarms

18 alarm types, each with an editable threshold where it makes sense: CPU, RAM and NIC temperature,
RAM full, root filesystem full, datastore full or missing, ZFS pool full / not ONLINE / errors, expected pool
missing, disk missing / SMART failed / too hot, failed backup or verify task, NIC without link or missing,
and **lost connection to the host**.

A new alarm starts the buzzer, a fast-blinking LED and the alarm page. First press shows it, second press
acknowledges. The LED keeps blinking until acknowledged; a running backup makes it pulse slowly.

## Hardware in short

RP2040 Zero · 2.08″ SH1122 OLED (SPI) · 12 mm push button with red ring LED · active 3.3 V piezo buzzer ·
2 × AO3400A MOSFET · 5 resistors · internal USB 2.0 header to USB-C cable.

![Wiring diagram](docs/images/wiring.png)

<img src="docs/images/enclosure-overview.png" width="49%" alt="Open enclosure, 3D draft"> <img src="docs/images/enclosure-top.png" width="49%" alt="Enclosure top view">

## Quick start

Try it without hardware (any OS with Go ≥ 1.19):

```sh
go run . -demo -config config.json
# open http://127.0.0.1:8787
```

Demo mode uses made-up data; after one minute a failed backup shows the alarm flow.

Install on a PBS (Debian, amd64, as root):

```sh
go build -o dist/pbsdisplay .        # or use a release binary
sh install.sh                        # installs to /opt/pbsdisplay + systemd unit
editor /opt/pbsdisplay/config.json   # "Device": "virtuell" or /dev/serial/by-id/...
systemctl enable --now pbsdisplay
```

Then flash the controller, see [docs/software.md](docs/software.md#firmware).

## Documentation

- [Software](docs/software.md) – operation, alarm flow, configuration, web pages, USB protocol, firmware, tests
- [Wiring](docs/wiring.md) – pin assignment, buzzer and LED driver stages, checks before power-up
- [Bill of materials](docs/bom.md)
- [Enclosure](docs/hardware.md) – 3.5″ bay module, dimensions, STL front tests, 3D drafts

## Screenshots

| Settings | Alarm types and thresholds | Mobile |
|---|---|---|
| ![Settings](docs/images/screenshot-settings.png) | ![Alarms](docs/images/screenshot-alarms.png) | ![Mobile](docs/images/screenshot-mobile.png) |

## Security

The web page has no login. Anyone who can reach it can press the virtual button and change settings.
Keep `Listen` on `127.0.0.1:8787` (default) and use an SSH tunnel, or only open it in a trusted LAN.

## License

Public domain ([Unlicense](LICENSE)).
