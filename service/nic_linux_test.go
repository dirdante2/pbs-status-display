package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// Karte im Bond, der Bond in einer Bridge: Es zählt die nächste Adresse nach oben.
func TestNicIPs(t *testing.T) {
	root := t.TempDir()
	for name, master := range map[string]string{"nic0": "bond0", "bond0": "vmbr0", "vmbr0": "", "nic1": "bond0", "nic2": "", "loop": "loop"} {
		if os.Mkdir(filepath.Join(root, name), 0755) != nil || master != "" && os.Symlink("../"+master, filepath.Join(root, name, "master")) != nil {
			t.Fatal(name)
		}
	}
	addrs := func(n string) ([]string, error) {
		if r := map[string][]string{"vmbr0": {"192.0.2.1", "192.0.2.2"}, "nic1": {"192.0.2.9"}}[n]; r != nil {
			return r, nil
		}
		return nil, errors.New("keine")
	}
	for name, want := range map[string][]string{"nic0": {"192.0.2.1", "192.0.2.2"}, "nic1": {"192.0.2.9"}, "nic2": nil, "loop": nil} {
		if g := nicIPs(root, name, addrs); !reflect.DeepEqual(g, want) {
			t.Error(name, g)
		}
	}
}

// Im Bond zeigt das Display, welche Karte arbeitet; ohne Verbindung zählt nur das.
func TestNicRole(t *testing.T) {
	m := buildMenu(Facts{NICs: []NIC{{Name: "a", Up: true, Bond: "backup", Speed: "1 Gbit/s"}, {Name: "b", Up: true, Bond: "active", Speed: "1 Gbit/s"}, {Name: "c", Bond: "backup"}}}, nil, german)
	for i, want := range []string{"PASSIV 1 Gbit/s", "AKTIV 1 Gbit/s", "KEIN LINK"} {
		if g := strings.TrimSpace(m[len(m)-1].Sub[i].Lines[0]); g != want {
			t.Error(g)
		}
	}
}

func TestLinkLost(t *testing.T) {
	start := time.Now()
	type step struct {
		sec  int
		up   bool
		want bool
	}
	for name, steps := range map[string][]step{
		"Hochfahren":        {{0, false, false}, {4, true, false}, {60, true, false}},
		"Kabel fehlt":       {{0, false, false}, {28, false, false}, {30, false, true}, {90, false, true}, {92, true, false}},
		"kurz weg":          {{0, true, false}, {2, false, false}, {10, true, false}, {12, false, false}, {40, false, false}},
		"Messung je Minute": {{0, true, false}, {60, false, false}, {120, false, true}},
	} {
		w := linkWatch{}
		for _, s := range steps {
			if g := w.lost("nic", s.up, start.Add(time.Duration(s.sec)*time.Second)); g != s.want {
				t.Error(name, s, g)
			}
		}
	}
}

// In der ersten Minute nach dem Start gibt es keinen Alarm, weder am Display noch im Web oder per Webhook.
func TestSettle(t *testing.T) {
	for _, c := range []struct {
		age   time.Duration
		ready bool
	}{{3 * time.Second, false}, {59 * time.Second, false}, {60 * time.Second, true}} {
		s := combine(Snapshot{Alarms: []Alarm{{"nic_link", "nic2"}}}, Snapshot{Alarms: []Alarm{{"store_missing", "main"}}})
		s.f.SlowDone = true
		settle(&s, c.age)
		if ready(s) != c.ready || (len(s.Alarms) == 2) != c.ready {
			t.Error(c.age, s.Alarms)
		}
		if ok := strings.Contains(strings.Join(buildMenu(s.f, s.Alarms, german)[0].Lines, " "), "Pruefung laeuft"); ok == c.ready {
			t.Error(c.age, "Startseite")
		}
	}
	if ready(Snapshot{}) {
		t.Error("ohne Messung")
	}
}
