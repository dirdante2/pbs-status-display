# V6 · Ausschnittmontage mit 5 mm Frontrand

Die 2 mm dicke Front misst 111,6 × 35,4 mm. Dahinter misst das geschlossene Gehäuse 101,6 × 25,4 mm. Es benötigt 98 mm Platz hinter der Auflagefläche zuzüglich USB-Kabel und Biegeradius. Der Rand liegt vorn an. Für eine Sicherung gegen Herausziehen ist eine separate Befestigung erforderlich.

## Ausschnitt prüfen

102,2 × 26,0 mm sind ein Startmaß für einen rechteckigen Ausschnitt mit 0,3 mm Luft je Seite. Bei zentriertem Einbau überdeckt die Blende die Einbauplatte um 4,7 mm je Seite. Auf kleine Eckradien achten. Vor dem endgültigen Ausschnitt die tatsächliche Druckbreite und Höhe messen und die Passung am Reststück prüfen.

front-test.stl und lid-test.stl ergeben zusammen die ersten 15 mm des Moduls. Den losen Deckelstreifen mit der glatten Fläche nach oben direkt hinter der Front auf die Wände legen, Innensteg nach unten und nach hinten. Der Streifen bildet die Einbauhöhe ab und rastet nicht ein. Beim Prüfen mit der Hand fixieren. Die eigentliche Verrastung kann mit snap-test.stl ausprobiert werden.

## Drucken und montieren

full-kit.stl enthält Wanne, Deckel und vier Klemmplatten in Drucklage. Platzbedarf 111,6 × 150,4 × 100 mm zuzüglich Druckrand. Alternativ body.stl, lid.stl und clamps.stl einzeln drucken. Alle STL in Millimetern bei 100 % verwenden.

Die Front liegt auf dem Druckbett. Beim langen Gehäuse erfordern vor allem die Rückwand, die Controllerstützen und die Kabelbinderbügel Unterstützung. In der Schichtvorschau Stützen und deren Zugänglichkeit von der offenen Deckelseite prüfen. Kleine Bohrungen und Rasttaschen freihalten. Den Deckel mit der glatten Außenseite nach unten drucken. Die vier Rastnasen sind für einen zähen Werkstoff wie PETG gedacht.

Die OLED-Sacklöcher haben Ø 2,2 mm und sind 2 mm tief. Schraubenüberstand unter 2 mm wählen und Halt am Probedruck kontrollieren. Die Klemmplatten für den Controller mit den langen Enden nach innen montieren. Die Deckelschlitze liegen über dem Summer. Den Deckel vor dem Einschieben aufrasten. Das USB-Kabel hinten herausführen.

view.html ist die lokale Vorschau mit einblendbarer Einbauplatte. Der Generator generate.py erfordert Python 3, NumPy, manifold3d 4 und trimesh 5. Die Ausgabe erfolgt im Skriptordner oder im angegebenen Zielordner.

## Maßzeichnung

[Grundriss und Ansichten als SVG](drawing.svg) · A3 quer, 100 % für 1:1. Kontrollmaß 50 mm.

![V6 Ausschnitt](drawing.png)
