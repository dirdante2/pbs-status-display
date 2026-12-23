# Changelog

## Unveröffentlicht
- neu: App prüft täglich selbst auf Updates, installiert wird nur per Klick
- neu: Update erscheint als Info-Symbol in der Seitenleiste
- neu: Update-Seite zeigt die Änderungen jeder Version und die Links zu GitHub
- neu: Startseite zeigt laufende Vorgänge (Backup, Sync, Verify, Aufräumen, Scrub, Resilver, RAID-Rebuild)
- neu: Vorschau jeder Seite beim Anordnen, mit neuer Seitenzahl
- geändert: Haupt- und Unterseiten in der Seitenansicht klar getrennt
- geändert: „Jetzt prüfen“ auf der Übersicht ist erklärt
- geändert: Arbeitsspeicher steht nur noch einmal in der Server-Kachel

## 0.4.0 – 2026-12-23
- neu: Weboberfläche komplett neu, für Handy und PC, hell/dunkel, Deutsch und Englisch
- neu: Übersicht mit Gesamtzustand, Alarm bestätigen und Kacheln je Bereich
- neu: Seiten per Drag & Drop sortieren und ausblenden, auch am OLED
- neu: Anmeldung mit eigenem Passwort, Zurücksetzen mit `pbsdisplay -reset-password`
- neu: Update der App per Klick mit automatischem Rückfall, danach Update des Displays
- neu: geführte Ersteinrichtung
- neu: Firmware 1.2.0 mit Sprache am OLED
- geändert: Neuinstallation ist im LAN erreichbar, `--local` nur auf dem Server
- geändert: JSON-Schnittstelle liegt unter `/api/` und verlangt die Anmeldung
- behoben: bestätigte Alarme piepten nach einem Neustart des Dienstes erneut
- neu: Knopf und Anzeige auf der Webseite auch mit echtem Controller (Firmware 1.1.0)
- neu: CPU mit Kernen, Threads und Takt
- geändert: Netz-Hauptseite zeigt die Summe aller Netzwerkkarten
- neu: je Netzwerkkarte IN/OUT gesamt seit Systemstart, Temperatur rechts oben
- geändert: RAM mit Gesamtgröße, ZFS-ARC unter 1 GiB in MiB und mit Obergrenze
- behoben: kurze Klicks gingen beim virtuellen Display bei dunkler Anzeige verloren
- geändert: behobene, noch nicht quittierte Alarme sind als behoben gekennzeichnet
- neu: Shelly-Kanal wählbar, Auswahl zeigt alle Kanäle mit Namen und Leistung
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
