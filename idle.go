package main

import (
	"sync/atomic"
	"time"
)

// Sparbetrieb: Display aus und keine Webseite offen → Messungen nur noch jede Minute.
// Öffnen der Webseite oder Einschalten des Displays weckt sofort.

const (
	activeEvery = 2 * time.Second
	idleEvery   = time.Minute
	webTimeout  = 15 * time.Second
)

var lastWeb atomic.Int64 // Unix-Nanosekunden der letzten Abfrage durch die Webseite

func touchWeb() { lastWeb.Store(time.Now().UnixNano()) }

// active: Webseite in den letzten 15 s abgefragt oder Display an.
func active() bool {
	if time.Since(time.Unix(0, lastWeb.Load())) < webTimeout {
		return true
	}
	mu.Lock()
	defer mu.Unlock()
	if state.Config.Device == virtualDevice {
		return screen.Lines != nil
	}
	return state.Panel != nil && state.Panel.Display
}

// pause wartet active (2 s) bzw. idle (60 s); wird währenddessen aktiv, endet sie sofort.
func pause(active2 time.Duration) {
	was := active()
	wait := idleEvery
	if was {
		wait = active2
	}
	end := time.Now().Add(wait)
	for time.Now().Before(end) {
		time.Sleep(250 * time.Millisecond)
		if !was && active() {
			return
		}
	}
}
