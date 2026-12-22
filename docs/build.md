# Build guide

From parts to a running device. Downloads are attached to the
[latest release](https://github.com/dirdante2/pbs-status-display/releases/latest).

## 1 · Get the parts

Order everything in the [bill of materials](bom.md). You also need a soldering iron, a 3D printer and a PC with Python 3.

## 2 · Print the enclosure

| Installation | Download | Print first | Then |
|---|---|---|---|
| 3.5″ drive bay | `enclosure-pc-bay.zip` | `front-test.stl`, `snap-test.stl` | `full-kit.stl` |
| Panel cutout | `enclosure-panel-cutout.zip` | `front-test.stl`, `lid-test.stl`, `snap-test.stl` | `full-kit.stl` |

PETG, 100 % scale, millimetres. Check that OLED, button and lid clips fit the test pieces before printing the full kit.
Dimensions and assembly: [enclosure](hardware.md).

## 3 · Wire it

Follow the [wiring diagram](wiring.md), then its checks before power-up. Do not close the lid yet.

## 4 · Install MicroPython

1. Hold BOOT on the RP2040 Zero while plugging it into the PC. A USB drive appears.
2. Copy the `.uf2` from [micropython.org](https://micropython.org/download/RPI_PICO/) onto it. The board restarts.
3. Install the copy tool: `pipx install mpremote` (Windows: `py -m pip install mpremote`).

## 5 · Test the hardware

Unpack `firmware.zip`. On Windows double-click `hardware-test/Geraetetest.cmd`, elsewhere run
`python3 hardware-test/start.py` with mpremote installed in that Python environment.

Eight pages check the OLED, button, LED and buzzer. Hold the button for two seconds to finish.
Checklist (German): [hardware test](../firmware/hardware-test/README.md).

## 6 · Install the firmware

In the unpacked `firmware` folder:

```sh
mpremote fs cp ui.py :ui.py
mpremote fs cp main.py :main.py
mpremote reset
```

The display shows `Warte auf Host` after a button press. On Linux and macOS `sh flash.sh` does the same.

## 7 · Install in the server

1. Close the lid, mount the device and plug the cable into the internal USB 2.0 header (server powered off).
2. Start the server and run as root:

```sh
curl -fsSL https://github.com/dirdante2/pbs-status-display/releases/latest/download/install.sh | sh
```

The installer finds the controller by itself. If the service was already installed, select the controller on the web page
under `/einstellungen` instead. More: [software](software.md).
