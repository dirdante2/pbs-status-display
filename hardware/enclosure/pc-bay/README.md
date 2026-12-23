# V10 · 3,5-Zoll-PC-Schacht

Version für den PC-Schacht, ohne überstehenden Frontrand. Außenmaß montiert 101,6 × 40 × 25,4 mm. Interaktive Ansicht: view.html lokal im Browser öffnen.

Alle Maße in mm. Im Slicer mit 100 % importieren. V10 ist geometrisch geprüft. Der physische Probedruck steht aus.

## Dateien

- front-test.stl ist der 15 mm tiefe Fronttest. Die Sichtseite liegt auf dem Druckbett. Das Modell entspricht den ersten 15 mm der Wanne.
- full-kit.stl enthält die Wanne, den Deckel und vier lose Klemmplatten in Drucklage. Der Platzbedarf beträgt 101,6 × 94,4 zuzüglich Rand im Slicer.
- Alternativ die Wanne (body.stl), den Deckel (lid.stl) und den Satz aus vier Klemmplatten (clamps.stl) einzeln drucken.

## Zuerst die Front testen

Die Fensteröffnung misst innen 55,2 × 16,8 und außen 58,4 × 20,0. Die 45°-Fase endet 0,4 vor der Innenseite. Die Fensterachse liegt von vorn gesehen bei X 63,41 und Z 12,7. Der Taster sitzt bei X 12,6 und Z 12,7 in einer Öffnung Ø 12,2.

Die vier OLED-Halter sind 1 hoch. Die Bohrungen Ø 2,2 liegen im Raster 72 × 15,5. Bei 2 Bohrtiefe bleibt 1 Material zur Sichtseite. Vor der Montage den Schraubenüberstand hinter der Platine inklusive eventueller Scheibe messen. Weniger als 2 Einschraubtiefe vorsehen. Die alten M2-Schrauben greifen in Ø 2,2 eventuell nicht. Die passende Schraube am Teststück prüfen. Das Glas darf beim Anziehen nicht unter Druck geraten.

## Vollversion

Die Front bleibt 25,4 hoch und 2 dick. Ab ihrer Rückseite sind die Wände 23,4 hoch. Die Deckelplatte (101,6 × 38 × 2) liegt auf den Seitenwänden und der Rückwand auf und schließt mit der Front bündig ab. Die fünf Schlitze liegen in der Deckelmitte. Die glatte Deckelaußenseite liegt beim Druck auf dem Bett, der Innenring und die vier Rastnasen zeigen nach oben.

Der Innenring hat seitlich je 0,3 Spiel und beginnt hinter dem OLED. Die seitlichen Rastnasen greifen 0,35 in vier innenliegende Taschen. Die Rastung zuerst mit snap-test.stl testen. Beide Teile der Probe mit den späteren Druckeinstellungen drucken. Den Streifen umdrehen, mittig über den U-förmigen Abschnitt legen und beidseitig andrücken. Bei zu hoher Kraft die Passung vor dem Volldruck korrigieren. Für den Deckel ist zähes PETG sinnvoll. Keine Deckelschrauben erforderlich.

Zur Montage die Plattenvorderkante an der Rückseite der Front ausrichten und die Seiten nahe den Rastnasen nacheinander andrücken. Zum Öffnen an der rückseitigen Aussparung anheben und die Seiten einzeln lösen. Die Bauhöhe des gedruckten Deckels inklusive Deckelzunge beträgt 11,47. Die Rastnasen und der Ring liegen im montierten Zustand innen. Die bisherige 100-mm-Wanne ist mit diesem Deckel nicht kompatibel.

Die vier Klemmplatten für den RP2040-Zero mit dem langen Ende zur Platine montieren. Für die M2-Schrauben ist je ein Kernloch Ø 1,7 vorgesehen. Ausgangspunkt M2 × 6 mit flachem Kopf. Vor dem Anziehen Lötpunkte, Kabel und Tasterfreiheit prüfen. Die Auflage ist für eine 18 × 23,5 große, 1,6 dicke Platine ausgelegt.

Pro Seite bleibt eine ungewindete Bohrung Ø 3 bei Y 25 und Z 12,7. Die zweite bei Y 85 entfällt. Vor dem Druck prüfen, ob der Schacht das kurze Modul ausreichend abstützt.

