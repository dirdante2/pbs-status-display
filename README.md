# PBS Status Display

A small front-panel status display for a **Proxmox Backup Server** (PBS) for a 3.5″ drive bay or a panel cutout:
a 256 × 64 OLED, one illuminated push button, a red LED and a buzzer, driven by an RP2040 Zero over USB.

A Go service on the PBS host collects system, ZFS, SMART, network and backup-task data every two seconds
and sends ready-made screen pages to the controller. The controller handles the menu, alarms and
acknowledgement on its own, so it keeps alarming even if the host freezes.

The same service ships a **web app** for phone and desktop, in light and dark, German and English. Its **virtual display**
behaves exactly like the hardware, so the whole thing is usable without building anything.

<picture>
<source media="(prefers-color-scheme: dark)" srcset="docs/images/web/overview-dark.png">
<img src="docs/images/web/overview.png" alt="Overview on the web page">
</picture>

> **Status:** the service runs in production on one PBS, and the first device has been built (photo below, running demo data).
> Print the front and snap test pieces before the full V10 enclosure kit.

## Web app

- **Overview:** is everything fine, what is running right now, and the live display with its button
- **Pages:** sort and hide the display pages by drag and drop, with a preview
- **Alarms:** all alarm types with their state and limits
- **Webhooks:** send alarms, finished backups and more to other services, as text or JSON with placeholders
- **Settings:** simple menus with short explanations, guided setup, password
- **Updates:** checked every day and shown in the side bar with all changes, installed when you click or, if switched on, automatically (optionally with the display firmware)

| Arrange pages | Updates and changes |
|---|---|
| ![Arrange pages](docs/images/web/arrange.png) | ![Update page with the list of changes](docs/images/web/update.png) |

| Alarm | Phone, light | Phone, dark |
|---|---|---|
| ![Alarm on the overview](docs/images/web/alarm.png) | ![Phone, light](docs/images/web/mobile-light.png) | ![Phone, dark](docs/images/web/mobile.png) |

## The display

![Finished device with OLED and illuminated button](docs/images/device/overview.jpeg)

Order and visibility of all pages except the first can be changed in the web app. Hidden pages are still monitored.

| Page | Content | Sub pages (hold 1 s) |
|---|---|---|
| Alarms (start page) | big `OK`, what is running right now (backup, sync, verify, cleanup, scrub, resilver, RAID rebuild) or the active alarms | one per alarm |
| Overview | CPU load/cores/clock/temperature, RAM, ZFS ARC, power | CPU, power (Shelly plug), memory, host |
| Storage | datastores, root filesystem, ZFS pools, scrub/resilver progress | one per datastore and pool, with read/write rate |
| Backups | active jobs with runtime (backup, sync, verify, prune …), OK and failed backup and verify tasks | one per active job and failed task |
| Disks | SMART status and hottest disk | one per disk |
| Network | IPv4, total traffic of all NICs | one per physical NIC: link, speed, bond, temperature, traffic, total in/out since boot |

<p>
<img src="docs/images/oled/ok.png" width="49%" alt="OLED start page OK">
<img src="docs/images/oled/activity.png" width="49%" alt="OLED start page with running backup and scrub">
<img src="docs/images/oled/overview.png" width="49%" alt="OLED overview page">
<img src="docs/images/oled/storage.png" width="49%" alt="OLED storage page">
<img src="docs/images/oled/zfs.png" width="49%" alt="OLED ZFS sub page">
<img src="docs/images/oled/network.png" width="49%" alt="OLED network page">
<img src="docs/images/oled/alarm.png" width="49%" alt="OLED alarm page">
</p>

## Alarms

18 alarm types, each with an editable threshold where it makes sense: CPU, RAM and NIC temperature,
RAM full, root filesystem full, datastore full or missing, ZFS pool full / not ONLINE / errors, expected pool
missing, disk missing / SMART failed / too hot, failed backup or verify task, NIC without link or missing,
and **lost connection to the host**.

A new alarm starts the buzzer, a fast-blinking LED and the alarm page. First press shows it, second press
acknowledges. The LED keeps blinking until acknowledged; a running backup makes it pulse slowly.

## Hardware in short

RP2040 Zero · 2.08″ SH1122 OLED (SPI) · 12 mm push button with red ring LED · active piezo buzzer ·
2 × TIP120 · 3 resistors (1 kΩ) · internal USB 2.0 header to USB-C cable.

![Wiring diagram](docs/images/wiring/wiring.png)

| [3.5″ PC bay · drawing](hardware/enclosure/pc-bay/drawing.svg) | [Panel cutout · drawing](hardware/enclosure/panel-cutout/drawing.svg) |
|---|---|
| ![PC bay with lid](docs/images/enclosure/pc-bay.png) | ![Flanged front installed in a panel](docs/images/enclosure/panel-cutout.png) |
| [PC bay 3MF](hardware/enclosure/pc-bay/full-kit.3mf) · [STL](hardware/enclosure/pc-bay/full-kit.stl) | [Panel cutout 3MF](hardware/enclosure/panel-cutout/full-kit.3mf) · [STL](hardware/enclosure/panel-cutout/full-kit.stl) |

## Install

On the Proxmox Backup Server (amd64) as root:

```sh
curl -fsSL https://github.com/dirdante2/pbs-status-display/releases/latest/download/install.sh | sh
```

That is all: it installs the ready-made binary, starts the service and prints the address of the web page. **Open it right
away and choose a password**, then the page guides you through the setup. No hardware is needed, without a controller the
virtual display is used. Later updates are installed on the web page (*Settings → Update and info*), the display firmware
included. Coming from 0.3.0 or older, run the command above once more.

**Build the device:** follow the [build guide](docs/build.md). Hardware test and firmware are installed from the web page
(*Settings → Display device*). Print files and firmware are attached to the
[latest release](https://github.com/dirdante2/pbs-status-display/releases/latest).

**Just look at it** with made-up data (any OS with Go ≥ 1.24), then open http://127.0.0.1:8787:

```sh
cd service && go run . -demo
```

## Documentation

- [Build guide](docs/build.md) – from parts to running device, step by step
- [Software](docs/software.md) – operation, alarm flow, configuration, web page, updates, USB protocol, firmware, tests
- [Wiring](docs/wiring.md) – pin assignment, buzzer and LED driver stages, checks before power-up
- [Bill of materials](docs/bom.md)
- [Enclosure](docs/hardware.md) – V10 bay and panel drawings, 3MF and STL kits, test pieces and 3D views

## Repository

| Folder | Content |
|---|---|
| `service/` | Go service, web page (`web/`), installer |
| `firmware/` | MicroPython firmware, `hardware-test/` for a new board |
| `hardware/` | print files for both enclosures, wiring diagram generator |
| `docs/` | documentation and images |
| `deploy/` | packaging, deployment and release scripts |

## Security

The web page is protected by one password, chosen when it is opened for the first time. The connection is plain HTTP, so
use it in a trusted LAN only and never expose it to the internet. To limit it to the host itself, install with `--local`
(or set `Listen` to `127.0.0.1:8787`) and use an SSH tunnel. Forgotten password: `/opt/pbsdisplay/pbsdisplay -reset-password`.

## License

Public domain ([Unlicense](LICENSE)).
