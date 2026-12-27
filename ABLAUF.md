# Abläufe

## Statuszyklus (alle 2 s)
1. Dienst liest /proc, hwmon, RAPL, Netz → Seiten + Alarme
2. JSON-Zeile an Device (USB-CDC) oder an das virtuelle Display im Dienst
3. Controller prüft Paket, aktualisiert Alarme, antwortet mit Zustand (Anzeige, Summer, LED, Quittierung)
4. Dienst speichert Antwort → Webansicht /api/status
5. Ohne Antwort 2,5 s → Verbindung neu aufbauen

## Langsame Prüfung (rund 1/min)
1. `zpool list` → Poolzustand, `proxmox-backup-manager datastore list` → je Datastore: deaktiviert? Pool ausgefallen? `.chunks` da? → Belegung
2. `proxmox-backup-manager task list` → Backup/Verify-Fehler im Zeitfenster
3. `zpool list` → Pool-Zustand, fehlende Pools; `zpool status -jp` → Scrub/Resilver
4. dauerhaft: `zpool iostat -Hpy 4 1` → Lese-/Schreibrate je Pool
4. `smartctl -n standby` je Disk → SMART + Temperatur

## Knopf / Menü
1. Kurz: nächste Hauptseite, im Untermenü nächste Unterseite
2. Lang (1 s): Untermenü rein, erneut lang: zurück
3. 60 s ohne Druck → Display aus; nächster Druck → Startseite

## Alarm
0. Erste 60 s nach Dienststart: messen, aber kein Alarm (USB-Display bekommt nur `"bye"` und `"?"`, Web zeigt „wird geprüft“, Webhooks warten)
1. Neuer Alarm → Summer, LED blinkt, Alarmseite für AlarmSeconds
2. 1. kurzer Druck → Alarmansicht, „2: Quittieren“
3. 2. kurzer Druck → alle quittiert, Startseite
4. Ohne Daten OfflineSeconds → Alarm „USB / Host“, Summer bis quittiert oder Daten zurück, höchstens 10 min, Anzeige nur AlarmSeconds
5. Herunterfahren, Neustart, Dienst-Stopp → `"bye"` + `"off"` → kein Alarm, „Keine Verbindung“ für IdleSeconds, gemerkt im Flash bis zu den nächsten Daten
6. Schonfrist 5 min nach Controller-Start und nach `"bye"` allein (Dienststart)
7. Verbindungsalarm verdrängt alle anderen; nach Rückkehr der Daten melden sich nicht quittierte neu
8. Folgen entfallen (`covered`): Backup/Verify bei fehlendem Datastore, „ZFS voll“ bei totem Pool, „ZFS Fehler“ bei gestörtem Pool ohne Datenfehler; Disk, Pool und Datastore stehen nebeneinander

## Virtuelles Display
1. Webseite sendet Knopf down/up an POST /api/key
2. Dienst misst Druckdauer ab Eingang, 1 s Halten = lang, Logik wie Firmware
3. Webseite holt alle 200 ms GET /api/display (Zeilen, LED, Summer)

## Webseite mit echtem Controller (Firmware ab 1.1.0)
1. Webseite offen → Dienst fragt alle 0,4 s `"?"` → Antwort mit Zeilen, LED, Summer → GET /api/display
2. Knopf im Web → POST /api/key → Dienst sendet `"short"` oder `"long"` (1 s) → Firmware wie echter Knopf → sofort Antwort

## Einstellungen
1. GET /api/config → aktuelle Werte + Auswahl (Laufwerke, Pools, serielle Geräte)
2. POST /api/config (nur die Felder der Ansicht) → prüfen → atomar in config.json → sofort aktiv, langsame Prüfung wird angestoßen
3. Gerätewechsel → Verbindung (virtuell/USB) baut neu auf

## Display einrichten (Einstellungen → Display-Gerät)
1. POST /api/device {Device, Action: test|firmware} → Anzeige gibt USB-Anschluss frei
2. Strg-C → Raw-REPL → Watchdog füttern, Summer/LED aus, Board und vorhandenes main.py prüfen (fremdes → Abbruch)
3. Dateien als .tmp übertragen → SHA256 und Syntax auf dem Board prüfen → umbenennen
4. Neustart → warten, bis Test bzw. Firmware mit passender Version antwortet
5. Controller als `Device` speichern → Anzeige verbindet sich

