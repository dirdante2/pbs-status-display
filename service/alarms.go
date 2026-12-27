package main

import (
	"reflect"
	"slices"
	"sort"
	"strings"
)

// Alarm ist sprachneutral. Den Text dazu bildet text() für das Display; dort ist der Text zugleich die Kennung
// des Alarms, die deutschen Texte müssen deshalb gleich bleiben (sonst meldet das Display sie als neu).
type Alarm struct {
	Code string
	Arg  string `json:",omitempty"`
}

const lostCode, moreCode = "link", "more"

// alarmText: Text je Code. Backup, Verify, SMART und USB / Host heißen in beiden Sprachen gleich.
var alarmText = map[string]string{
	"cpu_temp": "CPU Temperatur", "ram_full": "RAM voll", "ram_hot": "RAM heiss Modul %s",
	"nic_hot": "Netzwerkkarte heiss %s", "nic_missing": "Netzwerkkarte fehlt %s", "nic_link": "Netzwerkkarte ohne Link %s",
	"root_full": "System / voll", "store_missing": "Store fehlt %s", "store_full": "Store voll %s",
	"pool_state": "ZFS Zustand %s", "pool_full": "ZFS voll %s", "pool_error": "ZFS Fehler %s", "pool_missing": "Pool fehlt %s",
	"disk_missing": "Disk fehlt %s", "disk_hot": "Disk heiss %s", "smart": "SMART %s",
	"backup": "Backup %s", "verify": "Verify %s", lostCode: lostAlarm, moreCode: "Weitere Alarme",
}

func (a Alarm) text(lang string) string {
	t := tr(lang, alarmText[a.Code])
	return strings.Replace(t, "%s", a.Arg, 1)
}

func (a Alarm) task() bool { return a.Code == "backup" || a.Code == "verify" }

// parseAlarm ist die Umkehrung von text() für Rückmeldungen des Displays, gleich in welcher Sprache.
func parseAlarm(s string) (Alarm, bool) {
	for code, de := range alarmText {
		for _, l := range []string{german, english} {
			pre, _, arg := strings.Cut(tr(l, de), "%s")
			if !arg && s == pre {
				return Alarm{Code: code}, true
			}
			if arg && strings.HasPrefix(s, pre) && len(s) > len(pre) {
				return Alarm{code, s[len(pre):]}, true
			}
		}
	}
	return Alarm{}, false
}

func sortAlarms(a []Alarm) {
	sort.SliceStable(a, func(i, j int) bool { return a[i].text(german) < a[j].text(german) })
}

// poolDead: Der Pool liefert keine Daten mehr. DEGRADED ist noch lesbar.
func poolDead(health string) bool {
	return health == "SUSPENDED" || health == "FAULTED" || health == "UNAVAIL"
}

// covered: a ist nur die Folge eines schwereren Alarms und wird nicht eigens gemeldet. Disk, Pool und Datastore bleiben
// nebeneinander stehen: Erst zusammen zeigen sie, was ein Laufwerksausfall anrichtet.
func covered(a Alarm, s Snapshot) bool {
	for _, x := range s.Alarms {
		switch {
		case x.Code == "store_missing" && a.task():
			// Arg: "store:vm/101 02.01 15:04:05" oder "store 02.01 15:04:05"
			if rest, ok := strings.CutPrefix(a.Arg, x.Arg); ok && (strings.HasPrefix(rest, ":") || strings.HasPrefix(rest, " ")) {
				return true
			}
		case x.Code == "pool_state" && poolOf(x) == a.Arg && a.Code == "pool_full":
			if poolDead(strings.TrimPrefix(x.Arg, a.Arg+" ")) {
				return true
			}
		case x.Code == "pool_state" && poolOf(x) == a.Arg && a.Code == "pool_error":
			// beschädigte Daten sind mehr als eine Folge des Zustands und bleiben sichtbar
			return !slices.ContainsFunc(s.f.Pools, func(p Pool) bool { return p.Name == a.Arg && p.Errors != nil && p.Errors.Data > 0 })
		}
	}
	return false
}

const maxAlarms = 50 // so viele Alarme gehen höchstens an das Display

