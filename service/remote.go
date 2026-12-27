package main

import (
	"time"
)

// Knopf und Anzeige der Webseite bei echtem Controller (Firmware ab 1.1.0): Der Dienst schickt
// "short" oder "long", die Firmware antwortet mit ihrem Zustand samt den gezeigten Zeilen.

// KeyEvent ist Drücken oder Loslassen des Webknopfs mit der Zeit des Eingangs.
type KeyEvent struct {
	Down bool
	At   time.Time
}

// remoteKey macht aus Drücken und Loslassen im Web einen kurzen oder langen Druck.
type remoteKey struct {
	down, sent bool
	at         time.Time
}

func (k *remoteKey) edge(v KeyEvent) string {
	if v.Down == k.down {
		return ""
	}
	k.down = v.Down
	if v.Down {
		k.at, k.sent = v.At, false
		return ""
	}
	if k.sent {
		return ""
	}
	// Drücken und Loslassen können zusammen eintreffen, wenn der Controller gerade beschäftigt war
	if v.At.Sub(k.at) >= longPressMs*time.Millisecond {
		return "long"
	}
	return "short"
}

func (k *remoteKey) tick(now time.Time) string {
	if k.down && !k.sent && now.Sub(k.at) >= longPressMs*time.Millisecond {
		k.sent = true
		return "long"
	}
	return ""
}

func webOpen() bool { return time.Since(time.Unix(0, lastWeb.Load())) < webTimeout }

// attend wartet nach einem Paket auf die Antwort und dann bis zum nächsten Takt. Dabei reicht es den
// Webknopf sofort weiter und fragt bei offener Webseite die Anzeige ab.
func attend(r *lineReader, key *remoteKey, start time.Time, reply func(string) bool) error {
	answered := false
	var ask time.Time
	for {
		now := time.Now()
		if answered && now.Sub(start) >= 2*time.Second {
			return nil
		}
		if !answered && now.Sub(start) >= 2500*time.Millisecond {
			return fail("no_answer")
		}
		cmd := ""
		select {
		case v := <-keyDown:
			cmd = key.edge(v)
		case <-blinkAsk:
			cmd = "blink"
		default:
			cmd = key.tick(now)
		}
		if cmd == "" && answered && webOpen() && !now.Before(ask) {
			cmd = "?"
		}
		if cmd != "" {
			ask = now.Add(400 * time.Millisecond)
			if e := writeAll(r.p, []byte("\""+cmd+"\"\n"), time.Second); e != nil {
				return e
			}
		}
		ok, e := r.next(50*time.Millisecond, reply)
		if e != nil {
			return e
		}
		if ok && !answered {
			answered, ask = true, time.Now().Add(400*time.Millisecond)
		}
	}
}

// remoteReady: Der verbundene Controller versteht den Webknopf.
func remoteReady() bool { return state.Panel != nil && state.Panel.Remote }

// deviceScreen ist die Anzeige des echten Controllers für die Webseite. Aufruf nur mit mu.
func deviceScreen() Screen {
	p, l := state.Panel, state.Config.lang()
	if p == nil {
		return Screen{Lines: []string{"PBS", tr(l, "Display nicht verbunden"), "", ""}}
	}
	v := Screen{Lines: p.Lines, LED: p.Blink, Buzzer: p.Buzzer, Alarm: len(p.Pending) > 0, Page: p.Page, Sub: p.Sub}
	v.Pulse = !p.Blink && state.f.Tasks != nil && state.f.Tasks.Running > 0
	if !p.Remote {
		v.Lines = []string{"PBS", tr(l, "Firmware aktualisieren"), tr(l, "Anzeige im Web ab 1.1.0"), ""}
	}
	return v
}
