# V10 · Ausschnittmontage mit 5 mm Frontrand

Die 2 mm dicke Front misst 111,6 × 35,4 mm. Dahinter misst das geschlossene Gehäuse 101,6 × 25,4 mm. Es benötigt 38 mm Platz hinter der Auflagefläche zuzüglich USB-Kabel und Biegeradius. Der Rand liegt vorn an. Für eine Sicherung gegen Herausziehen ist eine separate Befestigung erforderlich.

## Ausschnitt prüfen

102,2 × 26,0 mm sind ein Startmaß für einen rechteckigen Ausschnitt mit 0,3 mm Luft je Seite. Bei zentriertem Einbau überdeckt die Blende die Einbauplatte um 4,7 mm je Seite. Auf kleine Eckradien achten. Vor dem endgültigen Ausschnitt die tatsächliche Druckbreite und Höhe messen und die Passung am Reststück prüfen.

front-test.stl und lid-test.stl ergeben zusammen die ersten 15 mm des Moduls. Den losen Deckelstreifen mit der glatten Fläche nach oben direkt hinter der Front auf die Wände legen, Innensteg nach unten und nach hinten. Der Streifen bildet die Einbauhöhe ab und rastet nicht ein. Beim Prüfen mit der Hand fixieren. Die eigentliche Verrastung kann mit snap-test.stl ausprobiert werden.

## Drucken und montieren

full-kit.stl enthält Wanne, Deckel und vier Klemmplatten in Drucklage. Platzbedarf 111,6 × 90,4 × 40 mm zuzüglich Druckrand. Alternativ body.stl, lid.stl und clamps.stl einzeln drucken. Alle STL in Millimetern bei 100 % verwenden.

Die Front liegt auf dem Druckbett. Beim Druck auf der Front erfordern vor allem die Rückwand, die Controllerstützen und die Kabelbinderbügel Unterstützung. In der Schichtvorschau Stützen und deren Zugänglichkeit von der offenen Deckelseite prüfen. Kleine Bohrungen und Rasttaschen freihalten. Den Deckel mit der glatten Außenseite nach unten drucken. Die vier Rastnasen sind für einen zähen Werkstoff wie PETG gedacht.

Die OLED-Sacklöcher haben Ø 2,2 mm und sind 2 mm tief. Schraubenüberstand unter 2 mm wählen und Halt am Probedruck kontrollieren. Die Klemmplatten für den Controller mit den langen Enden nach innen montieren. Die Schlitze liegen in der Deckelmitte. Den Deckel vor dem Einschieben aufrasten. Das USB-Kabel hinten herausführen.

view.html ist die lokale Vorschau mit einblendbarer Einbauplatte. Der Generator generate.py erfordert Python 3, NumPy, manifold3d 4 und trimesh 5. Die Ausgabe erfolgt im Skriptordner oder im angegebenen Zielordner.

## USB und Verdrahtung

Von vorn gesehen sitzt der Taster links und die OLED-Pinreihe rechts. Der Controller liegt auf der Tasterseite mit der USB-C-Buchse nach rechts. Die Wanne misst 40 mm inklusive Front. Hinter der 2 mm starken Front werden 38 mm zuzüglich Kabelweg benötigt. Der oben offene Schlitz mit 4 mm Breite und rundem Grund R 2 liegt auf X 88 ab linker Wannenseite bei Sicht von vorn, Z 12,7 ab Boden. Von hinten liegt seine Mitte 13,6 von der linken Wannenkante entfernt.

Zuerst einen schmalen Kabelbinder (2,5 mm breit) quer durch den 3,5 × 4,5 großen Durchlass im Bodenbügel führen. Das USB-Kabel vor dem Aufsetzen des Deckels am Controller einstecken und von oben in den Schlitz einlegen. Im Modell ist die Steckerhülle 20 × 11 × 8 groß und der angenommene Kabeldurchmesser beträgt 3. Die tatsächliche Passung prüfen und den Kabelbinder erst dann um den Kabelmantel anziehen. Litzen am Taster vor der Montage seitlich wegführen. Für frei platzierte Komponenten sind keine festen Halter vorgesehen.

## Maßzeichnung

[Grundriss und Ansichten als SVG](drawing.svg) · A3 quer, 100 % für 1:1. Kontrollmaß 50 mm.

![V10 Ausschnitt](drawing.png)

## Controller und zwei TIP120

Die Platinenunterseite liegt 5 mm über dem Innenboden. Die neuen Klemmplatten (1,8 mm mit zusätzlichem 1,6-mm-Absatz) mit dem Absatz nach unten auf die 5 mm hohen Schraubsockel setzen und mit M2 × 6 befestigen. Die Schraubenlänge vor dem Anziehen prüfen.

Die beiden Sockel liegen bei X 77, Y 18 und 31 ab linker Wannenseite und Vorderfläche in Frontansicht. Bei der Randversion für X ab Blendenkante 5 addieren. Sockelhöhe 5, außen Ø 4,8, Sackloch Ø 2,2 und 2 tief wie am Display. Der 15-mm-Fronttest enthält keine Transistorsockel.

TIP120 flach mit der Metallseite nach unten montieren, beide Laschen rechts, alle sechs Beine nach links zum Controller. Jede Lasche einzeln mit einer passenden Schraube und ggf. Unterlegscheibe befestigen. Weniger als 2 mm in den Sockel einschrauben. Die Laschen liegen am Kollektor. Schrauben und Laschen elektrisch voneinander getrennt halten. Anschlussdrähte isolieren und auf Abstand zu OLED, Klemmen und USB-Stecker prüfen. Das dünne Kabel oben über die Bauteile führen. Die Vorschau zeigt schematische Bauteile. Gehäuseform, Beinlänge und tatsächliche Kabelbiegung am Probedruck prüfen.

Die 3,4 mm breite Zunge am V10-Deckel verschließt den Schlitz bis zur runden Durchführung. Den Deckel senkrecht aufsetzen. Je Seite bleiben 0,3 mm Führungsspiel. Kabeldurchmesser unter 4 mm wählen und Drucktoleranz prüfen. Wanne und Deckel zusammen als V10 drucken.

## Druckauswahl

Für einen vollständigen Satz entweder full-kit.3mf mit sechs einzeln anwählbaren Teilen oder full-kit.stl laden. Alternativ body.stl, lid.stl und clamps.stl je einmal laden. Maßstab 100 %. Die 3MF enthält nur Geometrie. Drucker, Material und Stützen im Slicer einstellen. Die Testdateien sind optional.
