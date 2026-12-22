# V6 enclosure drawings and print files

Choose the front to suit the installation. Both versions use the same snap lid, OLED hole pattern and controller mounts. Dimensions are in millimetres. Print the SVG drawings on A3 landscape at 100% and check that the reference line measures 50 mm. The PNGs are for viewing.

| Dimension | 3.5″ PC bay | Panel cutout |
|---|---:|---:|
| Faceplate, width × height | 101.6 × 25.4 | 111.6 × 35.4 |
| Closed body behind the faceplate | 101.6 × 25.4 | 101.6 × 25.4 |
| Overall depth / depth behind front | 100 / 98 | 100 / 98 |
| Front thickness / overhang on each edge | 2 / 0 | 2 / 5 |
| OLED centre X / Z from lower left of faceplate | 38.19 / 12.70 | 43.19 / 17.70 |
| Button centre X / Z from lower left of faceplate | 89 / 12.70 | 94 / 17.70 |
| OLED mounting axes X | 5 and 77 | 10 and 82 |
| OLED mounting axes Z | 4.95 and 20.45 | 9.95 and 25.45 |

Depth excludes the push button, plug and cable bend. The V6 models have been checked digitally. Verify the fit and snap retention with the test pieces before printing the full enclosure.

## 3.5″ PC bay

The front, sides and lid are flush. Each side has two unthreaded Ø 3 holes, 25 and 85 from the front and 12.7 above the base. Check the mating rails and fasteners.

[Dimensioned SVG](../hardware/enclosure/pc-bay/drawing.svg) · [Interactive 3D view](../hardware/enclosure/pc-bay/view.html) · [15 mm front](../hardware/enclosure/pc-bay/front-test.stl) · [Full kit](../hardware/enclosure/pc-bay/full-kit.stl) · [Assembly](../hardware/enclosure/pc-bay/README.md)

![PC bay drawing with snap lid and mounting axes](../hardware/enclosure/pc-bay/drawing.png)

## Panel cutout

Start with a **102.2 × 26.0** opening. This allows 0.3 clearance per edge and leaves 4.7 overlap per edge when centred. Check the actual print and corner radii before cutting the final panel. The flange stops inward movement. Provide separate retention if the unit must resist pull-out.

[Dimensioned SVG](../hardware/enclosure/panel-cutout/drawing.svg) · [Interactive 3D view](../hardware/enclosure/panel-cutout/view.html) · [15 mm front](../hardware/enclosure/panel-cutout/front-test.stl) · [Test lid strip](../hardware/enclosure/panel-cutout/lid-test.stl) · [Full kit](../hardware/enclosure/panel-cutout/full-kit.stl) · [Assembly](../hardware/enclosure/panel-cutout/README.md)

![Panel drawing with 5 mm flange and suggested cutout](../hardware/enclosure/panel-cutout/drawing.png)

## Shared geometry

- The OLED window opens from 55.2 × 16.8 inside to 58.4 × 20 outside with a 1.6 × 45° bevel and a 0.4 straight land. The button bore is Ø 12.2.
- Four Ø 4.8 bosses project 1 from the inner face. Their Ø 2.2 blind holes are 2 deep on a 72 × 15.5 pattern. Check screw grip and keep penetration below 2. The glass should sit without pressure.
- The 2 thick lid rests on 23.4 high walls and starts 2 behind the front face. The guide rim is 1.4 wide and 2.6 high. Four clips at depths 36 and 74 engage by 0.35. Check the [snap sample](../hardware/enclosure/pc-bay/snap-test.stl) before assembly.
- The RP2040-Zero sits on four supports with clamp plates. The mounting centres are 24 × 15 apart. USB faces the 12 × 8 rear opening. Two cable tie loops have 6 × 4 free openings.
- The lid has five 12 × 1.5 sound slots on 3 centres above the buzzer. Fit the lid before sliding the unit into the panel.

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
