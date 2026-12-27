package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pbsdisplay/firmware"
)

func TestAskPort(t *testing.T) {
	for in, want := range map[string]probed{
		`{"display":true,"pending":[],"version":"1.4.0"}` + "\r\n": {state: "ready", version: "1.4.0"},
		"'?'\r\n>>> \r\n":                    {state: "none"},
		"5 Taster GP2 PWM 0 GP2 1 GP1 0\r\n": {state: "test"},
		"etwas anderes\r\n":                  {state: "silent"},
	} {
		p := &simPort{data: make(chan byte, 200), in: discard{}}
		for _, c := range []byte(in) {
			p.data <- c
		}
		if v, e := askPort(p, askVersion, 60*time.Millisecond); e != nil || v.state != want.state || v.version != want.version {
			t.Errorf("%q: %v %v", in, v, e)
		}
	}
}

type discard struct{}

func (discard) Write(b []byte) (int, error) { return len(b), nil }
func (discard) Close() error                { return nil }

func TestDisplays(t *testing.T) {
	dir := t.TempDir()
	oldGlob, oldPanel, oldDev := serialGlob, state.Panel, state.Config.Device
	defer func() {
		serialGlob, state.Panel, state.Config.Device = oldGlob, oldPanel, oldDev
		known.m = map[string]probed{}
	}()
	tty, a, b := filepath.Join(dir, "ttyACM0"), filepath.Join(dir, "usb-A"), filepath.Join(dir, "usb-B")
	os.WriteFile(tty, nil, 0600)
	os.Symlink(tty, a)
	os.WriteFile(b, nil, 0600)
	serialGlob = filepath.Join(dir, "usb-*")
	// Der eingestellte Pfad ist ein anderer Name desselben Anschlusses
	state.Config.Device, state.Panel = tty, &Panel{Version: firmware.Version}
	known.m = map[string]probed{b: {state: "ready", version: "1.2.0"}, "/weg": {state: "ready"}}
	l := displays()
	if len(l) != 2 || !l[0].Active || !l[0].Blink || l[0].Outdated || l[1].Active || l[1].Blink || !l[1].Outdated || len(known.m) != 1 {
		t.Fatal(l, known.m)
	}
	post := func(body string) (int, string) {
		w := httptest.NewRecorder()
		postDevice(w, httptest.NewRequest("POST", "/api/device", strings.NewReader(body)))
		return w.Code, w.Body.String()
	}
	if code, s := post(`{"Device":"` + a + `","Action":"blink"}`); code != 204 || len(blinkAsk) != 1 {
		t.Fatal(code, s)
	}
	<-blinkAsk
	state.Panel = &Panel{Version: "1.3.0"}
	if code, s := post(`{"Device":"` + a + `","Action":"blink"}`); code != 409 || !strings.Contains(s, "blink_firmware") {
		t.Fatal(code, s)
	}
	if _, e := query(a, askVersion); e == nil {
		t.Fatal("angesteuertes Display darf nicht nebenher geöffnet werden")
	}
	if own := sameDevice(b, cfg().Device); own {
		t.Fatal(own)
	}
}
