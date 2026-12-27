package main

import "fmt"

// Sprache der Texte auf dem OLED und der Alarme. Schlüssel ist der deutsche Text, er ist zugleich die Vorgabe.
// Nur ASCII und höchstens 32 Zeichen je Zeile (Test: TestDisplayTexts).
const (
	german  = "de"
	english = "en"
)

func validLang(l string) bool { return l == german || l == english }

var englishText = map[string]string{
	// Menü
	"ALARME":                          "ALARMS",
	"ALARM %d/%d":                     "ALARM %d/%d",
	"%d aktiv":                        "%d active",
	"UEBERSICHT":                      "OVERVIEW",
	"CPU-Paket ":                      "CPU package ",
	"STROM":                           "POWER",
	"Server: keine Shelly":            "Server: no Shelly",
	"Energie %.1f kWh  %.0f V":        "Energy %.1f kWh  %.0f V",
	"Shelly nicht erreichbar":         "Shelly not reachable",
	"Last %s  %s Kerne/%s Threads":    "Load %s  %s cores/%s threads",
	"Takt %s von %s GHz":              "Clock %s of %s GHz",
	"Temperatur %s  Paket %s":         "Temperature %s  package %s",
	"ARBEITSSPEICHER":                 "MEMORY",
	"RAM %s: %s von %s":               "RAM %s: %s of %s",
	"Temperatur ":                     "Temperature ",
	"Laufzeit ":                       "Uptime ",
	"Pruefung laeuft":                 "Checking",
	"SPEICHER":                        "STORAGE",
	"%.1f%% belegt":                   "%.1f%% used",
	"%.1f GiB frei":                   "%.1f GiB free",
	"%.2f TiB frei":                   "%.2f TiB free",
	"FEHLT":                           "MISSING",
	"DEAKTIVIERT":                     "DISABLED",
	"%d Stores deaktiviert":           "%d stores disabled",
	"Stores: keine lesbar":            "Stores: none readable",
	"%d Stores, max %.1f%%":           "%d stores, max %.1f%%",
	"%d Stores, %d fehlt":             "%d stores, %d missing",
	"ZFS %d Pools ok":                 "ZFS %d pools ok",
	"L %.1f  S %.1f MB/s":             "R %.1f  W %.1f MB/s",
	"L/S --":                          "R/W --",
	"Fehler Lese %d Schr %d Pruef %d": "Errors read %d write %d sum %d",
	"Fehler L%d S%d P%d Daten %d":     "Errors R%d W%d C%d data %d",
	"%s laeuft":                       "%s running",
	"%s noch %dh%02dm":                "%s, %dh%02dm left",
	"OK, gerade aktiv:":               "OK, running now:",
	"+%d weitere aktiv":               "+%d more running",
	"Aufraeumen":                      "Cleanup",
	"Band":                            "Tape",
	"FEHLER-SCRUB":                    "ERROR SCRUB",
	"BACKUPS":                         "BACKUPS",
	"Tasks nicht lesbar":              "Tasks not readable",
	"FEHLER %d/%d":                    "FAILED %d/%d",
	"Jobs aktiv %d  Backups OK %d":    "Jobs active %d  Backups OK %d",
	"JOB %d/%d":                       "JOB %d/%d",
	"Laeuft seit ":                    "Running for ",
	"Beginn ":                         "Started ",
	"Fehler %d (Backup+Verify)":       "Failed %d (backup+verify)",
	"DATENTRAEGER":                    "DISKS",
	"FEHLER":                          "FAILED",
	"Keine Disks konfiguriert":        "No disks configured",
	"%d Disks, SMART OK %d":           "%d disks, SMART OK %d",
	"max. Temperatur ":                "max. temperature ",
	"KEIN LINK":                       "NO LINK",
	"PASSIV ":                         "STANDBY ",
	"AKTIV ":                          "UP ",
	"%s halb":                         "%s half",
	"NETZ GESAMT":                     "NETWORK TOTAL",
	" von ":                           " of ",
	// Rahmen, gleich in firmware/ui.py
	"1: Anzeigen":      "1: Show",
	"2: Quittieren":    "2: Acknowledge",
	"Keine Verbindung": "No connection",
	// Ersatzanzeige auf der Webseite
	"Warte auf Host":          "Waiting for host",
	"Display nicht verbunden": "Display not connected",
	"Firmware aktualisieren":  "Update the firmware",
	"Anzeige im Web ab 1.1.0": "Web view needs 1.1.0",
	// Alarme
	"CPU Temperatur":             "CPU temperature",
	"RAM voll":                   "RAM full",
	"RAM heiss Modul %s":         "RAM hot module %s",
	"Netzwerkkarte heiss %s":     "Network card hot %s",
	"Netzwerkkarte fehlt %s":     "Network card missing %s",
	"Netzwerkkarte ohne Link %s": "Network card no link %s",
	"System / voll":              "System / full",
	"Store fehlt %s":             "Store missing %s",
	"Store voll %s":              "Store full %s",
	"ZFS Zustand %s":             "ZFS state %s",
	"ZFS voll %s":                "ZFS full %s",
	"ZFS Fehler %s":              "ZFS errors %s",
	"Pool fehlt %s":              "Pool missing %s",
	"Disk fehlt %s":              "Disk missing %s",
	"Disk heiss %s":              "Disk hot %s",
	"Weitere Alarme":             "More alarms",
}

// tr übersetzt einen Text; ohne Eintrag bleibt er deutsch (Test: TestTranslated).
func tr(lang, de string) string {
	if lang == english {
		if s, ok := englishText[de]; ok {
			return s
		}
	}
	return de
}

func trf(lang, de string, a ...interface{}) string { return fmt.Sprintf(tr(lang, de), a...) }
