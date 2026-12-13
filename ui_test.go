package main

import (
	"reflect"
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
	u.update(50, []string{"SMART"})
	ok(u.state(60).Buzzer && u.state(60).Display, "alarm")
	u.press(60, c, true)
	ok(len(u.Pending) > 0 && !u.Armed, "lang im alarm")
	u.press(61, c, false)
	ok(u.Armed, "armed")
	u.press(62, c, false)
	ok(len(u.Pending) == 0 && at(u, 0, -1), "quittiert")
	u.update(63, []string{"SMART"})
	ok(len(u.Pending) == 0, "kein neuer")
	u.update(64, []string{"SMART", "ZFS"})
	u.press(65, c, false)
	ok(u.Armed, "zfs")
	u.update(66, []string{"CPU"})
	ok(!u.Armed && reflect.DeepEqual(u.pending(), []string{"CPU", "ZFS"}), "cpu")
	u.press(67, c, false)
	u.update(127, nil)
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
	v.update(4, []string{"Pool fehlt zfs-hdd"})
	l = v.lines(5, 5, m, false)
	ok(strings.HasPrefix(l[0], "ALARM") && strings.HasSuffix(l[0], "1/1 !1") && l[1] == "Pool fehlt zfs-hdd" && l[3] == "1: Anzeigen", "alarm")
	v.press(6, c2, false)
	ok(v.lines(7, 7, m, false)[3] == "2: Quittieren", "quittieren")
	v.press(8, c2, false)
	ok(strings.HasSuffix(v.lines(9, 9, m, false)[0], "1/2 !1"), "anzahl")
	ok(strings.HasPrefix(v.lines(9, 9, m, true)[0], "PBS OFFLINE"), "offline")
	g := newUI()
	g.press(0, []int{0}, false)
	ok(reflect.DeepEqual(g.lines(1, 1, []VMenu{{Main: []string{"ALARME", "OK", "", ""}}}, false), []string{"ALARME" + strings.Repeat(" ", 23) + "1/1", "OK"}), "gross")
	long := newUI()
	long.update(0, []string{strings.Repeat("x", 50)})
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
	h.update(0, []string{lostAlarm})
	h.hold(0, true)
	for _, n := range []int64{100, 5000, 99999} {
		h.update(n, []string{lostAlarm})
		h.hold(n, true)
		if st := h.state(n); !st.Buzzer || !st.Display {
			t.Fatal(n)
		}
	}
	h.update(100000, nil)
	h.hold(100000, false)
	if h.state(100000).Buzzer || len(h.Pending) == 0 {
		t.Fatal("daten zurück")
	}
	q := newUI()
	q.update(0, []string{lostAlarm})
	q.hold(0, true)
	q.press(1, []int{0}, false)
	q.press(2, []int{0}, false)
	q.update(3, []string{lostAlarm})
	q.hold(3, true)
	if len(q.Pending) != 0 || q.state(100000).Buzzer {
		t.Fatal("quittiert")
	}
}
