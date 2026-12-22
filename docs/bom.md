# Bill of materials

| Qty | Part | Notes |
|---|---|---|
| 1 | RP2040 Zero (e.g. Waveshare RP2040-Zero) | USB-C, MicroPython |
| 1 | 2.08″ OLED, SH1122 controller, 256 × 64, white | 4-wire SPI, 3.3 V; module PCB about 75.5 × 19.4 mm |
| 1 | Push button 12 mm, momentary, red ring LED | 4 wires (LED +/−, 2 × switch), bore Ø 12.2 mm |
| 1 | Active piezo buzzer 3.3 V | two pins |
| 2 | AO3400A N-channel MOSFET, SOT-23 | low-side switch for buzzer and LED |
| 2 | SOT-23 to DIP adapter | for perfboard, optional |
| 2 | Resistor 330 Ω | gate resistors |
| 2 | Resistor 100 kΩ | gate pull-downs |
| 1 | Resistor 1 kΩ | LED series resistor (start value) |
| 1 | Cable: internal USB 2.0 header (9-pin) to USB-C | data + power, direct cable |
| – | Perfboard, wires, heat shrink | |
| 4 | M2 screws + 4 clamp plates | RP2040 Zero on standoffs |
| 4 | OLED screws matched to Ø 2.2 blind holes | Test grip on the front sample and keep penetration below 2 mm |
| 4 | Bay fasteners for Ø 3 unthreaded side holes | PC bay only. For a panel cutout, provide pull-out retention as required. |
| 2 | Cable ties | strain relief |
| – | 3D-printed enclosure (PETG or PLA) | see [hardware.md](hardware.md) |

Buzzer alternative with a [TIP120](wiring.md#alternative-tip120-at-5-v): 1 × TIP120 (TO-220), 1 × 1 kΩ and an active buzzer for about
3–5 V. This saves one AO3400A, one SOT-23 adapter, one 330 Ω and one 100 kΩ resistor.

All resistors 0.25 W or 0603/0805 SMD, value tolerance uncritical.

Host side: a Proxmox Backup Server with a free internal USB 2.0 header and a free 3.5″ bay, a 5.25″ bay with adapter or a panel cutout. Optional: a Shelly Plus Plug / Plug S Gen2/Gen3 for total power.
