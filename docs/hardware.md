# Enclosure

The display is a module for a **3.5″ drive bay**: outer size 101.6 × 100 × 25.4 mm (W × D × H), front panel
with the OLED window and the illuminated button, electronics inside, USB cable out through the rear.

> **Status: draft.** Only 15 mm deep front tests have been printed so far. The full enclosure exists as
> drawings and 3D drafts. Screw points, buzzer and connector are schematic. Measure your parts before printing.

![Open enclosure, 3D draft](images/enclosure-overview.png)

| Top | Cable exit and strain relief | Front standoffs |
|---|---|---|
| ![Top](images/enclosure-top.png) | ![Cable exit](images/enclosure-cable.png) | ![Standoffs](images/enclosure-standoffs.png) |

## Layout

- **Front**: OLED window 53.2 × 14.8 mm, button bore Ø 12.2 mm (collar Ø 14), both centred at height 12.7 mm.
  Button centre 89 mm from the left outer edge.
- **OLED**: four M2 screws from behind through the module PCB into blind holes in the front panel.
  Hole spacing preliminary 70.5 × 15.6 mm.
- **RP2040 Zero**: on four M2 standoffs with clamp plates gripping the board edges, USB pointing to the rear.
- **Buzzer**: on the floor next to the Zero, five sound slots above it in the lid.
- **Rear**: USB cable exit 12 × 8 mm; two floor loops next to it (6 × 4 mm openings) for cable ties.
- **Sides**: M3 holes at 25 and 85 mm from the front, 12.7 mm from the bottom (standard 3.5″ positions, verify).
- **Lid**: separate, with an inner rim; the top 2 mm of the inner walls are reserved for it. Keep BOOTSEL and
  reset of the Zero reachable for maintenance.

![Dimension drawing](images/enclosure-views.png)

[Drawing as SVG (A4, 1:1)](../hardware/enclosure/views.svg)

### OLED module (SH1122, 2.08″)

| | mm |
|---|---|
| Module PCB | 75.5 × 19.35 (about 20.6 with glass, 5.6 thick) |
| Glass outline | 60.5 × 19.0 |
| Viewing area | 53.18 × 14.78 |
| Active area | 51.18 × 12.78 |
| Mounting holes | Ø 2.5 |

Values from the vendor drawing of the module used here. Other modules differ: measure the visible area,
PCB size and mounting holes on your part. For the button check bore diameter, thread length and depth.

## Files

| File | Content |
|---|---|
| [`front-test-v3.stl`](../hardware/enclosure/front-test-v3.stl) | 15 mm front test, current version |
| [`front-test-v3.cjs`](../hardware/enclosure/front-test-v3.cjs) | generator for it (`node front-test-v3.cjs [out.stl]`) |
| [`front-test-v1.stl`](../hardware/enclosure/front-test-v1.stl), [`front-test-v2.stl`](../hardware/enclosure/front-test-v2.stl) | earlier front tests (window position and OLED screw points differ) |
| [`enclosure-open.html`](../hardware/enclosure/enclosure-open.html) | interactive 3D view of the open enclosure (open in a browser, drag to rotate) |
| [`enclosure.html`](../hardware/enclosure/enclosure.html) | CSS 3D sketch of the closed module (embeddable fragment) |
| [`views.svg`](../hardware/enclosure/views.svg) | dimension drawing, A4 landscape, 1:1 |

The drafts differ in the window position: the drawing has the window centre at 41 mm, front test V3 at about 38.2 mm.
V3 is the newer state.
