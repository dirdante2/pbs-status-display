package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestWeb(t *testing.T) {
	b, e := os.ReadFile("config.json")
	if e != nil || json.Unmarshal(b, &state.Config) != nil || !valid(state.Config) {
		t.Fatal("config")
	}
	for _, p := range []string{"/", "/status"} {
		w := httptest.NewRecorder()
		serve(w, httptest.NewRequest("GET", p, nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), "AlarmSeconds") {
			t.Fatal(p)
		}
		if p == "/status" && !json.Valid(w.Body.Bytes()) {
			t.Fatal("status")
		}
		w = httptest.NewRecorder()
		serve(w, httptest.NewRequest("POST", p, nil))
		if w.Code != 405 {
			t.Fatal("post")
		}
	}
}
func TestTasks(t *testing.T) {
	var s Snapshot
	tasks(&s, []byte(`[{"worker-type":"backup"},{"worker_type":"backup","endtime":90,"status":"OK"},{"worker-type":"backup","endtime":20,"status":"ERR"},{"worker-type":"verificationjob","worker-id":"xyz","endtime":95,"status":"ERR"},{"worker-type":"backup","worker-id":"vm","endtime":88,"status":"ERR"}]`), 50)
	if len(s.Alarms) != 2 || s.f.Tasks.Running != 1 || s.f.Tasks.Done != 1 || len(s.f.Tasks.Failed) != 2 {
		t.Fatal(s)
	}
}
func TestTaskAck(t *testing.T) {
	row := []byte(`[{"worker-type":"backup","worker-id":"ack","endtime":95,"status":"ERR"}]`)
	var s Snapshot
	tasks(&s, row, 50)
	if len(s.Alarms) != 1 {
		t.Fatal(s.Alarms)
	}
	notePanel(Panel{Pending: s.Alarms})
	notePanel(Panel{Pending: []string{}})
	s = Snapshot{}
	tasks(&s, row, 50)
	if len(s.Alarms) != 0 || len(s.f.Tasks.Failed) != 1 {
		t.Fatal("quittiert", s.Alarms)
	}
}
func TestWire(t *testing.T) {
	s := Snapshot{Menu: []Menu{{Page: pg("Äabcdefghijklmnopqrstuvwxyz0123456789", "x"), Sub: []Page{pg("S", "1")}}}}
	b, e := wire(s, Config{IdleSeconds: 60, AlarmSeconds: 60, OfflineSeconds: 20})
	if e != nil || string(b) != "[[[\"?abcdefghijklmnopqrstuvwxyz01234\",\"x\",\"\",\"\",[[\"S\",\"1\",\"\",\"\"]]]],[],60,60,20,0]\n" {
		t.Fatal(string(b), e)
	}
	// Platzmangel kürzt Unterseiten vor Hauptseiten
	big := Snapshot{}
	for i := 0; i < 3; i++ {
		m := Menu{Page: pg("M")}
		for j := 0; j < 100; j++ {
			m.Sub = append(m.Sub, pg("SUB", "0123456789012345678901234567890"))
		}
		big.Menu = append(big.Menu, m)
	}
	b, e = wire(big, Config{IdleSeconds: 60, AlarmSeconds: 60, OfflineSeconds: 20})
	var p []json.RawMessage
	var menus [][]json.RawMessage
	if e != nil || len(b) >= 8000 || json.Unmarshal(b, &p) != nil || json.Unmarshal(p[0], &menus) != nil || len(menus) != 3 {
		t.Fatal("kuerzen", len(b), e)
	}
	var pnl Panel
	if json.Unmarshal([]byte(`{"display":true,"blink":true,"pending":["ZFS"],"page":-1,"sub":-1}`), &pnl) != nil || !pnl.Display || !pnl.Blink || pnl.Page != -1 || len(pnl.Pending) != 1 {
		t.Fatal(pnl)
	}
}
func TestMenu(t *testing.T) {
	f := Facts{SlowDone: true, Root: &Store{Name: "/", Pct: 34, Free: "55.0 GiB frei"}, Stores: []Store{{Name: "a", Pct: 50, Free: "1 TiB frei"}, {Name: "b", Missing: true}}, Pools: []Pool{{"a", "ONLINE", "60%", "RESILVER 45.0%", "Fehler Lese 0 Schr 0 Pruef 0"}, {"b", "FEHLT", "", "", ""}}, PoolIO: map[string][2]float64{"a": {12.3e6, 4e6}}, Disks: []Disk{{"ata-X", "OK", "40C"}}, Tasks: &TaskSum{Failed: []string{"Backup vm"}}}
	f.NICs = []NIC{{Name: "enp1s0", Speed: "2.5 Gbit/s", Master: "bond0", In: "1.0", Out: "2.0", Temp: "48C", Up: true, RX: 1.5 * (1 << 40), TX: 2.5 * (1 << 30)}, {Name: "enp2s0", In: "--", Out: "--", Temp: "--", RX: -1, TX: 0}}
	f.Up = "0d 01h 02m"
	m := buildMenu(f, []string{"Pool fehlt b"})
	if n := m[5].Sub; len(n) != 4 || m[5].Title != "NETZ GESAMT" || n[0].Title != "NIC enp1s0 (bond0)" || n[0].Lines[0] != "AKTIV 2.5 Gbit/s" || n[2].Lines[0] != "KEIN LINK" ||
		n[1].Title != "NIC enp1s0 SEIT START" || n[1].Lines[0] != "IN  1.50 TiB" || n[1].Lines[1] != "OUT 2.5 GiB" || n[1].Lines[2] != "seit 0d 01h 02m" ||
		n[3].Lines[0] != "IN  --" || n[3].Lines[1] != "OUT 0.0 MiB" {
		t.Fatal(n)
	}
	if len(m) != 6 || len(m[2].Sub) != 5 || len(m[4].Sub) != 1 || len(m[3].Sub) != 1 || len(m[0].Sub) != 1 || m[0].Title != "ALARME" {
		t.Fatal(m)
	}
	if m[2].Lines[2] != "b FEHLT" || m[4].Sub[0].Lines[0] != "X" || buildMenu(f, nil)[0].Lines[0] != "OK" || m[2].Sub[0].Title != "SYSTEM /" || m[2].Lines[0] != "2 Stores, 1 fehlt  / 34%" || m[2].Sub[3].Title != "ZFS a 60%" || m[2].Sub[3].Lines[0] != "ONLINE  L 12.3  S 4.0 MB/s" || m[2].Sub[3].Lines[1] != "Fehler Lese 0 Schr 0 Pruef 0" || m[2].Sub[3].Lines[2] != "RESILVER 45.0%" {
		t.Fatal(m[2], m[4])
	}
}

