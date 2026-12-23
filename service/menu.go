package main

import (
	"fmt"
	"strings"
)

// Messwerte, aus denen das Menü gebaut wird. Fehlende Werte bleiben "--".
type Store struct {
	Name    string
	Pct     float64
	Free    string
	Missing bool
}
type Pool struct{ Name, Health, Cap, Scan, Errors string }
type Disk struct{ ID, Health, Temp string }
type NIC struct {
	Name, Speed, Master, In, Out, Temp string
	Up                                 bool
	RX, TX                             float64 // Byte seit Systemstart, <0 = nicht lesbar
}
type TaskSum struct {
	Running, Done, Fail int
	Failed              []string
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
	PoolIO                                        map[string][2]float64
	RAMTemp, NICTemp                              []Sensor
	NICs                                          []NIC
	Shelly                                        *ShellyValue
	SlowDone                                      bool
}

// Sensor ist eine Temperatur aus hwmon (RAM-Module, Netzwerkkarten).
type Sensor struct {
	Name string
	C    float64
}

// Gesamtleistung des Servers über eine Shelly-Steckdose (Gen2/3, lokale RPC-API), alle 5 s.
type ShellyValue struct {
	W, Wh, V float64
	OK       bool
}

// Page ist eine Bildschirmseite: Titel in der Kopfzeile, drei Zeilen Inhalt.
type Page struct {
	Title string
	Lines []string
}

// Menu ist eine Hauptseite mit optionalem Untermenü (lang drücken).
type Menu struct {
	Page
	Sub []Page
}

func pg(title string, lines ...string) Page {
	for len(lines) < 3 {
		lines = append(lines, "")
	}
	return Page{title, lines[:3]}
}

func dash(v string) string {
	if v == "" {
		return "--"
	}
	return v
}

