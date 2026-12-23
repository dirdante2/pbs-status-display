package main

import "time"

// Durchschnitt über 10 Sekunden statt Live-Werten (Config.Average). CPU-Last, CPU-Leistung und Netzverkehr kommen aus
// Zählern und werden dafür über ein längeres Stück gemessen (pickCounters). Hier geht es um die Momentanwerte.

const averageSpan = 10 * time.Second

type sample struct {
	at time.Time
	v  float64
}

type smoother map[string][]sample

// add merkt sich v und liefert den Mittelwert der letzten 10 Sekunden.
func (m smoother) add(key string, v float64, now time.Time) float64 {
	keep, sum := []sample{}, v
	for _, x := range m[key] {
		if now.Sub(x.at) < averageSpan {
			keep = append(keep, x)
			sum += x.v
		}
	}
	m[key] = append(keep, sample{now, v})
	return sum / float64(len(m[key]))
}

// apply merkt sich Takt, Gesamtleistung und Pool-Raten; mit on ersetzt es sie durch den Durchschnitt.
// Nicht verfügbare Werte bleiben, wie sie sind.
func (m smoother) apply(f *Facts, on bool, now time.Time) {
	if f.Clock > 0 {
		if v := m.add("clock", f.Clock, now); on {
			f.Clock = v
		}
	}
	if f.Shelly != nil && f.Shelly.OK {
		if v := m.add("shelly", f.Shelly.W, now); on {
			x := *f.Shelly
			x.W = v
			f.Shelly = &x
		}
	}
	io := map[string][2]float64{}
	for name, r := range f.PoolIO {
		io[name] = [2]float64{m.add("read "+name, r[0], now), m.add("write "+name, r[1], now)}
	}
	if on && f.PoolIO != nil {
		f.PoolIO = io
	}
}