## Verbindungsaufbau USB
1. `"?"` senden → Firmware antwortet mit Zustand + Version → normaler Betrieb
2. Seitenmeldung des Gerätetests → nur mitlesen, nichts senden
3. MicroPython-Prompt → „Controller ohne Firmware“
4. 12 s nichts → alte Firmware vor 1.0.0 → normale Pakete

## Anmeldung
1. Erstes Öffnen → Sprache und Passwort → POST /api/setup → auth.json (Hash, Schlüssel), Cookie
2. POST /api/login → Hash prüfen, Fehlversuche verzögern → signiertes Cookie, 30 Tage
3. Jeder Aufruf unter /api/ → Cookie prüfen, bei POST zusätzlich Origin → sonst 401/403
4. `pbsdisplay -reset-password` → auth.json weg → nächster Besucher legt neu fest

## Webhooks
1. Alle 2 s: Messung mit dem Stand je Webhook (`webhook.json`) vergleichen → neue Ereignisse
2. „Behoben“ erst nach 2 min ohne Ursache; nicht lesbare Werte zählen nicht als behoben
   Zeitplan: letzter Termin noch nicht gemeldet → Statusbericht; verpasste Termine nach dem Start einmal nachholen
3. Platzhalter der Nachricht füllen (Text oder JSON), angehakte Daten anhängen → Warteschlange (höchstens 100) → Stand speichern
4. POST an den Empfänger, je Webhook einzeln und der Reihe nach
5. Fehler → erneut nach 10 s, 1 min, 5 min, dann alle 15 min; nach 24 h oder bei HTTP 400/413/415/422 verwerfen
6. Webseite: GET/POST /api/webhooks, `/copy` (Kopie, ausgeschaltet), `/delete`, `/test` (sendet sofort), `/preview` (fertige Nachricht je Ereignis, sendet nicht), `/fields` (Platzhalter)

## Seiten ordnen
1. GET /api/pages → alle Seiten samt ausgeblendeten
2. Ziehen/Schalter im Browser → POST /api/pages {Order, Hidden} → mit Gemerktem mischen → config.json
3. `arrange()` bei jedem Paket → OLED und Web binnen 2 s

## Update per Klick oder automatisch
1. Dienst fragt beim Start und täglich GitHub `releases` (Fehlschlag: nach 15 min erneut) oder per Knopf → Vergleich → Info-Symbol in der Seitenleiste, Änderungen auf der Update-Seite
2. Klick: POST /api/update/install · automatisch (`AutoUpdate`): gleich nach der Prüfung, zurückgerollte Version nie wieder, fehlgeschlagene nach 12 h → systemd-run `pbsdisplay-update` → eingebettetes `install.sh --from-app --version X.Y.Z`
3. Laden → SHA256 → sichern → ersetzen → Neustart → 12 s stabil, sonst zurück; Stand in update.json
4. Neue Version startet → Display verbunden und Firmware älter → einmal Firmware aufspielen (nach automatischem Update nur mit `AutoFirmware`)

## Deploy
1. Änderung in `CHANGELOG.md` unter „Unveröffentlicht“ (neu/geändert/behoben, je eine Zeile), sonst bricht das Skript ab → `deploy/deploy.sh` → `deploy/package.sh`: Tests, Build X.Y.Z.A, Paket
2. Paket per scp an `HOST` (aus `deploy/.env`) → `install.sh`
3. `install.sh`: Config behalten, Neustart pbsdisplay → is-active

## Release
1. X.Y.Z in `service/main.go`, Punkte aus „Unveröffentlicht“ in Abschnitt `X.Y.Z – Datum` in `CHANGELOG.md`, commit, push
2. `deploy/release.sh` → Tests, Build, Paket, ZIPs, SHA256SUMS → GitHub-Release `vX.Y.Z`
3. `install.sh` ohne Binärdatei daneben → neuestes Release laden → SHA256 prüfen → installieren
