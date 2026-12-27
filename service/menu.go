package main

import (
	"fmt"
	"strings"
	"time"
)

// Messwerte für Display und Webseite. Fehlende Werte bleiben "--" bzw. 0 oder -1, je Feld beschrieben.
type Store struct {
	Name    string
	Pct     float64
	Free    float64 // Byte
	Missing bool    // nicht lesbar: Pool ausgefallen oder nicht eingehängt
	Offline bool    // in PBS abgeschaltet, nicht geprüft
}

// Zustände, die der Dienst selbst vergibt; übersetzt wird erst bei der Anzeige.
const (
	missing      = "MISSING"
	diskFailed   = "FAILED"
	storeOffline = "OFFLINE"
)

type Pool struct {
	Name, Health, Cap string // Health: Zustand aus zpool oder missing
	Scan              *Scan  // nur laufender Scrub oder Resilver
	Errors            *PoolErrors
}
type PoolErrors struct{ Read, Write, Sum, Data int64 }
type Scan struct {
	Name string  // SCRUB, RESILVER, ERRORSCRUB
	Pct  float64 // <0 = unbekannt
	Rest int64   // Restzeit in Sekunden, <0 = unbekannt
}
type Disk struct{ ID, Health, Temp string } // Health: OK, diskFailed, missing, "--" oder Stromsparzustand
type NIC struct {
	Name, Speed, Master, In, Out, Temp string
	IPs                                []string // IPv4, bei Bond oder Bridge deren Adresse
	Bond                               string   // im Bond: active oder backup (passiv), sonst leer
	Up, Half                           bool
	RX, TX                             float64 // Byte seit Systemstart, <0 = nicht lesbar
}
type TaskSum struct {
	Running, Done, Fail int
	Failed              []string // "Backup …" oder "Verify …", in beiden Sprachen gleich
}
type Facts struct {
	CPU, Temp, Power, RAM, Iface, IP, In, Out, Up string
	Cores, Threads                                int     // physische Kerne, 0 = unbekannt
	ClockMax, Clock                               float64 // GHz: Höchsttakt und aktueller Mittelwert, 0 = unbekannt
	RAMUsed, RAMTotal, ARCSize, ARCMax            float64 // Byte, 0 = unbekannt
	Stores                                        []Store
	Root                                          *Store
	Pools                                         []Pool
	Disks                                         []Disk
	Tasks                                         *TaskSum
	Active                                        []Activity // gerade laufende Vorgänge, wichtigste zuerst
	PoolIO                                        map[string][2]float64
	RAMTemp, NICTemp                              []Sensor
	NICs                                          []NIC
	Shelly                                        *ShellyValue
	SlowDone                                      bool
	Starting                                      bool          // Startzeit des Dienstes, noch keine Alarme
	Jobs                                          []FinishedJob `json:"-"` // erfolgreich beendete Backups und Prüfungen, nur für Webhooks
}

// Sensor ist eine Temperatur aus hwmon (RAM-Modul mit Nummer, Netzwerkkarte mit Namen).
type Sensor struct {
	Name string
	C    float64
}

// Gesamtleistung des Servers über eine Shelly-Steckdose (Gen2/3, lokale RPC-API), alle 5 s.
type ShellyValue struct {
	W, Wh, V float64
	OK       bool
}

// Page ist eine Bildschirmseite: Titel in der Kopfzeile, drei Zeilen Inhalt. Die ID ist sprachneutral und bleibt
// über Neustarts gleich, daran hängen Reihenfolge und Sichtbarkeit.
type Page struct {
	ID    string
	Title string
	Lines []string
}

// Menu ist eine Hauptseite mit optionalem Untermenü (lang drücken).
type Menu struct {
	Page
	Sub []Page
}

func pg(id, title string, lines ...string) Page {
	for len(lines) < 3 {
		lines = append(lines, "")
	}
	return Page{id, title, lines[:3]}
}

func dash(v string) string {
	if v == "" {
		return "--"
	}
	return v
}

// health übersetzt nur die Zustände des Dienstes, die von ZFS und SMART bleiben.
func health(lang, h string) string {
	switch h {
	case missing:
		return tr(lang, "FEHLT")
	case diskFailed:
		return tr(lang, "FEHLER")
	}
	return h
}