// limitAlarms kürzt für das Display: Backup-/Verify-Fehler zuletzt berücksichtigen, damit viele davon keinen
// Hardwarealarm verdrängen. omitted sind die weggelassenen, ein Sammeleintrag steht für sie.
func limitAlarms(all []Alarm) (send, omitted []Alarm) {
	if len(all) <= maxAlarms {
		return all, nil
	}
	var tasks []Alarm
	for _, a := range all {
		if a.task() {
			tasks = append(tasks, a)
		} else {
			send = append(send, a)
		}
	}
	list := append(append([]Alarm{}, send...), tasks...)
	send = append([]Alarm{}, list[:maxAlarms]...)
	sortAlarms(send)
	return append(send, Alarm{Code: moreCode}), list[maxAlarms:]
}

// AlarmDef beschreibt eine Alarmart: Gruppe, Schwelle (Config-Feld) und zugehörige Codes. Name und Auslöser stehen in
// web/i18n unter "alarmtype.<ID>".
type AlarmDef struct {
	ID, Group, Field, Unit string
	Min, Max               int
	Codes                  []string `json:"-"`
}

var catalog = []AlarmDef{
	{"cpu_temp", "server", "CPUAlarmC", "°C", 30, 120, []string{"cpu_temp"}},
	{"ram_full", "server", "RAMPercent", "%", 1, 100, []string{"ram_full"}},
	{"ram_hot", "server", "RAMTempC", "°C", 30, 100, []string{"ram_hot"}},
	{"root_full", "server", "RootFullPercent", "%", 1, 100, []string{"root_full"}},
	{"store_full", "storage", "FullPercent", "%", 1, 100, []string{"store_full"}},
	{"store_missing", "storage", "", "", 0, 0, []string{"store_missing"}},
	{"pool_full", "storage", "PoolFullPercent", "%", 1, 100, []string{"pool_full"}},
	{"pool_state", "storage", "", "", 0, 0, []string{"pool_state"}},
	{"pool_error", "storage", "", "", 0, 0, []string{"pool_error"}},
	{"pool_missing", "storage", "", "", 0, 0, []string{"pool_missing"}},
	{"task", "backups", "TaskHours", "h", 1, 8760, []string{"backup", "verify"}},
	{"disk_hot", "disks", "DiskAlarmC", "°C", 20, 90, []string{"disk_hot"}},
	{"disk_missing", "disks", "", "", 0, 0, []string{"disk_missing"}},
	{"smart", "disks", "", "", 0, 0, []string{"smart"}},
	{"nic_link", "network", "", "", 0, 0, []string{"nic_link"}},
	{"nic_missing", "network", "", "", 0, 0, []string{"nic_missing"}},
	{"nic_hot", "network", "NICTempC", "°C", 30, 120, []string{"nic_hot"}},
	{"link", "display", "OfflineSeconds", "s", 6, 600, []string{lostCode}},
}

// AlarmState ist ein Alarm für die Webseite: Active = Ursache besteht, Pending = am Display noch nicht bestätigt.
type AlarmState struct {
	Alarm
	Active, Pending bool
}

// alarmStates führt aktive und unbestätigte Alarme zusammen. Aufruf nur mit mu.
func alarmStates() []AlarmState {
	r := []AlarmState{}
	at := map[string]int{}
	add := func(a Alarm, active, pending bool) {
		k := a.Code + " " + ascii(a.Arg) // das Display kennt nur ASCII
		i, ok := at[k]
		if !ok {
			i = len(r)
			at[k] = i
			r = append(r, AlarmState{Alarm: a})
		}
		r[i].Active = r[i].Active || active
		r[i].Pending = r[i].Pending || pending
	}
	for _, a := range state.Alarms {
		add(a, true, false)
	}
	lost := screen.Lost && state.Config.Device == virtualDevice
	if state.Panel != nil {
		for _, p := range state.Panel.Pending {
			if a, ok := parseAlarm(p); ok && a.Code != moreCode {
				add(a, a.Code == lostCode && lost, true)
			}
		}
	}
	return r
}

type alarmRow struct {
	AlarmDef
	Value  int
	Active []AlarmState
}

func alarmRows(c Config, states []AlarmState) []alarmRow {
	rows := []alarmRow{}
	cv := reflect.ValueOf(c)
	for _, d := range catalog {
		x := alarmRow{AlarmDef: d, Active: []AlarmState{}}
		if d.Field != "" {
			x.Value = int(cv.FieldByName(d.Field).Int())
		}
		for _, a := range states {
			for _, code := range d.Codes {
				if a.Code == code {
					x.Active = append(x.Active, a)
				}
			}
		}
		rows = append(rows, x)
	}
	return rows
}
