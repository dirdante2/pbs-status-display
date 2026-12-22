package main

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
)

//go:embed alarms.html
var alarmsHTML []byte

// AlarmDef beschreibt eine Alarmart: Auslöser, Schwelle (Config-Feld) und Erkennung über den Textanfang.
type AlarmDef struct {
	Name, Trigger, Field, Unit string
	Min, Max                   int
	Prefixes                   []string
}

var catalog = []AlarmDef{
	{"CPU-Temperatur", "heißester Kern (coretemp) erreicht die Schwelle", "CPUAlarmC", "°C", 30, 120, []string{"CPU Temperatur"}},
	{"Arbeitsspeicher voll", "RAM-Belegung ohne ZFS-ARC-Puffer erreicht die Schwelle", "RAMPercent", "%", 1, 100, []string{"RAM voll"}},
	{"Systemplatte / voll", "Belegung von / erreicht die Schwelle", "RootFullPercent", "%", 1, 100, []string{"System / voll"}},
	{"Datastore voll", "Belegung eines PBS-Datastores erreicht die Schwelle", "FullPercent", "%", 1, 100, []string{"Store voll "}},
	{"Datastore fehlt", "Pfad eines PBS-Datastores nicht lesbar", "", "", 0, 0, []string{"Store fehlt "}},
	{"ZFS-Pool voll", "Kapazität eines Pools (zpool list) erreicht die Schwelle", "PoolFullPercent", "%", 1, 100, []string{"ZFS voll "}},
	{"ZFS-Pool nicht ONLINE", "Zustand DEGRADED, FAULTED, SUSPENDED, UNAVAIL …", "", "", 0, 0, []string{"ZFS Zustand "}},
	{"ZFS-Fehler", "Lese-, Schreib-, Prüfsummen- oder Datenfehler größer 0", "", "", 0, 0, []string{"ZFS Fehler "}},
	{"Erwarteter Pool fehlt", "Pool aus den Einstellungen ist nicht importiert", "", "", 0, 0, []string{"Pool fehlt "}},
	{"Laufwerk fehlt", "erwartetes Laufwerk ist nicht vorhanden", "", "", 0, 0, []string{"Disk fehlt "}},
	{"SMART-Fehler", "SMART-Gesamtstatus nicht bestanden", "", "", 0, 0, []string{"SMART "}},
	{"Laufwerk zu heiß", "Laufwerkstemperatur erreicht die Schwelle", "DiskAlarmC", "°C", 20, 90, []string{"Disk heiss "}},
	{"Backup/Verify fehlgeschlagen", "abgeschlossener Task mit Status ungleich OK im Zeitraum, bis quittiert (bis Neustart)", "TaskHours", "h", 1, 8760, []string{"Backup ", "Verify "}},
	{"RAM zu heiß", "Temperatur eines RAM-Moduls (SPD-Sensor) erreicht die Schwelle", "RAMTempC", "°C", 30, 100, []string{"RAM heiss "}},
	{"Netzwerkkarte ohne Link", "überwachte Netzwerkkarte hat keine Verbindung (Kabel, Switch)", "", "", 0, 0, []string{"Netzwerkkarte ohne Link "}},
	{"Netzwerkkarte fehlt", "überwachte Netzwerkkarte ist nicht mehr vorhanden", "", "", 0, 0, []string{"Netzwerkkarte fehlt "}},
	{"Netzwerkkarte zu heiß", "Temperatur einer Netzwerkkarte erreicht die Schwelle", "NICTempC", "°C", 30, 120, []string{"Netzwerkkarte heiss "}},
	{"Verbindung zum Display", "keine Daten vom Dienst länger als die Schwelle", "OfflineSeconds", "s", 6, 600, []string{"USB / Host"}},
}

func serveAlarms(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	c, alarms, lost := state.Config, append([]string{}, state.Alarms...), screen.Lost
	if state.Panel != nil {
		for _, p := range state.Panel.Pending {
			if p == "USB / Host" {
				lost = true
			}
		}
	}
	mu.Unlock()
	if lost {
		alarms = append(alarms, "USB / Host")
	}
	type row struct {
		AlarmDef
		Value  int
		Active []string
	}
	rows := []row{}
	cv := reflect.ValueOf(c)
	for _, d := range catalog {
		x := row{AlarmDef: d, Active: []string{}}
		if d.Field != "" {
			x.Value = int(cv.FieldByName(d.Field).Int())
		}
		for _, a := range alarms {
			for _, p := range d.Prefixes {
				if strings.HasPrefix(a, p) {
					x.Active = append(x.Active, a)
				}
			}
		}
		rows = append(rows, x)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(rows)
}
