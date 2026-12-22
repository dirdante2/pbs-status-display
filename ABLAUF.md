# Abläufe

## Statuszyklus (alle 2 s)
1. Dienst liest /proc, hwmon, RAPL, Netz → Seiten + Alarme
2. JSON-Zeile an Device (USB-CDC) oder an das virtuelle Display im Dienst
3. Controller prüft Paket, aktualisiert Alarme, antwortet mit Zustand (Anzeige, Summer, LED, Quittierung)
4. Dienst speichert Antwort → Webansicht /status
5. Ohne Antwort 2,5 s → Verbindung neu aufbauen

## Langsame Prüfung (rund 1/min)
1. `proxmox-backup-manager datastore list` → Belegung je Store
2. `proxmox-backup-manager task list` → Backup/Verify-Fehler im Zeitfenster
3. `zpool list` → Pool-Zustand, fehlende Pools; `zpool status -jp` → Scrub/Resilver
4. dauerhaft: `zpool iostat -Hpy 4 1` → Lese-/Schreibrate je Pool
4. `smartctl -n standby` je Disk → SMART + Temperatur

## Knopf / Menü
1. Kurz: nächste Hauptseite, im Untermenü nächste Unterseite
2. Lang (1 s): Untermenü rein, erneut lang: zurück
3. 60 s ohne Druck → Display aus; nächster Druck → Startseite

## Alarm
1. Neuer Alarm → Summer, LED blinkt, Alarmseite für AlarmSeconds
2. 1. kurzer Druck → Alarmansicht, „2: Quittieren“
3. 2. kurzer Druck → alle quittiert, Startseite
4. Ohne Daten OfflineSeconds → Alarm „USB / Host“, Summer bis quittiert oder Daten zurück
5. Schonfrist 5 min nach Controller-Start und nach `"bye"` (Dienst-Stopp/Reboot)

## Virtuelles Display
1. Webseite sendet Knopf down/up an POST /key
2. Dienst entprellt (35 ms), 1 s Halten = lang, Logik wie Firmware
3. Webseite holt alle 200 ms GET /display (Zeilen, LED, Summer)

## Einstellungen
1. GET /config → aktuelle Werte + Auswahl (Laufwerke, Pools, serielle Geräte)
2. POST /config → prüfen → atomar in config.json → sofort aktiv
3. Gerätewechsel → Verbindung (virtuell/USB) baut neu auf

## Deploy
1. `deploy/deploy.sh` → `deploy/package.sh`: Tests, Build X.Y.Z.A, Paket
2. Paket per scp an `HOST` (aus `deploy/.env`) → `install.sh`
3. `install.sh`: Config behalten, Neustart pbsdisplay → is-active

## Release
1. X.Y.Z in `service/main.go`, Abschnitt in `CHANGELOG.md`, commit, push
2. `deploy/release.sh` → Tests, Build, Paket, ZIPs, SHA256SUMS → GitHub-Release `vX.Y.Z`
3. `install.sh` ohne Binärdatei daneben → neuestes Release laden → SHA256 prüfen → installieren
