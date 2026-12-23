package main

import (
	"math"
	"testing"
	"time"
)

func TestSmoother(t *testing.T) {
	m, t0 := smoother{}, time.Now()
	var f Facts
	for i := 0; i <= 20; i++ { // alle 2 s, 0 bis 40 s: im Fenster liegen die letzten zehn Werte
		raw := map[string][2]float64{"tank": {float64(i), 1}}
		f = Facts{Clock: float64(i + 1), Shelly: &ShellyValue{W: float64(10 * i), Wh: 5, OK: true}, PoolIO: raw}
		m.apply(&f, true, t0.Add(time.Duration(2*i)*time.Second))
		if raw["tank"][0] != float64(i) {
			t.Fatal("Messwert verändert")
		}
	}
	if f.Clock != 16.5 || f.Shelly.W != 155 || f.Shelly.Wh != 5 || f.PoolIO["tank"] != [2]float64{15.5, 1} {
		t.Error(f.Clock, f.Shelly, f.PoolIO)
	}
	f = Facts{Clock: 3, Shelly: &ShellyValue{W: 7}}
	m.apply(&f, true, t0.Add(42*time.Second))
	if f.Shelly.W != 7 || f.PoolIO != nil {
		t.Error("nicht verfügbar:", f.Shelly, f.PoolIO)
	}
	f = Facts{Clock: 3}
	if m.apply(&f, false, t0.Add(44*time.Second)); f.Clock != 3 {
		t.Error("live:", f.Clock)
	}
	if f = (Facts{Clock: 5}); true { // nach dem Sparbetrieb zählt nur der neue Wert
		if m.apply(&f, true, t0.Add(110*time.Second)); f.Clock != 5 {
			t.Error("Pause:", f.Clock)
		}
	}
}

func TestPickCounters(t *testing.T) {
	now := time.Now()
	ago := func(s ...int) (r []counters) {
		for _, x := range s {
			r = append(r, counters{at: now.Add(-time.Duration(x) * time.Second)})
		}
		return r
	}
	for _, c := range []struct {
		hist    []counters
		average bool
		want    int
	}{{ago(24, 22, 20, 18, 10, 4, 2), true, 20}, {ago(12, 10, 2), false, 2}, {ago(4, 2), true, 4}, {ago(62, 2), true, 2}, {ago(60), true, 60}} {
		if g := now.Sub(pickCounters(c.hist, now, c.average).at).Seconds(); math.Round(g) != float64(c.want) {
			t.Error(c.want, g)
		}
	}
	if !pickCounters(nil, now, true).at.IsZero() {
		t.Error("ohne Verlauf")
	}
	if h := trimCounters(ago(70, 26, 24, 22, 2), now); len(h) != 4 {
		t.Error(len(h))
	}
}
