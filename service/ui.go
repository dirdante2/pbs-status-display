package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
)

// UI ist die Bedienlogik des Frontdisplays, 1:1 wie firmware/ui.py. Zeiten in Millisekunden.
// Kurz drücken: nächste Seite (im Untermenü nächste Unterseite). Lang (1 s): Untermenü rein/raus.
// Im Alarm: 1. Druck anzeigen, 2. Druck quittieren. Display geht nur per Zeitablauf aus.
type UI struct {
	Page, Sub          int
	Until, Sound       int64
	Active, Pending    map[string]bool
	Armed              bool
	IdleMs, DurationMs int64
	Held               bool
	Lang               string // Sprache der Hinweise, leer = de
}

// VMenu ist eine Hauptseite, wie sie im Paket ankommt: [titel, z1, z2, z3] + Unterseiten.
type VMenu struct {
	Main []string
	Subs [][]string
}

func newUI() *UI {
	return &UI{Sub: -1, Active: map[string]bool{}, Pending: map[string]bool{}, IdleMs: 60000, DurationMs: 60000}
}

// parseMenus prüft das Menü aus dem Paket wie die Firmware.
func parseMenus(raw json.RawMessage) ([]VMenu, bool) {
	var rows [][]json.RawMessage
	if json.Unmarshal(raw, &rows) != nil || len(rows) == 0 {
		return nil, false
	}
	page := func(r []json.RawMessage) ([]string, bool) {
		if len(r) < 4 {
			return nil, false
		}
		p := make([]string, 4)
		for i := range p {
			if json.Unmarshal(r[i], &p[i]) != nil {
				return nil, false
			}
		}
		return p, true
	}
	var m []VMenu
	for _, r := range rows {
		if len(r) != 5 {
			return nil, false
		}
		main, ok := page(r)
		var subs [][]json.RawMessage
		if !ok || json.Unmarshal(r[4], &subs) != nil {
			return nil, false
		}
		v := VMenu{Main: main}
		for _, s := range subs {
			p, ok := page(s)
			if !ok || len(s) != 4 {
				return nil, false
			}
			v.Subs = append(v.Subs, p)
		}
		m = append(m, v)
	}
	return m, true
}

func counts(m []VMenu) []int {
	c := make([]int, len(m))
	for i, v := range m {
		c[i] = len(v.Subs)
	}
	return c
}

// fit hält Seite und Unterseite gültig, wenn sich das Menü ändert.
func (u *UI) fit(c []int) {
	u.Page %= len(c)
	if u.Sub >= c[u.Page] {
		u.Sub = c[u.Page] - 1
	}
}

func (u *UI) update(now int64, alarms []string) {
	current := map[string]bool{}
	for _, a := range alarms {
		current[a] = true
	}
	fresh := false
	for a := range current {
		if !u.Active[a] {
			fresh = true
			u.Pending[a] = true
		}
	}
	u.Active = current
	if fresh {
		u.Armed = false
		u.Sound = now + u.DurationMs
		u.Until = u.Sound
	}
	if now >= u.Until {
		u.Armed = false
	}
}

func (u *UI) press(now int64, c []int, long bool) {
	if len(u.Pending) > 0 {
		if long {
			return
		}
		if u.Armed && now < u.Until {
			u.Pending = map[string]bool{}
			u.Sound = now
			u.Armed = false
			u.Page, u.Sub = 0, -1
		} else {
			u.Armed = true
			u.Until = now + u.DurationMs
			return
		}
	} else if now >= u.Until {
		u.Page, u.Sub = 0, -1
	} else if long {
		if u.Sub >= 0 {
			u.Sub = -1
		} else if c[u.Page] > 0 {
			u.Sub = 0
		}
	} else if u.Sub >= 0 {
		u.Sub = (u.Sub + 1) % c[u.Page]
	} else {
		u.Page = (u.Page + 1) % len(c)
	}
	u.Until = now + u.IdleMs
}

func (u *UI) pending() []string {
	p := []string{}
	for a := range u.Pending {
		p = append(p, a)
	}
	sort.Strings(p)
	return p
}

