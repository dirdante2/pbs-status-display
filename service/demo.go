package main

import (
	"fmt"
	"math"
	"time"
)

// Demo-Modus (-demo): feste Beispieldaten ohne USB, Hardware und PBS-Befehle.
// Für Vorführung und Screenshots. Nach einer Minute schlägt ein Backup fehl, um den Alarmablauf zu zeigen.

var demoMode bool

const demoAlarmAfter = time.Minute

var demoStart = time.Now().Unix()

var demoDisks = []string{
	"/dev/disk/by-id/ata-DEMO_HDD_8TB_SN0001",
	"/dev/disk/by-id/ata-DEMO_HDD_8TB_SN0002",
	"/dev/disk/by-id/nvme-DEMO_SSD_500GB_SN0003",
}

// demoConfig füllt leere Listen der geladenen Konfiguration mit den Demo-Geräten (nur im Speicher).
func demoConfig(c *Config) {
	if c.Device != virtualDevice {
		c.Device = virtualDevice
	}
	if len(c.Disks) == 0 {
		c.Disks = demoDisks
	}
	if len(c.Pools) == 0 {
		c.Pools = []string{"tank"}
	}
	if len(c.NICs) == 0 {
		c.NICs = []string{"enp1s0", "enp2s0"}
	}
}

func demoChoices() map[string][]string {
	return map[string][]string{
		"Disks":      demoDisks,
		"Pools":      {"tank"},
		"Serial":     {"/dev/serial/by-id/usb-MicroPython_Board_in_FS_mode_DEMO-if00", "/dev/serial/by-id/usb-MicroPython_Board_in_FS_mode_DEMO2-if00"},
		"NICs":       {"enp1s0", "enp2s0"},
		"Interfaces": {"bond0"},
	}
}

// demoLoop erneuert alle 2 s den Snapshot mit leicht schwankenden Werten.
func demoLoop() {
	start := time.Now()
	for {
		t := time.Since(start)
		s := demoSnapshot(t)
		mu.Lock()
		state.Snapshot = s
		mu.Unlock()
		time.Sleep(activeEvery)
	}
}

func demoSnapshot(t time.Duration) Snapshot {
	w := math.Sin(t.Seconds() / 7)
	if cfg().Average { // Mittelwert der Schwingung über die letzten 10 s
		w = 0.7 * (math.Cos((t.Seconds()-10)/7) - math.Cos(t.Seconds()/7))
	}
	f := Facts{
		CPU: fmt.Sprintf("%.0f%%", 9+4*w), Cores: 4, Threads: 8, ClockMax: 3.3, Clock: 2.1 + 0.4*w, Temp: "41C", Power: "3.2W", RAM: "38%", RAMUsed: 11.9 * (1 << 30), RAMTotal: 31.3 * (1 << 30), ARCSize: 11.6 * (1 << 30), ARCMax: 15.6 * (1 << 30),
		Iface: "bond0", IP: "192.0.2.10", In: "3.1 MB/s", Out: "0.4 MB/s", Up: "23d 04h 12m",
		Root:   &Store{Name: "/", Pct: 18.4, Free: 48.2 * (1 << 30)},
		Stores: []Store{{Name: "backup", Pct: 61.3, Free: 4.21 * (1 << 40)}, {Name: "offsite", Pct: 37.9, Free: 2.30 * (1 << 40)}},
		Pools: []Pool{{Name: "tank", Health: "ONLINE", Cap: "58%", Errors: &PoolErrors{},
			Scan: &Scan{Name: "SCRUB", Pct: 42.7, Rest: 3*3600 + 18*60}}},
		PoolIO:  map[string][2]float64{"tank": {(140 + 20*w) * 1e6, 2.1e6}},
		Disks:   []Disk{{"ata-DEMO_HDD_8TB_SN0001", "OK", "36C"}, {"ata-DEMO_HDD_8TB_SN0002", "OK", "37C"}, {"nvme-DEMO_SSD_500GB_SN0003", "OK", "44C"}},
		RAMTemp: []Sensor{{"1", 35}},
		NICTemp: []Sensor{{"enp1s0", 52}, {"enp2s0", 49}},
		NICs: []NIC{{Name: "enp1s0", Bond: "backup", IPs: []string{"192.0.2.10"}, Speed: "2.5 Gbit/s", Master: "bond0", In: "0.0", Out: "0.0", Temp: "52C", Up: true, RX: 312 << 20, TX: 4 << 20},
			{Name: "enp2s0", Bond: "active", IPs: []string{"192.0.2.10"}, Speed: "1 Gbit/s", Master: "bond0", In: "3.1", Out: "0.4", Temp: "49C", Up: true, RX: 1.84 * (1 << 40), TX: 212.6 * (1 << 30)}},
		Shelly:   &ShellyValue{W: 37.8 + 1.5*w, Wh: 81234, V: 231, OK: true},
		Tasks:    &TaskSum{Running: 1, Done: 14},
		SlowDone: true,
	}
	f.Active = append([]Activity{{"backup", "vm/101", -1, -1, demoStart - 754}, {"verify", "offsite", -1, -1, demoStart - 4980}}, poolActivity(f.Pools)...)
	s := Snapshot{f: f}
	if t >= demoAlarmAfter {
		a := Alarm{"backup", "vm/101 " + time.Now().Add(-t+demoAlarmAfter).Format("02.01 15:04:05")}
		f.Tasks.Fail, f.Tasks.Failed = 1, []string{a.text(german)}
		if !taskAcked(a.text(german)) {
			s.alarm(a.Code, a.Arg)
		}
	}
	return combine(Snapshot{f: f}, s)
}
