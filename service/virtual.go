package main

import (
	"encoding/json"
	"time"
)

// Virtuelles Display: läuft im Dienst, bekommt alle 2 s dasselbe Paket wie der USB-Controller
// und verhält sich wie firmware/main.py. Knopf und Anzeige über die Webseite.

const virtualDevice = "virtuell"

// longPressMs: Halten ab 1 s = langer Druck (Untermenü)
const longPressMs = 1000

type Screen struct {
	Lines   []string
	LED     bool
	Buzzer  bool
	Pressed bool
	Lost    bool
	Alarm   bool
	Pulse   bool    // Backup läuft: LED pulsiert langsam
	Level   float64 // LED-Helligkeit 0..1 wie in der Firmware
	Page    int
	Sub     int
}

var screen Screen
var keyDown = make(chan KeyEvent, 16)

func virtual() {
	start := time.Now()
	ms := func() int64 { return time.Since(start).Milliseconds() }
	ui := newUI()
	menus := []VMenu{{Main: []string{"PBS", tr(cfg().lang(), "Warte auf Host"), "", ""}}}
	var alarms []string
	busy := false
	timeout := int64(20000)
	last, nextPacket := int64(0), int64(0)
	key := &remoteKey{}
	mu.Lock()
	state.USB = msg("virtual")
	mu.Unlock()
	for {
		now := ms()
		if now >= nextPacket {
			nextPacket = now + 2000
			c := cfg()
			if c.Device != virtualDevice {
				return
			}
			mu.Lock()
			s := state.Snapshot
			mu.Unlock()
			// Snapshot vom Messdienst; veraltete Daten = Host hängt
			if b, e := wire(s, c); e == nil && !s.Updated.IsZero() && time.Since(s.Updated) < idleEvery+30*time.Second {
				var pkt []json.RawMessage
				var a []string
				var idle, dur, lim int64
				if json.Unmarshal(b, &pkt) == nil && len(pkt) >= 5 && json.Unmarshal(pkt[1], &a) == nil &&
					json.Unmarshal(pkt[2], &idle) == nil && json.Unmarshal(pkt[3], &dur) == nil && json.Unmarshal(pkt[4], &lim) == nil {
					p, ok := parseMenus(pkt[0])
					if !ok {
						continue
					}
					menus, alarms = p, a
					var bz int
					busy = len(pkt) > 5 && json.Unmarshal(pkt[5], &bz) == nil && bz == 1
					if len(pkt) > 6 {
						json.Unmarshal(pkt[6], &ui.Lang)
					}
					ui.Jobs = ""
					if len(pkt) > 7 {
						json.Unmarshal(pkt[7], &ui.Jobs)
					}
					ui.IdleMs, ui.DurationMs, timeout = idle*1000, dur*1000, lim*1000
					last = now
					ui.fit(counts(menus))
					ui.update(now, alarms, false)
					st := ui.state(now)
					notePanel(st)
					mu.Lock()
					state.Panel = &st
					state.LastReply = time.Now()
					mu.Unlock()
				}
			}
		}
		lost := now >= graceMs && now-last >= timeout
		ui.update(now, alarms, lost)
		ui.hold(now, lost)
		// alle wartenden Ereignisse abarbeiten; Dauer nach Eingangszeit, daher geht kein kurzer Klick verloren
		for len(keyDown) > 0 {
			if cmd := key.edge(<-keyDown); cmd != "" {
				ui.press(now, counts(menus), cmd == "long")
			}
		}
		if key.tick(time.Now()) != "" {
			ui.press(now, counts(menus), true)
		}
		v := Screen{Lines: ui.lines(now, now, menus, lost), LED: len(ui.Pending) > 0, Pulse: len(ui.Pending) == 0 && busy && !lost, Level: ledLevel(now, len(ui.Pending) > 0, busy && !lost), Buzzer: now < ui.Sound, Pressed: key.down, Lost: lost, Alarm: len(ui.Pending) > 0, Page: ui.Page, Sub: ui.Sub}
		mu.Lock()
		screen = v
		mu.Unlock()
		// Display aus und Knopf frei: seltener aufwachen (Systemlast)
		if v.Lines == nil && !key.down {
			time.Sleep(100 * time.Millisecond)
		} else {
			time.Sleep(10 * time.Millisecond)
		}
	}
}