func (s *Scan) text(lang string) string {
	if s == nil {
		return ""
	}
	name := s.Name
	if name == "ERRORSCRUB" {
		name = tr(lang, "FEHLER-SCRUB")
	}
	if s.Pct < 0 {
		return trf(lang, "%s laeuft", name)
	}
	name += fmt.Sprintf(" %.1f%%", s.Pct)
	if s.Rest < 0 {
		return name
	}
	return trf(lang, "%s noch %dh%02dm", name, s.Rest/3600, s.Rest/60%60)
}

func (e *PoolErrors) text(lang string) string {
	switch {
	case e == nil:
		return "--"
	case e.Data > 0:
		return trf(lang, "Fehler L%d S%d P%d Daten %d", e.Read, e.Write, e.Sum, e.Data)
	}
	return trf(lang, "Fehler Lese %d Schr %d Pruef %d", e.Read, e.Write, e.Sum)
}

// buildMenu baut alle Seiten in normaler Reihenfolge; Sortieren und Ausblenden übernimmt arrange().
func buildMenu(f Facts, alarms []Alarm, lang string) []Menu {
	t := func(de string) string { return tr(lang, de) }
	tf := func(de string, a ...interface{}) string { return trf(lang, de, a...) }
	var m []Menu
	// Alarme immer zuerst: Startseite des Displays
	al := Menu{Page: pg("alarme", t("ALARME"), "OK")} // allein: großes Wort
	if f.Starting {
		al = Menu{Page: pg("alarme", t("ALARME"), t("Pruefung laeuft"))}
	} else if len(f.Active) > 0 {
		al.Lines = pg("", "", append([]string{t("OK, gerade aktiv:")}, activityLines(f.Active, 2, lang)...)...).Lines
	}
	if len(alarms) > 0 {
		var sub []Page
		for i, a := range alarms {
			sub = append(sub, pg(fmt.Sprintf("alarme/%d", i+1), tf("ALARM %d/%d", i+1, len(alarms)), a.text(lang)))
		}
		al = Menu{pg("alarme", t("ALARME"), append([]string{tf("%d aktiv", len(alarms)), alarms[0].text(lang)}, activityLines(f.Active, 1, lang)...)...), sub}
	}
	m = append(m, al)
	ramT := "--"
	for _, x := range f.RAMTemp {
		ramT = fmt.Sprintf("%.0fC", x.C)
	}
	pack := t("CPU-Paket ") + dash(f.Power)
	const power = "uebersicht/strom"
	server, strom := pack, pg(power, t("STROM"), t("Server: keine Shelly"), pack)
	if f.Shelly != nil {
		if f.Shelly.OK {
			server = fmt.Sprintf("Server %.1fW  CPU %s", f.Shelly.W, dash(f.Power))
			strom = pg(power, t("STROM"), fmt.Sprintf("Server %.1f W (Shelly)", f.Shelly.W), tf("Energie %.1f kWh  %.0f V", f.Shelly.Wh/1000, f.Shelly.V), pack)
		} else {
			server = "Server --W  CPU " + dash(f.Power)
			strom = pg(power, t("STROM"), t("Shelly nicht erreichbar"), pack)
		}
	}
	m = append(m, Menu{pg("uebersicht", t("UEBERSICHT"), "CPU "+dash(f.CPU)+"  "+count(f.Cores)+"C/"+count(f.Threads)+"T "+ghz(f.ClockMax)+"GHz  "+dash(f.Temp), ramLine(f, ramT, lang), server), []Page{
		pg("uebersicht/cpu", "CPU", tf("Last %s  %s Kerne/%s Threads", dash(f.CPU), count(f.Cores), count(f.Threads)),
			tf("Takt %s von %s GHz", ghz(f.Clock), ghz(f.ClockMax)), tf("Temperatur %s  Paket %s", dash(f.Temp), dash(f.Power))),
		strom,
		pg("uebersicht/ram", t("ARBEITSSPEICHER"), tf("RAM %s: %s von %s", dash(f.RAM), size(f.RAMUsed), size(f.RAMTotal)), "ZFS-ARC "+size(f.ARCSize)+", max "+size(f.ARCMax), t("Temperatur ")+ramT),
		pg("uebersicht/host", "HOST", "IPv4 "+dash(f.IP), t("Laufzeit ")+dash(f.Up)),
	}})

	pending := t("Pruefung laeuft")
	store := Menu{Page: pg("speicher", t("SPEICHER"), pending)}
	if f.SlowDone {
		worst, gone, off := -1.0, 0, 0
		var sub []Page
		root := ""
		if f.Root != nil {
			sub = append(sub, pg("speicher/system", "SYSTEM /", tf("%.1f%% belegt", f.Root.Pct), tf("%.1f GiB frei", f.Root.Free/(1<<30))))
			root = fmt.Sprintf("  / %.0f%%", f.Root.Pct)
		}
		for _, s := range f.Stores {
			id := "speicher/store:" + s.Name
			if s.Missing {
				gone++
				sub = append(sub, pg(id, "STORE "+s.Name, t("FEHLT")))
				continue
			}
			if s.Offline {
				off++
				sub = append(sub, pg(id, "STORE "+s.Name, t("DEAKTIVIERT")))
				continue
			}
			if s.Pct > worst {
				worst = s.Pct
			}
			sub = append(sub, pg(id, "STORE "+s.Name, tf("%.1f%% belegt", s.Pct), tf("%.2f TiB frei", s.Free/(1<<40))))
		}
		bad := []string{}
		scan := ""
		for _, p := range f.Pools {
			id := "speicher/pool:" + p.Name
			// Zeile 1 Zustand + Rate, Zeile 2 Fehler, Zeile 3 nur bei laufendem Scrub/Resilver
			if p.Health == missing {
				sub = append(sub, pg(id, "ZFS "+p.Name, health(lang, p.Health)))
			} else {
				io := t("L/S --")
				if r, ok := f.PoolIO[p.Name]; ok {
					io = tf("L %.1f  S %.1f MB/s", r[0]/1e6, r[1]/1e6)
				}
				sub = append(sub, pg(id, "ZFS "+p.Name+" "+p.Cap, p.Health+"  "+io, p.Errors.text(lang), p.Scan.text(lang)))
			}
			if p.Health != "ONLINE" {
				bad = append(bad, p.Name+" "+health(lang, p.Health))
			}
			if p.Scan != nil && p.Scan.Pct >= 0 {
				scan = p.Name + " " + p.Scan.text(lang)
			}
		}
		l1 := t("Stores: keine lesbar")
		if len(f.Stores) > 0 {
			l1 = tf("%d Stores, max %.1f%%", len(f.Stores), worst)
			if gone > 0 {
				l1 = tf("%d Stores, %d fehlt", len(f.Stores), gone)
			} else if off == len(f.Stores) {
				l1 = tf("%d Stores deaktiviert", off)
			}
		}
		l1 += root
		l2 := tf("ZFS %d Pools ok", len(f.Pools)-len(bad))
		l3 := scan
		if len(bad) > 0 {
			l3 = strings.Join(bad, ", ")
		}
		store = Menu{pg("speicher", t("SPEICHER"), l1, l2, l3), sub}
	}
	m = append(m, store)

	backup := Menu{Page: pg("backups", t("BACKUPS"), pending)}
	if f.SlowDone {
		if f.Tasks == nil {
			backup = Menu{Page: pg("backups", t("BACKUPS"), t("Tasks nicht lesbar"))}
		} else {
			x := f.Tasks
			var sub []Page
			active, now := jobs(f.Active), time.Now()
			for i, a := range active {
				sub = append(sub, pg(fmt.Sprintf("backups/job/%d", i+1), tf("JOB %d/%d", i+1, len(active)), a.label(lang),
					t("Laeuft seit ")+a.runtime(now), t("Beginn ")+time.Unix(a.Start, 0).Format("02.01 15:04:05")))
			}
			for i, v := range x.Failed {
				sub = append(sub, pg(fmt.Sprintf("backups/%d", i+1), tf("FEHLER %d/%d", i+1, len(x.Failed)), v))
			}
			backup = Menu{pg("backups", t("BACKUPS"), tf("Jobs aktiv %d  Backups OK %d", len(active), x.Done), tf("Fehler %d (Backup+Verify)", x.Fail), jobLine(active, now, lang)), sub}
		}
	}
	m = append(m, backup)

	disk := Menu{Page: pg("datentraeger", t("DATENTRAEGER"), pending)}
	if f.SlowDone {
		ok, hot := 0, "--"
		max := -1
		var sub []Page
		for _, d := range f.Disks {
			if d.Health == "OK" {
				ok++
			}
			var c int
			if _, e := fmt.Sscanf(d.Temp, "%dC", &c); e == nil && c > max {
				max, hot = c, d.Temp
			}
			sub = append(sub, pg("datentraeger/"+d.ID, "DISK", strings.TrimPrefix(d.ID, "ata-"), "SMART "+health(lang, d.Health), t("Temperatur ")+d.Temp))
		}
		if len(f.Disks) == 0 {
			disk = Menu{Page: pg("datentraeger", t("DATENTRAEGER"), t("Keine Disks konfiguriert"))}
		} else {
			disk = Menu{pg("datentraeger", t("DATENTRAEGER"), tf("%d Disks, SMART OK %d", len(f.Disks), ok), t("max. Temperatur ")+hot), sub}
		}
	}
	m = append(m, disk)

	var nics []Page
	for _, x := range f.NICs {
		title := "NIC " + x.Name
		if x.Master != "" {
			title += " (" + x.Master + ")"
		}
		link := t("KEIN LINK")
		if x.Up {
			state := t("AKTIV ")
			if x.Bond == "backup" {
				state = t("PASSIV ")
			}
			link = state + dash(x.Speed)
			if x.Half {
				link = tf("%s halb", link)
			}
		}
		nics = append(nics, pg("netz/"+x.Name, title, fmt.Sprintf("%-*s%s", width-len(x.Temp), link, x.Temp), // Temperatur rechtsbündig
			"IN "+x.In+"  OUT "+x.Out+" MB/s", "IN "+traffic(x.RX)+"  OUT "+traffic(x.TX)))
	}
	m = append(m, Menu{pg("netz", t("NETZ GESAMT"), "IPv4 "+dash(f.IP), "IN  "+dash(f.In), "OUT "+dash(f.Out)), nics})

	return m
}

