# V6 · 3,5-Zoll-PC-Schacht

Version für den PC-Schacht, ohne überstehenden Frontrand. Außenmaß montiert 101,6 × 100 × 25,4 mm. Interaktive Ansicht: view.html lokal im Browser öffnen.

Alle Maße in mm. Im Slicer mit 100 % importieren. V6 ist geometrisch geprüft. Der physische Probedruck steht aus.

## Dateien

- front-test.stl ist der 15 mm tiefe Fronttest. Die Sichtseite liegt auf dem Druckbett. Das Modell entspricht den ersten 15 mm der Wanne.
- full-kit.stl enthält die Wanne, den Deckel und vier lose Klemmplatten in Drucklage. Der Platzbedarf beträgt 209,6 × 108,4 zuzüglich Rand im Slicer.
- Alternativ die Wanne (body.stl), den Deckel (lid.stl) und den Satz aus vier Klemmplatten (clamps.stl) einzeln drucken.

## Zuerst die Front testen

Die Fensteröffnung misst innen 55,2 × 16,8 und außen 58,4 × 20,0. Die 45°-Fase endet 0,4 vor der Innenseite. Die Fensterachse liegt von vorn gesehen bei X 38,19 und Z 12,7. Der Taster sitzt bei X 89 und Z 12,7 in einer Öffnung Ø 12,2.

Die vier OLED-Halter sind 1 hoch. Die Bohrungen Ø 2,2 liegen im Raster 72 × 15,5. Bei 2 Bohrtiefe bleibt 1 Material zur Sichtseite. Vor der Montage den Schraubenüberstand hinter der Platine inklusive eventueller Scheibe messen. Weniger als 2 Einschraubtiefe vorsehen. Die alten M2-Schrauben greifen in Ø 2,2 eventuell nicht. Die passende Schraube am Teststück prüfen. Das Glas darf beim Anziehen nicht unter Druck geraten.

## Vollversion

Die Front bleibt 25,4 hoch und 2 dick. Ab ihrer Rückseite sind die Wände 23,4 hoch. Die Deckelplatte (101,6 × 98 × 2) liegt auf den Seitenwänden und der Rückwand auf und schließt mit der Front bündig ab. Die fünf Schlitze gehören über den Summer. Die glatte Deckelaußenseite liegt beim Druck auf dem Bett, der Innenring und die vier Rastnasen zeigen nach oben.

Der Innenring hat seitlich je 0,3 Spiel und beginnt hinter dem OLED. Die seitlichen Rastnasen greifen 0,35 in vier innenliegende Taschen. Die Rastung zuerst mit snap-test.stl testen. Beide Teile der Probe mit den späteren Druckeinstellungen drucken. Den Streifen umdrehen, mittig über den U-förmigen Abschnitt legen und beidseitig andrücken. Bei zu hoher Kraft die Passung vor dem Volldruck korrigieren. Für den Deckel ist zähes PETG sinnvoll. Keine Deckelschrauben erforderlich.

Zur Montage die Plattenvorderkante an der Rückseite der Front ausrichten und die Seiten nahe den Rastnasen nacheinander andrücken. Zum Öffnen an der rückseitigen Aussparung anheben und die Seiten einzeln lösen. Die Bauhöhe des gedruckten Deckels inklusive Rastnasen beträgt 11. Die Rastnasen und der Ring liegen im montierten Zustand innen. Die Wanne der V5 ist mit diesem Deckel nicht kompatibel.

Die vier Klemmplatten für den RP2040-Zero mit dem langen Ende zur Platine montieren. Für die M2-Schrauben ist je ein Kernloch Ø 1,7 vorgesehen. Ausgangspunkt M2 × 6 mit flachem Kopf. Vor dem Anziehen Lötpunkte, Kabel und Tasterfreiheit prüfen. Die Auflage ist für eine 18 × 23,5 große, 1,6 dicke Platine ausgelegt.

Die seitlichen Bohrungen Ø 3 bei Y 25 und 85 haben kein modelliertes Gewinde. Den USB-Stecker vorab auf Durchgang durch die hintere Öffnung 12 × 8 prüfen. Das Kabel an den beiden Bügeln mit Kabelbindern sichern.

Bei der Wanne liegt der Boden auf dem Druckbett. In der Schichtvorschau vor allem die obere Fensterkante (ca. 55 mm Brücke), den Tasterausschnitt, die rückseitige Öffnung und die Kabelbügel kontrollieren. Bei Bedarf lokal Stützen setzen. Keine Stützen in den kleinen Sacklöchern einschließen.

## Erzeugung

Python 3 mit numpy, manifold3d 4 und trimesh 5. Der Aufruf python generate.py schreibt die sechs STL-Dateien in das Verzeichnis des Skripts. Mit einem zusätzlichen Ordnerargument lässt sich ein anderes Ziel angeben.

## Maßzeichnung

[Grundriss und Ansichten als SVG](drawing.svg) · A3 quer, 100 % für 1:1. Kontrollmaß 50 mm.

![V6 PC-Schacht](drawing.png)
