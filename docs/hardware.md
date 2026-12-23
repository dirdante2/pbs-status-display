# V10 enclosure drawings and print files

Choose the front to suit the installation. Both versions use the same snap lid, OLED hole pattern and controller mounts. Dimensions are in millimetres. Print the SVG drawings on A3 landscape at 100% and check that the reference line measures 50 mm. The PNGs are for viewing.

| Dimension | 3.5″ PC bay | Panel cutout |
|---|---:|---:|
| Faceplate, width × height | 101.6 × 25.4 | 111.6 × 35.4 |
| Closed body behind the faceplate | 101.6 × 25.4 | 101.6 × 25.4 |
| Overall depth / depth behind front | 40 / 38 | 40 / 38 |
| Front thickness / overhang on each edge | 2 / 0 | 2 / 5 |
| OLED centre X / Z from lower left of faceplate | 63.41 / 12.70 | 68.41 / 17.70 |
| Button centre X / Z from lower left of faceplate | 12.6 / 12.70 | 17.6 / 17.70 |
| OLED mounting axes X | 24.6 and 96.6 | 29.6 and 101.6 |
| OLED mounting axes Z | 4.95 and 20.45 | 9.95 and 25.45 |

Depth excludes the push button, plug and cable bend. The V10 models have been checked digitally. Verify the fit and snap retention with the test pieces before printing the full enclosure.

Load one full kit at 100% scale in millimetres. The 3MF contains six separate parts and no printer profile. The STL has the same layout. Use the V10 lid and stepped clamps with the V10 tray. The 15 mm front sample excludes the controller and transistor mounts.

## 3.5″ PC bay

The front, sides and lid are flush. Each side has one unthreaded Ø 3 hole, 25 from the front and 12.7 above the base. Check whether the rails support the short body with one fastener per side.

[Dimensioned SVG](../hardware/enclosure/pc-bay/drawing.svg) · [Interactive 3D view](../hardware/enclosure/pc-bay/view.html) · [15 mm front](../hardware/enclosure/pc-bay/front-test.stl) · [3MF kit](../hardware/enclosure/pc-bay/full-kit.3mf) · [STL kit](../hardware/enclosure/pc-bay/full-kit.stl) · [Assembly](../hardware/enclosure/pc-bay/README.md)

![PC bay drawing with snap lid and mounting axes](../hardware/enclosure/pc-bay/drawing.png)

## Panel cutout

Start with a **102.2 × 26.0** opening. This allows 0.3 clearance per edge and leaves 4.7 overlap per edge when centred. Check the actual print and corner radii before cutting the final panel. The flange stops inward movement. Provide separate retention if the unit must resist pull-out.

[Dimensioned SVG](../hardware/enclosure/panel-cutout/drawing.svg) · [Interactive 3D view](../hardware/enclosure/panel-cutout/view.html) · [15 mm front](../hardware/enclosure/panel-cutout/front-test.stl) · [Test lid strip](../hardware/enclosure/panel-cutout/lid-test.stl) · [3MF kit](../hardware/enclosure/panel-cutout/full-kit.3mf) · [STL kit](../hardware/enclosure/panel-cutout/full-kit.stl) · [Assembly](../hardware/enclosure/panel-cutout/README.md)

![Panel drawing with 5 mm flange and suggested cutout](../hardware/enclosure/panel-cutout/drawing.png)

## Shared geometry

- The OLED window opens from 55.2 × 16.8 inside to 58.4 × 20 outside with a 1.6 × 45° bevel and a 0.4 straight land. The button bore is Ø 12.2.
- Four Ø 4.8 bosses project 1 from the inner face. Their Ø 2.2 blind holes are 2 deep on a 72 × 15.5 pattern. Check screw grip and keep penetration below 2. The glass should sit without pressure.
- The 2 thick lid rests on 23.4 high walls and starts 2 behind the front face. The guide rim is 1.4 wide and 2.6 high. Four clips at depths 20 and 32 engage by 0.35. Check the [snap sample](../hardware/enclosure/pc-bay/snap-test.stl) before assembly.
- Measure X from the left tray edge in front view, Y from the front face and Z from the outer bottom of the tray. Exclude the flange.
- The RP2040-Zero sits behind the button with USB-C facing right. Its underside is 5 above the inner floor. Place the 1.6 step of each clamp on the screw boss and the long end over the PCB. Check the M2 × 6 screws before tightening.
- Both TIP120 mounts are 5 high at X 77, Y 18 and 31. The Ø 2.2 blind holes are 2 deep. Keep screw penetration below 2. Mount the tabs separately on the right with both sets of shortened leads facing left. Insulate the leads and keep the collector tabs electrically separate.
- The rear slot is 4 wide with a rounded bottom centred at X 88, Z 12.7. Thread a 2.5 cable tie through the 3.5 × 4.5 opening in the floor bridge. Plug in the cable, lay it in the slot from above and check the fit before tightening the tie. Lower the lid vertically so its 3.4 wide tongue closes the slot. The preview assumes a 20 × 11 × 8 plug and a Ø 3 cable.
- The lid has five 12 × 1.5 sound slots on 3 centres in the centre. Fit the lid before sliding the unit into the panel.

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
