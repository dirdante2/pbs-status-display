# Bill of materials

| Qty | Part | Notes |
|---|---|---|
| 1 | RP2040 Zero (e.g. Waveshare RP2040-Zero) | USB-C, MicroPython |
| 1 | 2.08″ OLED, SH1122 controller, 256 × 64, white | 4-wire SPI, 3.3 V; module PCB about 75.5 × 19.4 mm |
| 1 | Push button 12 mm, momentary, red ring LED | 4 wires (LED +/−, 2 × switch), bore Ø 12.2 mm |
| 1 | Active piezo buzzer, about 3–5 V | two pins, runs from 5 V |
| 2 | TIP120 Darlington transistor, TO-220 | low-side switches for buzzer and LED, insulate the metal tabs |
| 3 | Resistor 1 kΩ | 2 × TIP120 base, 1 × in series with the LED |
| 1 | Cable: internal USB 2.0 header (9-pin) to USB-C | data + power, direct cable |
| – | Perfboard, wires, heat shrink | |
| 4 | M2 × 6 screws + 4 stepped clamp plates | RP2040 Zero, 5 mm supports, 1.6 mm board |
| 2 | TIP120 mounting screws, washers as needed | Ø 2.2 mm pilot holes, less than 2 mm penetration. Keep tabs electrically separate. |
| 4 | OLED screws matched to Ø 2.2 blind holes | Test grip on the front sample and keep penetration below 2 mm |
| 2 | Bay fasteners for Ø 3 unthreaded side holes | PC bay only. For a panel cutout, provide pull-out retention as required. |
| 1 | 2.5 mm cable tie | USB strain relief, 3.5 × 4.5 mm opening |
| – | 3D-printed enclosure (PETG or PLA) | see [hardware.md](hardware.md) |

All resistors 0.25 W or 0603/0805 SMD, value tolerance uncritical.

Host side: a Proxmox Backup Server with a free internal USB 2.0 header and a free 3.5″ bay, a 5.25″ bay with adapter or a panel cutout. Optional: a Shelly Plus Plug / Plug S Gen2/Gen3 for total power.
