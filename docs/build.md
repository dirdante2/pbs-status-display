# Build guide

From parts to a running device. Downloads are attached to the
[latest release](https://github.com/dirdante2/pbs-status-display/releases/latest).

## 1 · Get the parts

Order everything in the [bill of materials](bom.md). You also need a soldering iron, a 3D printer and a PC.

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

## 5 · Install the service

Plug the device into the server's USB (any port for now) and run there as root:

```sh
curl -fsSL https://github.com/dirdante2/pbs-status-display/releases/latest/download/install.sh | sh
```

Open the printed web address, choose a password and follow the setup. Later you find it under *Settings → Display device*.

![Setup page: connect, test, install firmware](images/web/setup.png)

## 6 · Test the hardware

Click **Start hardware test**. The page reports when the test runs on the device. Eight pages check the OLED, button,
LED and buzzer, the expected result of each page is listed under **What should I see?**. A short press goes to the next page.

If something is wrong, unplug the device, fix the wiring and plug it in again. The test starts by itself.

## 7 · Install the firmware

Click **Install firmware**. It replaces the test, no button press needed. The service then uses the controller as its
display and shows the firmware version reported by the device.

## 8 · Mount it

Shut the server down, close the lid, mount the device and connect it to the internal USB 2.0 header. After an update of the
service by command the web page shows whether a newer firmware is available. More: [software](software.md).

## Without the web page

From a PC with [mpremote](https://docs.micropython.org/en/latest/reference/mpremote.html) and the unpacked `firmware.zip`:
`python3 hardware-test/start.py` installs the test ([checklist, German](../firmware/hardware-test/README.md)), `sh flash.sh`
the firmware.
