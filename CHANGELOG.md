# Changelog

## 0.7.0 – 2026-12-27
- behoben: Fehlalarm „Netzwerkkarte ohne Verbindung“ nach jedem Einschalten, Alarm jetzt erst nach 30 Sekunden
- geändert: keine Alarme in den ersten 60 Sekunden nach dem Start, bis der Server hochgefahren ist
- neu: App aktualisiert sich auf Wunsch selbst, auf Wunsch auch das Display, zwei Schalter auf der Update-Seite
- geändert: Update-Seite nennt auch die Suche nach Updates beim Start der App
- neu: bis zu 10 Webhooks senden Alarme, behobene Alarme, fertige Backups, neue Versionen und Dienststarts
- neu: je Webhook eine eigene Nachricht mit Platzhaltern, als Freitext oder geprüftes JSON, dazu wählbare Daten
- neu: Webhooks senden auf Wunsch nach Zeitplan einen Statusbericht, wöchentlich oder monatlich an wählbaren Tagen
- neu: Webhook-Seite zeigt den letzten Versand und den letzten Fehler, auch von „Test senden“
- neu: Webhooks lassen sich kopieren, die Kopie ist zuerst ausgeschaltet
- neu: Vorschau zeigt je Ereignis die fertige Nachricht, rechts neben den Angaben des Webhooks
- neu: Webhooks können Nachrichten mit einem Secret unterschreiben
- neu: Serverangaben (Name, öffentliche Adresse, Adresse der Webseite) für Webhook-Nachrichten
- neu: Update-Seite zeigt die Firmware der Displays mit Verweis auf die Display-Seite
- neu: Display-Seite listet alle angeschlossenen Displays, einzeln aktualisierbar
- neu: Firmware 1.4.0, Knopf eines Displays per Klick 10 Sekunden blinken lassen
- neu: Firmware 1.4.0, beim Einschalten 1 Minute Anzeige an, Knopf leuchtet rot, drei Signaltöne
- neu: Firmware 1.4.0 mit Symbolen in der Kopfzeile für laufende Backups, Verify, Sync und anstehende Alarme
- geändert: Firmware 1.5.0, nach Herunterfahren oder Neustart kein Alarm, nur „Keine Verbindung“
- geändert: Firmware 1.5.0, Verbindungsalarm piept bis zur Quittierung, höchstens 10 Minuten, Anzeige 1 Minute
- geändert: Firmware 1.5.0, ohne Verbindung nur der Verbindungsalarm, andere Alarme erst wieder nach der Rückkehr
- geändert: Folgemeldungen eines Ausfalls entfallen, z. B. Backup-Fehler auf einem fehlenden Datastore
- neu: Alarm, wenn ein Datastore ausfällt oder nicht eingehängt ist, außer er ist in PBS deaktiviert
- behoben: Datastore ohne eingehängten Pool zeigte OK mit den Werten der Systemplatte
- geändert: Nachrichten nennen Datastore und ZFS-Pool, Backup-Zahlen mit Zeitraum, z. B. (24h)
- geändert: Gehäuse V10 ist nur noch 40 statt 100 mm tief, mit Haltern für beide TIP120
- neu: Gehäuse-Drucksätze auch als 3MF mit einzeln anwählbaren Teilen

## 0.6.0 – 2026-12-23
- neu: Netzwerk-Kachel zeigt den gesamten Verkehr, ausgeklappt kompakt jede Karte mit Link, Verkehr, Temperatur und IP
- geändert: Netzwerkverkehr in MB/s statt Mbit/s, auch am Display
- neu: Karten im Bond stehen zusammen mit einer IP-Adresse und dem Status Aktiv oder Passiv, auch am Display
- neu: Messwerte wahlweise live oder als Durchschnitt über 20 Sekunden
- neu: Seite Backups zeigt alle aktiven Jobs mit Laufzeit, je Job eine Unterseite
- neu: „Läuft gerade“ auf der Übersicht nennt die Laufzeit

