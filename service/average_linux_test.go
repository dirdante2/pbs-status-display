package main

import (
	"math"
	"testing"
	"time"
)

func TestSmoother(t *testing.T) {
	m, t0 := smoother{}, time.Now()
	var f Facts
	for i := 0; i <= 10; i++ { // alle 2 s, 0 bis 20 s: im Fenster liegen die letzten fünf Werte
		raw := map[string][2]float64{"tank": {float64(i), 1}}
		f = Facts{Clock: float64(i + 1), Shelly: &ShellyValue{W: float64(10 * i), Wh: 5, OK: true}, PoolIO: raw}
		m.apply(&f, true, t0.Add(time.Duration(2*i)*time.Second))
		if raw["tank"][0] != float64(i) {
			t.Fatal("Messwert verändert")
		}
	}
	if f.Clock != 9 || f.Shelly.W != 80 || f.Shelly.Wh != 5 || f.PoolIO["tank"] != [2]float64{8, 1} {
		t.Error(f.Clock, f.Shelly, f.PoolIO)
	}
	f = Facts{Clock: 3, Shelly: &ShellyValue{W: 7}}
	m.apply(&f, true, t0.Add(22*time.Second))
	if f.Shelly.W != 7 || f.PoolIO != nil {
		t.Error("nicht verfügbar:", f.Shelly, f.PoolIO)
	}
	f = Facts{Clock: 3}
	if m.apply(&f, false, t0.Add(24*time.Second)); f.Clock != 3 {
		t.Error("live:", f.Clock)
	}
	if f = (Facts{Clock: 5}); true { // nach dem Sparbetrieb zählt nur der neue Wert
		if m.apply(&f, true, t0.Add(90*time.Second)); f.Clock != 5 {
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
	}{{ago(14, 12, 10, 8, 6, 4, 2), true, 10}, {ago(12, 10, 2), false, 2}, {ago(4, 2), true, 4}, {ago(62, 2), true, 2}, {ago(60), true, 60}} {
		if g := now.Sub(pickCounters(c.hist, now, c.average).at).Seconds(); math.Round(g) != float64(c.want) {
			t.Error(c.want, g)
		}
	}
	if !pickCounters(nil, now, true).at.IsZero() {
		t.Error("ohne Verlauf")
	}
	if h := trimCounters(ago(70, 16, 14, 12, 2), now); len(h) != 4 {
		t.Error(len(h))
	}
}
