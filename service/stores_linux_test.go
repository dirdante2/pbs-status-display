package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const mountsFixture = `30 1 252:1 / / rw,relatime shared:1 - ext4 /dev/mapper/pbs-root rw
57 34 0:44 / /mnt/datastore/tank rw,relatime shared:51 - zfs tank rw,xattr
58 34 0:45 / /mnt/datastore/two\040b rw,relatime - zfs ssd/data/b rw`

func TestPoolAt(t *testing.T) {
	for path, want := range map[string]string{"/mnt/datastore/tank": "tank", "/mnt/datastore/tank/": "tank", "/mnt/datastore/tank/sub": "tank", "/mnt/datastore/tank2": "", "/mnt/datastore/two b": "ssd", "/x": ""} {
		if got := poolAt(mountsFixture, path); got != want {
			t.Errorf("%s: %q", path, got)
		}
	}
}

func TestCheckStore(t *testing.T) {
	const at = "/mnt/datastore/tank"
	good, bad := usage{50, 1 << 40, true}, usage{}
	for name, x := range map[string]struct {
		path, mode, health string
		u                  usage
		touched            bool
		want               string
	}{
		"online":            {at, "", "ONLINE", good, true, "OK"},
		"degraded":          {at, "", "DEGRADED", good, true, "OK"},
		"suspended":         {at, "", "SUSPENDED", good, false, missing},
		"faulted":           {at, "", "FAULTED", good, false, missing},
		"nicht eingehängt":  {"/mnt/datastore/weg", "", "ONLINE", bad, true, missing},
		"ohne ZFS":          {"/srv/backup", "", "SUSPENDED", good, true, "OK"},
		"deaktiviert":       {at, `type=offline,message="x"`, "SUSPENDED", bad, false, storeOffline},
		"deaktiviert, Text": {at, `message=x,type=offline`, "ONLINE", good, false, storeOffline},
		"read-only":         {at, "type=read-only", "ONLINE", good, true, "OK"},
		"read-only, weg":    {at, "type=read-only", "SUSPENDED", good, false, missing},
	} {
		touched := false
		st := checkStore(datastore{"tank", x.path, x.mode}, mountsFixture, map[string]string{"tank": x.health}, func(string) usage { touched = true; return x.u })
		s := Snapshot{}
		s.f.Stores = []Store{st}
		got, pct := "", false
		for _, f := range fields(Config{TaskHours: 24}, s, Event{}) {
			if f.Key == "store_tank_state" {
				got = f.text()
			}
			pct = pct || f.Key == "store_tank_pct" && f.Value != nil
		}
		if got != x.want || touched != x.touched || pct != (x.want == "OK") {
			t.Errorf("%s: %s, angefasst %v, Belegung %v", name, got, touched, pct)
		}
	}
}

func TestDiskUsage(t *testing.T) {
	d := t.TempDir()
	if diskUsage(d).ok {
		t.Fatal("ohne .chunks")
	}
	os.Mkdir(filepath.Join(d, ".chunks"), 0700)
	if u := diskUsage(d); !u.ok || u.free <= 0 {
		t.Fatal(u)
	}
}

func TestProbeLimit(t *testing.T) {
	p, hang, calls := &prober{open: map[string]bool{}}, make(chan bool), make(chan bool, 9)
	f := func(string) usage { calls <- true; <-hang; return usage{ok: true} }
	for i := 0; i < 3; i++ {
		if p.measure("/a", 10*time.Millisecond, f).ok {
			t.Fatal("hängt, gilt aber als lesbar")
		}
	}
	if len(calls) != 1 {
		t.Fatal("mehrere offene Prüfungen", len(calls))
	}
	close(hang)
	for end := time.Now().Add(2 * time.Second); !p.measure("/a", time.Second, f).ok; time.Sleep(time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("erholt sich nicht")
		}
	}
}

func TestStoreAlarm(t *testing.T) {
	a, now := Alarm{"store_missing", "tank"}, time.Now()
	snap := func(st Store, alarms ...Alarm) Snapshot {
		s := Snapshot{Alarms: alarms}
		s.f.SlowDone, s.f.Stores = true, []Store{st}
		return s
	}
	for _, off := range []bool{true, false} {
		h, types := &hookState{started: true}, []string{}
		step := func(s Snapshot) {
			now = now.Add(time.Hour)
			ev, _ := h.observe(s, Config{TaskHours: 24}, "", now)
			for _, e := range ev {
				types = append(types, e.Type)
			}
		}
		step(snap(Store{Name: "tank", Missing: true}, a))
		step(snap(Store{Name: "tank", Offline: off}))
		step(snap(Store{Name: "tank", Offline: off}))
		want := evAlarm
		if !off {
			want += "," + evResolved
		}
		if got := strings.Join(types, ","); got != want {
			t.Error(off, got)
		}
	}
	s := snap(Store{Name: "tank", Pct: 5, Free: gib})
	s.f.Pools, s.f.Tasks = []Pool{{Name: "tank", Health: "DEGRADED", Cap: "12%"}}, &TaskSum{Done: 20}
	b, _, _ := render(Webhook{Text: "x", Data: []string{"storage", "backups"}}, Config{TaskHours: 24}, s, Event{})
	for _, line := range []string{"Datastore tank Zustand: OK", "ZFS-Pool tank Zustand: DEGRADED", "Backups erfolgreich (24h): 20", "Backups und Prüfungen mit Fehler (24h): 0"} {
		if !strings.Contains(b, line+"\n") && !strings.HasSuffix(b, line) {
			t.Error(line, b)
		}
	}
}