## 0.5.1 – 2026-12-23
- geändert: Update-Seite zeigt neue und installierte Version mit Update-Knopf ganz oben
- neu: installierte Version unten links in der Seitenleiste

## 0.5.0 – 2026-12-23
- neu: Weboberfläche komplett neu, für Handy und PC, hell/dunkel, Deutsch und Englisch
- neu: Übersicht mit Gesamtzustand, Alarm bestätigen und Kacheln je Bereich
- neu: Startseite zeigt laufende Vorgänge (Backup, Sync, Verify, Aufräumen, Scrub, Resilver, RAID-Rebuild)
- neu: Seiten per Drag & Drop sortieren und ausblenden, mit Vorschau, auch am OLED
- neu: Anmeldung mit eigenem Passwort, Zurücksetzen mit `pbsdisplay -reset-password`
- neu: geführte Ersteinrichtung
- neu: App prüft täglich selbst auf Updates, Info-Symbol in der Seitenleiste
- neu: Update per Klick mit automatischem Rückfall, danach Update des Displays
- neu: Update-Seite zeigt die Änderungen jeder Version und die Links zu GitHub
- neu: Knopf und Anzeige auf der Webseite auch mit echtem Controller
- neu: Firmware 1.2.0 mit Sprache am OLED
- neu: CPU mit Kernen, Threads und Takt
- neu: je Netzwerkkarte IN/OUT gesamt seit Systemstart, Temperatur rechts oben
- neu: Shelly-Kanal wählbar, Auswahl zeigt alle Kanäle mit Namen und Leistung
- geändert: Neuinstallation ist im LAN erreichbar, `--local` nur auf dem Server
- geändert: JSON-Schnittstelle liegt unter `/api/` und verlangt die Anmeldung
- geändert: Netz-Hauptseite zeigt die Summe aller Netzwerkkarten
- geändert: RAM mit Gesamtgröße, ZFS-ARC unter 1 GiB in MiB und mit Obergrenze
- geändert: behobene, noch nicht quittierte Alarme sind als behoben gekennzeichnet
- behoben: bestätigte Alarme piepten nach einem Neustart des Dienstes erneut
- behoben: kurze Klicks gingen beim virtuellen Display bei dunkler Anzeige verloren
- behoben: `HOST=… deploy/deploy.sh` hat jetzt Vorrang vor `deploy/.env`

## 0.3.0 – 2026-12-22
- neu: Seite `/einrichten`: Gerätetest und Firmware direkt aus der App aufspielen
- neu: Firmware-Version getrennt von der App-Version, vom Controller gemeldet, im Web sichtbar
- neu: Statusseite erkennt laufenden Gerätetest und Controller ohne Firmware
- neu: Firmware 1.0.0
- geändert: Summer und Taster-LED über TIP120 an 5 V, Schaltplan und Bauteilliste angepasst

## 0.2.0 – 2026-12-22
- neu: fertige Binärdatei als GitHub-Release, Installation und Update mit einem Befehl
- neu: Installer erkennt den Controller und startet den Dienst
- neu: Gehäuse V6 für 3,5-Zoll-Schacht und Einbauausschnitt mit Rastdeckel
- neu: Gerätetest und Demo-Modus für den Controller, `firmware/flash.sh`
- neu: Nachbau-Anleitung `docs/build.md`
- geändert: Dateien nach Dienst, Firmware, Hardware und Doku geordnet
- behoben: Anzeige um 180° gedreht und vertikal versetzt
- neu: quittierte Backup-/Verify-Fehler verschwinden aus den Alarmen (nur im Speicher, nach Neustart wieder da)

## 0.1.0 – 2026-12-14
- neu: Go-Dienst mit OLED-Menü, Alarmen, Quittierung und Verbindungsalarm
- neu: virtuelles Display auf der Webseite, Einstellungen und Alarmschwellen im Web
- neu: MicroPython-Firmware für RP2040 Zero (auf Hardware ungetestet)
- neu: Demo-Modus mit Beispieldaten
- neu: Doku, Verdrahtungsplan, Bauteilliste, Gehäuseentwürfe