func buildMenu(f Facts, alarms []string) []Menu {
	var m []Menu
	// Alarme immer zuerst: Startseite des Displays
	al := Menu{Page: pg("ALARME", "OK")}
	if len(alarms) > 0 {
		var sub []Page
		for i, a := range alarms {
			sub = append(sub, pg(fmt.Sprintf("ALARM %d/%d", i+1, len(alarms)), a))
		}
		al = Menu{pg("ALARME", fmt.Sprintf("%d aktiv", len(alarms)), alarms[0]), sub}
	}
	m = append(m, al)
	ramT := "--"
	for _, t := range f.RAMTemp {
		ramT = fmt.Sprintf("%.0fC", t.C)
	}
	server, strom := "CPU-Paket "+dash(f.Power), pg("STROM", "Server: keine Shelly", "CPU-Paket "+dash(f.Power))
	if f.Shelly != nil {
		if f.Shelly.OK {
			server = fmt.Sprintf("Server %.1fW  CPU %s", f.Shelly.W, dash(f.Power))
			strom = pg("STROM", fmt.Sprintf("Server %.1f W (Shelly)", f.Shelly.W), fmt.Sprintf("Energie %.1f kWh  %.0f V", f.Shelly.Wh/1000, f.Shelly.V), "CPU-Paket "+dash(f.Power))
		} else {
			server = "Server --W  CPU " + dash(f.Power)
			strom = pg("STROM", "Shelly nicht erreichbar", "CPU-Paket "+dash(f.Power))
		}
	}
	m = append(m, Menu{pg("UEBERSICHT", "CPU "+dash(f.CPU)+"  "+count(f.Cores)+"C/"+count(f.Threads)+"T "+ghz(f.ClockMax)+"GHz  "+dash(f.Temp), ramLine(f, ramT), server), []Page{
		pg("CPU", "Last "+dash(f.CPU)+"  "+count(f.Cores)+" Kerne/"+count(f.Threads)+" Threads",
			"Takt "+ghz(f.Clock)+" von "+ghz(f.ClockMax)+" GHz", "Temperatur "+dash(f.Temp)+"  Paket "+dash(f.Power)),
		strom,
		pg("ARBEITSSPEICHER", "RAM "+dash(f.RAM)+": "+size(f.RAMUsed)+" von "+size(f.RAMTotal), "ZFS-ARC "+size(f.ARCSize)+", max "+size(f.ARCMax), "Temperatur "+ramT),
		pg("HOST", "IPv4 "+dash(f.IP), "Laufzeit "+dash(f.Up)),
	}})

	pending := "Pruefung laeuft"
	store := Menu{Page: pg("SPEICHER", pending)}
	if f.SlowDone {
		worst, missing := -1.0, 0
		var sub []Page
		root := ""
		if f.Root != nil {
			sub = append(sub, pg("SYSTEM /", fmt.Sprintf("%.1f%% belegt", f.Root.Pct), f.Root.Free))
			root = fmt.Sprintf("  / %.0f%%", f.Root.Pct)
		}
		for _, s := range f.Stores {
			if s.Missing {
				missing++
				sub = append(sub, pg("STORE "+s.Name, "FEHLT"))
				continue
			}
			if s.Pct > worst {
				worst = s.Pct
			}
			sub = append(sub, pg("STORE "+s.Name, fmt.Sprintf("%.1f%% belegt", s.Pct), s.Free))
		}
		bad := []string{}
		scan := ""
		for _, p := range f.Pools {
			// Zeile 1 Zustand + Rate, Zeile 2 Fehler, Zeile 3 nur bei laufendem Scrub/Resilver
			if p.Health == "FEHLT" {
				sub = append(sub, pg("ZFS "+p.Name, p.Health))
			} else {
				io := "L/S --"
				if r, ok := f.PoolIO[p.Name]; ok {
					io = fmt.Sprintf("L %.1f  S %.1f MB/s", r[0]/1e6, r[1]/1e6)
				}
				sub = append(sub, pg("ZFS "+p.Name+" "+p.Cap, p.Health+"  "+io, dash(p.Errors), p.Scan))
			}
			if p.Health != "ONLINE" {
				bad = append(bad, p.Name+" "+p.Health)
			}
			if strings.Contains(p.Scan, "%") {
				scan = p.Name + " " + p.Scan
			}
		}
		l1 := "Stores: keine lesbar"
		if len(f.Stores) > 0 {
			l1 = fmt.Sprintf("%d Stores, max %.1f%%", len(f.Stores), worst)
			if missing > 0 {
				l1 = fmt.Sprintf("%d Stores, %d fehlt", len(f.Stores), missing)
			}
		}
		l1 += root
		l2 := fmt.Sprintf("ZFS %d Pools ok", len(f.Pools)-len(bad))
		l3 := scan
		if len(bad) > 0 {
			l3 = strings.Join(bad, ", ")
		}
		store = Menu{pg("SPEICHER", l1, l2, l3), sub}
	}
	m = append(m, store)

	backup := Menu{Page: pg("BACKUPS", pending)}
	if f.SlowDone {
		if f.Tasks == nil {
			backup = Menu{Page: pg("BACKUPS", "Tasks nicht lesbar")}
		} else {
			t := f.Tasks
			var sub []Page
			for i, x := range t.Failed {
				sub = append(sub, pg(fmt.Sprintf("FEHLER %d/%d", i+1, len(t.Failed)), x))
			}
			backup = Menu{pg("BACKUPS", fmt.Sprintf("Aktiv %d  OK %d", t.Running, t.Done), fmt.Sprintf("Fehler %d (Backup+Verify)", t.Fail)), sub}
		}
	}
	m = append(m, backup)

	disk := Menu{Page: pg("DATENTRAEGER", pending)}
	if f.SlowDone {
		ok, hot := 0, "--"
		max := -1
		var sub []Page
		for _, d := range f.Disks {
			if d.Health == "OK" {
				ok++
			}
			var t int
			if _, e := fmt.Sscanf(d.Temp, "%dC", &t); e == nil && t > max {
				max, hot = t, d.Temp
			}
			sub = append(sub, pg("DISK", strings.TrimPrefix(d.ID, "ata-"), "SMART "+d.Health, "Temperatur "+d.Temp))
		}
		if len(f.Disks) == 0 {
			disk = Menu{Page: pg("DATENTRAEGER", "Keine Disks konfiguriert")}
		} else {
			disk = Menu{pg("DATENTRAEGER", fmt.Sprintf("%d Disks, SMART OK %d", len(f.Disks), ok), "max. Temperatur "+hot), sub}
		}
	}
	m = append(m, disk)

	var nics []Page
	for _, x := range f.NICs {
		title := "NIC " + x.Name
		if x.Master != "" {
			title += " (" + x.Master + ")"
		}
		link := "KEIN LINK"
		if x.Up {
			link = "AKTIV " + dash(x.Speed)
		}
		nics = append(nics, pg(title, fmt.Sprintf("%-*s%s", 32-len(x.Temp), link, x.Temp), // Temperatur rechtsbündig, 32 Zeichen je Zeile
			"IN "+x.In+"  OUT "+x.Out+" Mb/s", "IN "+traffic(x.RX)+"  OUT "+traffic(x.TX)))
	}
	m = append(m, Menu{pg("NETZ GESAMT", "IPv4 "+dash(f.IP), "IN  "+dash(f.In), "OUT "+dash(f.Out)), nics})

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
func ramLine(f Facts, temp string) string {
	arc := strings.NewReplacer(" GiB", "G", " MiB", "M").Replace(size(f.ARCSize))
	total := "--"
	if f.RAMTotal > 0 {
		total = fmt.Sprintf("%.0fG", f.RAMTotal/(1<<30))
	}
	l := "RAM " + dash(f.RAM) + " von " + total
	if temp != "--" {
		l += "  " + temp
	}
	return l + "  ARC " + arc
}