func count(n int) string {
	if n <= 0 {
		return "--"
	}
	return fmt.Sprint(n)
}

func ghz(v float64) string {
	if v <= 0 {
		return "--"
	}
	return fmt.Sprintf("%.1f", v)
}

// traffic: Byte seit Systemstart; <0 = nicht lesbar
func traffic(b float64) string {
	switch {
	case b < 0:
		return "--"
	case b >= 1<<40:
		return fmt.Sprintf("%.2f TiB", b/(1<<40))
	case b >= 1<<30:
		return fmt.Sprintf("%.1f GiB", b/(1<<30))
	}
	return fmt.Sprintf("%.1f MiB", b/(1<<20))
}

// size: Byte als GiB, unter 1 GiB als MiB; 0 = unbekannt
func size(b float64) string {
	switch {
	case b <= 0:
		return "--"
	case b < 1<<30:
		return fmt.Sprintf("%.0f MiB", b/(1<<20))
	}
	return fmt.Sprintf("%.1f GiB", b/(1<<30))
}

// ramLine: RAM-Zeile der Übersicht, höchstens 32 Zeichen. Ohne Sensor entfällt die Temperatur
// (die Unterseite zeigt dann "--").
func ramLine(f Facts, temp, lang string) string {
	arc := strings.NewReplacer(" GiB", "G", " MiB", "M").Replace(size(f.ARCSize))
	total := "--"
	if f.RAMTotal > 0 {
		total = fmt.Sprintf("%.0fG", f.RAMTotal/(1<<30))
	}
	l := "RAM " + dash(f.RAM) + tr(lang, " von ") + total
	if temp != "--" {
		l += "  " + temp
	}
	return l + "  ARC " + arc
}
