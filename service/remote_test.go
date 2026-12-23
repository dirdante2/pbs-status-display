package main

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRemoteKey(t *testing.T) {
	var k remoteKey
	at := func(ms int) time.Time { return time.Unix(100, 0).Add(time.Duration(ms) * time.Millisecond) }
	ev := func(down bool, ms int) string { return k.edge(KeyEvent{down, at(ms)}) }
	if ev(true, 0) != "" || k.tick(at(900)) != "" || ev(false, 950) != "short" {
		t.Fatal("kurz")
	}
	if ev(false, 960) != "" {
		t.Fatal("doppelt losgelassen")
	}
	if ev(true, 2000) != "" || k.tick(at(3000)) != "long" || k.tick(at(3100)) != "" || ev(false, 3200) != "" {
		t.Fatal("lang")
	}
	// beide Ereignisse verspätet verarbeitet: die Eingangszeit zählt
	if ev(true, 5000) != "" || ev(false, 6300) != "long" {
		t.Fatal("lang verspätet")
	}
}

func TestRemoteWeb(t *testing.T) {
	mu.Lock()
	old := state
	state.Config.Device = "/dev/serial/by-id/x"
	state.Panel = nil
	mu.Unlock()
	defer func() { mu.Lock(); state = old; mu.Unlock() }()
	press := func() int {
		w := httptest.NewRecorder()
		postKey(w, httptest.NewRequest("POST", "/api/key", strings.NewReader(`{"Down":true}`)))
		return w.Code
	}
	show := func() string {
		w := httptest.NewRecorder()
		getDisplay(w, httptest.NewRequest("GET", "/api/display", nil))
		return w.Body.String()
	}
	if press() != 409 || !strings.Contains(show(), "nicht verbunden") {
		t.Fatal("ohne Controller")
	}
	state.Panel = &Panel{Version: "1.0.0"}
	if press() != 409 || !strings.Contains(show(), "Firmware aktualisieren") {
		t.Fatal("alte Firmware")
	}
	if !reply(`{"display":true,"blink":true,"pending":["ZFS"],"page":-1,"sub":-1,"version":"1.1.0","remote":true,"lines":["ALARM 1/1","ZFS","","1: Anzeigen"]}`, true, msg("connected")) {
		t.Fatal("reply")
	}
	if press() != 204 || !(<-keyDown).Down || !strings.Contains(show(), "1: Anzeigen") {
		t.Fatal("neue Firmware")
	}
}
