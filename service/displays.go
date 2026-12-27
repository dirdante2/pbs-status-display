package main

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"pbsdisplay/firmware"
)

// Alle angeschlossenen Displays für die Webseite. Angesteuert wird nur eines (Config.Device); die übrigen fragt der
// Dienst einmal nach ihrer Firmware und lässt sie auf Wunsch blinken, damit man sie auseinanderhalten kann.

// blinkVersion: ab dieser Firmware lässt sich der Knopf blinken.
const blinkVersion = "1.4.0"

// Display ist ein angeschlossener Controller. State: checking, ready, none (keine Firmware), test, silent.
type Display struct {
	Path, State, Version    string
	Active, Outdated, Blink bool
}

type probed struct {
	state, version string
	at             time.Time
}

// otherMu: Zugriff auf ein nicht angesteuertes Display. Reihenfolge immer portMu vor otherMu.
var otherMu sync.Mutex

var known = struct {
	sync.Mutex
	m    map[string]probed
	busy bool
}{m: map[string]probed{}}

// blinkAsk reicht den Blinkwunsch an die laufende Verbindung zum angesteuerten Display weiter.
var blinkAsk = make(chan struct{}, 1)

// sameDevice: Zwei Pfade können denselben Anschluss meinen, z. B. /dev/ttyACM0 und der Name unter by-id.
func sameDevice(a, b string) bool {
	if a == b {
		return true
	}
	x, e1 := filepath.EvalSymlinks(a)
	y, e2 := filepath.EvalSymlinks(b)
	return e1 == nil && e2 == nil && x == y
}

func forget(dev string) {
	known.Lock()
	delete(known.m, dev)
	known.Unlock()
}

// displays liefert die Liste und stößt die Abfrage noch unbekannter Displays an.
func displays() []Display {
	devs, current := controllers(), cfg().Device
	mu.Lock()
	connected, version := state.Panel != nil, panelVersion()
	mu.Unlock()
	r, open := []Display{}, []string{}
	known.Lock()
	for dev := range known.m {
		if !slices.Contains(devs, dev) {
			delete(known.m, dev) // abgezogen, beim nächsten Anstecken neu fragen
		}
	}
	for i, dev := range devs {
		d := Display{Path: dev, State: "checking"}
		if demoMode {
			d.State, d.Version = "ready", []string{firmware.Version, "1.2.0"}[i%2]
		} else if d.Active = sameDevice(dev, current); d.Active {
			if connected {
				d.State, d.Version = "ready", version
			}
		} else if p, ok := known.m[dev]; ok {
			d.State, d.Version = p.state, p.version
			if p.state == "silent" && time.Since(p.at) > 30*time.Second {
				open = append(open, dev)
			}
		} else {
			open = append(open, dev)
		}
		d.Outdated = d.State == "ready" && newer(firmware.Version, d.Version)
		d.Blink = d.State == "ready" && canBlink(d.Version)
		r = append(r, d)
	}
	start := len(open) > 0 && !known.busy && !jobRunning()
	known.busy = known.busy || start
	known.Unlock()
	if start {
		go func() {
			for _, dev := range open {
				if p, e := query(dev, askVersion); e == nil {
					known.Lock()
					known.m[dev] = p
					known.Unlock()
				}
			}
			known.Lock()
			known.busy = false
			known.Unlock()
		}()
	}
	return r
}

func canBlink(v string) bool { return v != "" && !newer(blinkVersion, v) }

// query schickt einem nicht angesteuerten Display eine Anfrage und deutet die Antwort.
func query(dev string, ask []byte) (probed, error) {
	otherMu.Lock()
	defer otherMu.Unlock()
	if sameDevice(dev, cfg().Device) {
		return probed{}, fail("device_changed") // gehört inzwischen der laufenden Verbindung
	}
	p, e := openPort(dev)
	if e != nil {
		return probed{}, e
	}
	defer p.Close()
	return askPort(p, ask, 3*time.Second)
}

func askPort(p port, ask []byte, limit time.Duration) (probed, error) {
	v := probed{state: "silent", at: time.Now()}
	if e := writeAll(p, ask, time.Second); e != nil {
		return v, e
	}
	r := lineReader{p: p}
	_, e := r.next(limit, func(l string) bool {
		var x Panel
		switch {
		case json.Unmarshal([]byte(l), &x) == nil && x.Pending != nil:
			v.state, v.version = "ready", x.Version
		case reTestLine.MatchString(l):
			v.state = "test"
		case strings.Contains(l, ">>>") || l == "'?'":
			v.state = "none"
		default:
			return false
		}
		return true
	})
	return v, e
}

// blink lässt den Knopf eines Displays einige Sekunden blinken.
func blink(dev string) error {
	if demoMode {
		return nil
	}
	if jobRunning() {
		return fail("job_running")
	}
	if sameDevice(dev, cfg().Device) {
		mu.Lock()
		connected, v := state.Panel != nil, panelVersion()
		mu.Unlock()
		if !connected {
			return fail("no_answer")
		}
		if !canBlink(v) {
			return fail("blink_firmware", blinkVersion)
		}
		select {
		case blinkAsk <- struct{}{}:
		default: // schon unterwegs
		}
		return nil
	}
	p, e := query(dev, []byte("\"blink\"\n"))
	if e != nil {
		return e
	}
	if p.state == "ready" {
		return nil
	}
	known.Lock()
	old := known.m[dev]
	known.Unlock()
	if old.state == "ready" && !canBlink(old.version) {
		return fail("blink_firmware", blinkVersion)
	}
	return fail("no_answer")
}