func (u *UI) count() int {
	n := len(u.Pending)
	for a := range u.Active {
		if !u.Pending[a] {
			n++
		}
	}
	return n
}

func (u *UI) state(now int64) Panel {
	page := u.Page
	if len(u.Pending) > 0 {
		page = -1
	}
	return Panel{Display: now < u.Until, Buzzer: now < u.Sound, Blink: len(u.Pending) > 0, Confirm: u.Armed, Page: page, Sub: u.Sub, Pending: u.pending()}
}

// head: Titel links, Position und Alarmanzahl rechts, 32 Zeichen.
func (u *UI) head(title, pos string) string {
	right := pos
	if n := u.count(); n > 0 {
		right += fmt.Sprintf(" !%d", n)
	}
	room := width - len(right) - 1
	if len(title) > room {
		title = title[:room]
	}
	return title + strings.Repeat(" ", width-len(title)-len(right)) + right
}

// lines liefert Kopfzeile + 3 Zeilen; nil = Anzeige aus.
func (u *UI) lines(now, elapsed int64, m []VMenu, lost bool) []string {
	if now >= u.Until {
		return nil
	}
	if len(u.Pending) > 0 {
		issues := u.pending()
		pos := int(now/4000) % len(issues)
		name := issues[pos]
		step := int64(1)
		if s := int64(len(name)-1) / (width - 1); s > 1 {
			step = s
		}
		start := int((elapsed % 4000) / 250 * step)
		if mx := len(name) - width; start > mx {
			start = mx
		}
		if start < 0 {
			start = 0
		}
		end := start + width
		if end > len(name) {
			end = len(name)
		}
		hint := tr(u.Lang, "1: Anzeigen")
		if u.Armed {
			hint = tr(u.Lang, "2: Quittieren")
		}
		return []string{u.head("ALARM", fmt.Sprintf("%d/%d", pos+1, len(issues))), name[start:end], "", hint}
	}
	if lost {
		return []string{u.head("PBS OFFLINE", ""), tr(u.Lang, "Daten veraltet"), "", ""}
	}
	v := m[u.Page]
	if u.Sub >= 0 {
		p := v.Subs[u.Sub]
		return big(u.head(p[0], fmt.Sprintf("%d>%d/%d", u.Page+1, u.Sub+1, len(v.Subs))), p)
	}
	t := v.Main[0]
	if len(v.Subs) > 0 {
		t += " >"
	}
	return big(u.head(t, fmt.Sprintf("%d/%d", u.Page+1, len(m))), v.Main)
}

// big: Seite mit nur einem kurzen Wort (z. B. „OK“) wird groß gezeichnet; Kennzeichen: nur 2 Zeilen.
func big(head string, p []string) []string {
	if p[1] != "" && len(p[1]) <= 8 && p[2] == "" && p[3] == "" {
		return []string{head, p[1]}
	}
	return []string{head, p[1], p[2], p[3]}
}

// ledLevel: Alarm blinkt schnell rot (150 ms an/aus), laufendes Backup pulsiert weich (4 s Periode), sonst aus.
func ledLevel(now int64, alarm, busy bool) float64 {
	if alarm {
		if now%300 < 150 {
			return 1
		}
		return 0
	}
	if busy {
		v := (1 - math.Cos(2*math.Pi*float64(now%4000)/4000)) / 2
		return v * v
	}
	return 0
}

const (
	lostAlarm = "USB / Host"
	graceMs   = 300000 // nach Start bzw. Host-Neustart 5 min bis zur ersten Verbindungsprüfung
)

// hold: Verbindungsalarm hält Summer und Anzeige an, bis quittiert oder Daten wieder da sind.
func (u *UI) hold(now int64, lost bool) {
	if lost && u.Pending[lostAlarm] {
		if u.Sound < now+500 {
			u.Sound = now + 500
		}
		if u.Until < now+500 {
			u.Until = now + 500
		}
		u.Held = true
	} else if u.Held {
		u.Held = false
		if u.Sound > now {
			u.Sound = now
		}
	}
}