func TestScanText(t *testing.T) {
	now := time.Unix(1000, 0)
	got := scanText(scanStats{Function: "RESILVER", State: "SCANNING", ToExamine: 1000, Skipped: 0, Issued: 250, IssuedBytesPerScan: 250, PassStart: 900}, now)
	if got != "RESILVER 25.0% noch 0h05m" {
		t.Fatal(got)
	}
	if g := scanText(scanStats{Function: "RESILVER", State: "FINISHED"}, now); g != "" {
		t.Fatal(g)
	}
}

func TestIgnored(t *testing.T) {
	old := Config{Disks: []string{"/a", "/b"}, Ignored: []string{"/c"}}
	if r := ignoredList(old.Disks, old.Ignored, []string{"/a", "/c"}); !reflect.DeepEqual(r, []string{"/b"}) {
		t.Fatal(r)
	}
}

func TestCheckConfig(t *testing.T) {
	old := Config{Device: "virtuell", Listen: "0.0.0.0:8787", RootFullPercent: 90, PoolFullPercent: 90, RAMPercent: 95, RAMTempC: 70, NICTempC: 80, IdleSeconds: 60, AlarmSeconds: 60, OfflineSeconds: 20, FullPercent: 90, CPUAlarmC: 90, DiskAlarmC: 55, TaskHours: 24}
	if e := checkConfig(old, old); e != nil {
		t.Fatal(e)
	}
	for _, mod := range []func(*Config){
		func(c *Config) { c.Listen = "0.0.0.0:80" },
		func(c *Config) { c.Device = "/etc/passwd" },
		func(c *Config) { c.Device = "/dev/serial/by-id/../../etc/x" },
		func(c *Config) { c.Pools = []string{"a b"} },
		func(c *Config) { c.Disks = []string{"/tmp/x"} },
		func(c *Config) { c.IdleSeconds = 0 },
		func(c *Config) { c.ShellyChannel = -1 },
		func(c *Config) { c.ShellyChannel = 16 },
	} {
		c := old
		mod(&c)
		if checkConfig(c, old) == nil {
			t.Fatal(c)
		}
	}
	c := old
	c.Device = "/dev/serial/by-id/usb-MicroPython_Board-if00"
	if checkConfig(c, old) != nil {
		t.Fatal("by-id")
	}
}

func TestCatalog(t *testing.T) {
	ct := reflect.TypeOf(Config{})
	for _, d := range catalog {
		if d.Field != "" {
			if f, ok := ct.FieldByName(d.Field); !ok || f.Type.Kind() != reflect.Int {
				t.Fatal(d.Field)
			}
		}
	}
}