Bei der Wanne liegt der Boden auf dem Druckbett. In der Schichtvorschau vor allem die obere Fensterkante (ca. 55 mm Brücke), den Tasterausschnitt, die rückseitige Öffnung und die Kabelbügel kontrollieren. Bei Bedarf lokal Stützen setzen. Keine Stützen in den kleinen Sacklöchern einschließen.

## Erzeugung

Python 3 mit numpy, manifold3d 4 und trimesh 5. Der Aufruf python generate.py schreibt die sechs STL-Dateien in das Verzeichnis des Skripts. Mit einem zusätzlichen Ordnerargument lässt sich ein anderes Ziel angeben.

## USB und Verdrahtung

Von vorn gesehen sitzt der Taster links und die OLED-Pinreihe rechts. Der Controller liegt auf der Tasterseite mit der USB-C-Buchse nach rechts. Die Wanne misst 40 mm inklusive Front. Hinter der 2 mm starken Front werden 38 mm zuzüglich Kabelweg benötigt. Der oben offene Schlitz mit 4 mm Breite und rundem Grund R 2 liegt auf X 88 ab linker Wannenseite bei Sicht von vorn, Z 12,7 ab Boden. Von hinten liegt seine Mitte 13,6 von der linken Wannenkante entfernt.

Zuerst einen schmalen Kabelbinder (2,5 mm breit) quer durch den 3,5 × 4,5 großen Durchlass im Bodenbügel führen. Das USB-Kabel vor dem Aufsetzen des Deckels am Controller einstecken und von oben in den Schlitz einlegen. Im Modell ist die Steckerhülle 20 × 11 × 8 groß und der angenommene Kabeldurchmesser beträgt 3. Die tatsächliche Passung prüfen und den Kabelbinder erst dann um den Kabelmantel anziehen. Litzen am Taster vor der Montage seitlich wegführen. Für frei platzierte Komponenten sind keine festen Halter vorgesehen.

## Maßzeichnung

[Grundriss und Ansichten als SVG](drawing.svg) · A3 quer, 100 % für 1:1. Kontrollmaß 50 mm.

![V10 PC-Schacht](drawing.png)

## Controller und zwei TIP120

Die Platinenunterseite liegt 5 mm über dem Innenboden. Die neuen Klemmplatten (1,8 mm mit zusätzlichem 1,6-mm-Absatz) mit dem Absatz nach unten auf die 5 mm hohen Schraubsockel setzen und mit M2 × 6 befestigen. Die Schraubenlänge vor dem Anziehen prüfen.

Die beiden Sockel liegen bei X 77, Y 18 und 31 ab linker Wannenseite und Vorderfläche in Frontansicht. Bei der Randversion für X ab Blendenkante 5 addieren. Sockelhöhe 5, außen Ø 4,8, Sackloch Ø 2,2 und 2 tief wie am Display. Der 15-mm-Fronttest enthält keine Transistorsockel.

TIP120 flach mit der Metallseite nach unten montieren, beide Laschen rechts, alle sechs Beine nach links zum Controller. Jede Lasche einzeln mit einer passenden Schraube und ggf. Unterlegscheibe befestigen. Weniger als 2 mm in den Sockel einschrauben. Die Laschen liegen am Kollektor. Schrauben und Laschen elektrisch voneinander getrennt halten. Anschlussdrähte isolieren und auf Abstand zu OLED, Klemmen und USB-Stecker prüfen. Das dünne Kabel oben über die Bauteile führen. Die Vorschau zeigt schematische Bauteile. Gehäuseform, Beinlänge und tatsächliche Kabelbiegung am Probedruck prüfen.

Die 3,4 mm breite Zunge am V10-Deckel verschließt den Schlitz bis zur runden Durchführung. Den Deckel senkrecht aufsetzen. Je Seite bleiben 0,3 mm Führungsspiel. Kabeldurchmesser unter 4 mm wählen und Drucktoleranz prüfen. Wanne und Deckel zusammen als V10 drucken.

## Druckauswahl

Für einen vollständigen Satz entweder full-kit.3mf mit sechs einzeln anwählbaren Teilen oder full-kit.stl laden. Alternativ body.stl, lid.stl und clamps.stl je einmal laden. Maßstab 100 %. Die 3MF enthält nur Geometrie. Drucker, Material und Stützen im Slicer einstellen. Die Testdateien sind optional.
