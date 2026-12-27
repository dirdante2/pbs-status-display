package main

import (
	"encoding/json"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// Gleiche Fälle wie firmware/test_ui.py, damit Go und Firmware übereinstimmen.
func TestUI(t *testing.T) {
	ok := func(c bool, m string) {
		t.Helper()
		if !c {
			t.Fatal(m)
		}
	}
	at := func(u *UI, p, s int) bool { return u.Page == p && u.Sub == s }
	c := []int{0, 3, 0}
	u := newUI()
	u.IdleMs, u.DurationMs = 30, 60
	ok(!u.state(0).Display, "start")
	u.press(0, c, false)
	ok(at(u, 0, -1), "wecken")
	u.press(1, c, false)
	ok(u.Page == 1, "weiter")
	u.press(2, c, true)
	ok(u.Sub == 0, "untermenü")
	for i, s := range []int{1, 2, 0} {
		u.press(int64(3+i), c, false)
		ok(at(u, 1, s), "unterseiten")
	}
	u.press(6, c, true)
	ok(at(u, 1, -1), "zurück")
	u.press(7, c, false)
	ok(u.Page == 2, "seite 3")
	u.press(8, c, true)
	ok(at(u, 2, -1), "ohne untermenü")
	u.press(9, c, false)
	ok(u.Page == 0, "rund")
	ok(!u.state(39).Display, "leerlauf")
	u.press(40, c, false)
	ok(at(u, 0, -1), "wecken 2")
	u.press(41, c, true)
	ok(u.Sub == -1, "seite 1 ohne sub")
	u.update(50, []string{"SMART"}, false)
	ok(u.state(60).Buzzer && u.state(60).Display, "alarm")
	u.press(60, c, true)
	ok(len(u.Pending) > 0 && !u.Armed, "lang im alarm")
	u.press(61, c, false)
	ok(u.Armed, "armed")
	u.press(62, c, false)
	ok(len(u.Pending) == 0 && at(u, 0, -1), "quittiert")
	u.update(63, []string{"SMART"}, false)
	ok(len(u.Pending) == 0, "kein neuer")
	u.update(64, []string{"SMART", "ZFS"}, false)
	u.press(65, c, false)
	ok(u.Armed, "zfs")
	u.update(66, []string{"CPU"}, false)
	ok(!u.Armed && reflect.DeepEqual(u.pending(), []string{"CPU", "ZFS"}), "cpu")
	u.press(67, c, false)
	u.update(127, nil, false)
	ok(!u.Armed && len(u.Pending) > 0, "ablauf")
	u.press(128, c, false)
	u.press(129, c, false)
	ok(len(u.Pending) == 0, "zweimal")

	m := []VMenu{{Main: []string{"A", "a1", "a2", "a3"}}, {Main: []string{"B", "b1", "b2", "b3"}, Subs: [][]string{{"S1", "x", "y", "z"}, {"S2", "", "", ""}}}}
	c2 := counts(m)
	v := newUI()
	ok(v.lines(0, 0, m, false) == nil, "aus")
	v.press(0, c2, false)
	l := v.lines(1, 1, m, false)
	ok(reflect.DeepEqual(l, []string{"A" + strings.Repeat(" ", 28) + "1/2", "a1", "a2", "a3"}), "kopf")
	v.press(1, c2, false)
	ok(v.lines(2, 2, m, false)[0] == "B >"+strings.Repeat(" ", 26)+"2/2", "kopf sub")
	v.press(2, c2, true)
	ok(reflect.DeepEqual(v.lines(3, 3, m, false), []string{"S1" + strings.Repeat(" ", 25) + "2>1/2", "x", "y", "z"}), "unterseite")
	v.fit([]int{0, 1})
	ok(v.Sub == 0, "fit")
	v.fit([]int{0, 0})
	ok(v.Sub == -1, "fit leer")
	v.update(4, []string{"Pool fehlt zfs-hdd"}, false)
	l = v.lines(5, 5, m, false)
	ok(strings.HasPrefix(l[0], "ALARM") && strings.HasSuffix(l[0], " \x041 1/1") && l[1] == "Pool fehlt zfs-hdd" && l[3] == "1: Anzeigen", "alarm")
	v.press(6, c2, false)
	ok(v.lines(7, 7, m, false)[3] == "2: Quittieren", "quittieren")
	v.press(8, c2, false)
	ok(strings.HasSuffix(v.lines(9, 9, m, false)[0], " \x041 1/2"), "anzahl")
	ok(strings.HasPrefix(v.lines(9, 9, m, true)[0], "PBS OFFLINE"), "offline")
	g := newUI()
	g.press(0, []int{0}, false)
	ok(reflect.DeepEqual(g.lines(1, 1, []VMenu{{Main: []string{"ALARME", "OK", "", ""}}}, false), []string{"ALARME" + strings.Repeat(" ", 23) + "1/1", "OK"}), "gross")
	i := newUI()
	i.press(0, c2, false)
	i.Jobs = "sb"
	ok(i.lines(1, 1, m, false)[0] == "A"+strings.Repeat(" ", 25)+"\x01\x03 1/2", "symbole")
	i.update(2, []string{"ZFS", "CPU"}, false)
	i.press(3, c2, false)
	ok(strings.HasSuffix(i.lines(4, 4, m, false)[0], " \x01\x03 \x042 1/2"), "symbole im alarm")
	ok(strings.HasSuffix(i.lines(4, 4, m, true)[0], "  1/2"), "veraltet: keine jobs")
	i.press(5, c2, false)
	l = i.lines(6, 6, []VMenu{{Main: []string{strings.Repeat("X", 32), "a", "b", "c"}}}, false)
	ok(len(l[0]) == 32 && strings.HasSuffix(l[0], "X \x01\x03 \x042 1/1"), "langer titel")
	long := newUI()
	long.update(0, []string{strings.Repeat("x", 50)}, false)
	ok(len(long.lines(1, 3999, m, false)[1]) == 32, "laufschrift")
}

func TestParseMenus(t *testing.T) {
	m, ok := parseMenus([]byte(`[["A","1","2","3",[]],["B","","","",[["S","x","y","z"]]]]`))
	if !ok || len(m) != 2 || len(m[1].Subs) != 1 {
		t.Fatal(m)
	}
	for _, bad := range []string{`[]`, `[["A","1","2",[]]]`, `[["A","1","2","3",[["S","x"]]]]`, `[["A",1,"2","3",[]]]`} {
		if _, ok := parseMenus([]byte(bad)); ok {
			t.Fatal(bad)
		}
	}
}

func TestLED(t *testing.T) {
	if ledLevel(0, true, true) != 1 || ledLevel(200, true, true) != 0 || ledLevel(0, false, true) != 0 || ledLevel(2000, false, true) != 1 || ledLevel(2000, false, false) != 0 {
		t.Fatal("led")
	}
	if v := ledLevel(1000, false, true); v <= 0 || v >= 1 {
		t.Fatal(v)
	}
}

func TestHold(t *testing.T) {
	h := newUI()
	h.DurationMs = 60
	h.update(0, []string{lostAlarm}, false)
	h.hold(0, true)
	for _, n := range []int64{30, 100, 5000, 99999} {
		h.update(n, []string{lostAlarm}, false)
		h.hold(n, true)
		if st := h.state(n); !st.Buzzer || st.Display != (n < 60) {
			t.Fatal(n)
		}
	}
	h.press(99999, []int{0}, false)
	if st := h.state(99999); !st.Display || !st.Buzzer || !st.Confirm {
		t.Fatal("1. Druck zeigt nur an")
	}
	h.update(100000, nil, false)
	h.hold(100000, false)
	if h.state(100000).Buzzer || len(h.Pending) == 0 {
		t.Fatal("daten zurück")
	}
	// nach 10 min still, ein neuer Ausfall piept wieder
	l := newUI()
	l.DurationMs = 60
	for _, x := range []struct {
		at       int64
		lost, on bool
	}{{0, true, true}, {599999, true, true}, {601000, true, false}, {9999999, true, false}, {10000000, false, false}, {10000001, true, true}} {
		var a []string
		if x.lost {
			a = []string{lostAlarm}
		}
		l.update(x.at, a, false)
		l.hold(x.at, x.lost)
		if l.state(x.at).Buzzer != x.on || len(l.Pending) == 0 {
			t.Fatal(x)
		}
	}
	q := newUI()
	q.update(0, []string{lostAlarm}, false)
	q.hold(0, true)
	q.press(1, []int{0}, false)
	q.press(2, []int{0}, false)
	q.update(3, []string{lostAlarm}, false)
	q.hold(3, true)
	if len(q.Pending) != 0 || q.state(100000).Buzzer {
		t.Fatal("quittiert")
	}
}

// Die Symbole müssen auf OLED und Webseite gleich aussehen, und das Paket muss die laufenden Arten nennen.
func TestIcons(t *testing.T) {
	re := regexp.MustCompile(`"([0-9a-f]{16})"|'([0-9a-f]{16})'`)
	find := func(path string) (r []string) {
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			r = append(r, m[1]+m[2])
		}
		return r
	}
	if a, b := find("../firmware/ui.py"), find("web/js/display.js"); len(a) != 4 || !reflect.DeepEqual(a, b) {
		t.Fatal(a, b)
	}
	s := Snapshot{}
	s.f.Active = []Activity{{Kind: "sync"}, {Kind: "gc"}, {Kind: "backup"}, {Kind: "backup"}}
	b, e := wire(s, Config{IdleSeconds: 60, AlarmSeconds: 60, OfflineSeconds: 20})
	var pkt []any
	if e != nil || json.Unmarshal(b, &pkt) != nil || len(pkt) != 8 || pkt[7] != "bs" {
		t.Fatal(e, string(b))
	}
}

// Host weg: nur der Verbindungsalarm, danach meldet sich nicht Quittiertes neu und bleibt hörbar.
func TestLostOnly(t *testing.T) {
	u := newUI()
	u.DurationMs = 60
	u.update(0, []string{"ZFS"}, false)
	u.press(1, []int{0}, false)
	u.press(2, []int{0}, false) // quittiert
	all := []string{"ZFS", "Disk fehlt x", "Netzwerkkarte ohne Link y"}
	u.update(3, all, false)
	for _, n := range []int64{100, 200} {
		u.update(n, all, true)
		u.hold(n, true)
		if p := u.pending(); len(p) != 1 || p[0] != lostAlarm || u.count(true) != 1 {
			t.Fatal(p, u.count(true))
		}
	}
	u.update(300, all, false)
	u.hold(300, false)
	if u.Pending["ZFS"] || !u.Pending["Disk fehlt x"] || !u.state(300).Buzzer {
		t.Fatal(u.pending())
	}
}
