package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"pbsdisplay/firmware"
)

// Einrichtung des Controllers über die Webseite: Gerätetest oder Firmware per
// MicroPython-Raw-REPL aufspielen. Nur Boards, auf denen MicroPython schon läuft.

var (
	serialGlob = "/dev/serial/by-id/usb-MicroPython_*"
	bootGlob   = "/dev/disk/by-label/RPI-RP2"
	// Gerätetest meldet je Seite eine Zeile, z. B. "5 Taster GP2 PWM 0 GP2 1 GP1 0"
	reTestLine = regexp.MustCompile(`^([1-8]) (.+) PWM \d+ GP2 [01] GP1 [01]$`)
)

// askVersion fragt die Firmware nach Zustand und Version. Ein leeres MicroPython antwortet mit '?'.
var askVersion = []byte("\"?\"\r\n")

// testSilence: Der Gerätetest meldet sich spätestens alle 8 s.
const testSilence = 12 * time.Second

// Job ist der laufende oder letzte Einrichtungsvorgang.
type Job struct {
	Action, Device, Step string
	Error                *Msg
	Percent              int
	Running, Done        bool
	own                  bool // betrifft das angesteuerte Display, die Anzeige muss pausieren
}

var job Job // geschützt durch mu
// portMu: Es greift immer nur einer auf den Controller zu, die Anzeige oder die Einrichtung.
var portMu sync.Mutex

// flashing: Ein Vorgang braucht den Anschluss des angesteuerten Displays.
func flashing() bool {
	mu.Lock()
	defer mu.Unlock()
	return job.Running && job.own
}

func jobRunning() bool {
	mu.Lock()
	defer mu.Unlock()
	return job.Running
}

func step(p int, s string) {
	mu.Lock()
	job.Percent, job.Step = p, s
	mu.Unlock()
}

// port ist ein nicht blockierender serieller Anschluss; Read liefert 0, nil ohne Daten.
type port interface {
	io.ReadWriteCloser
}

func writeAll(p port, b []byte, limit time.Duration) error {
	end := time.Now().Add(limit)
	for len(b) > 0 {
		n, e := p.Write(b)
		if e != nil {
			return e
		}
		b = b[n:]
		if n == 0 {
			if time.Now().After(end) {
				return fail("board_blocked")
			}
			time.Sleep(5 * time.Millisecond)
		}
	}
	return nil
}

func readUntil(p port, mark string, limit time.Duration) (string, error) {
	end := time.Now().Add(limit)
	var got []byte
	var buf [512]byte
	for time.Now().Before(end) {
		// Zeichen einzeln prüfen: nichts über die Marke hinaus lesen
		n, e := p.Read(buf[:1])
		if e != nil {
			return string(got), e
		}
		if n == 0 {
			time.Sleep(5 * time.Millisecond)
			continue
		}
		got = append(got, buf[0])
		if bytes.HasSuffix(got, []byte(mark)) {
			return string(got[:len(got)-len(mark)]), nil
		}
	}
	return string(got), fail("board_silent")
}

// lineReader sammelt Zeilen über mehrere Aufrufe hinweg.
type lineReader struct {
	p    port
	line []byte
}

// next ruft f je vollständiger Zeile auf, bis f true liefert oder die Zeit um ist.
func (r *lineReader) next(limit time.Duration, f func(string) bool) (bool, error) {
	end := time.Now().Add(limit)
	var buf [512]byte
	for time.Now().Before(end) {
		n, e := r.p.Read(buf[:])
		if e != nil {
			return false, e
		}
		hit := false
		for _, c := range buf[:n] {
			if c == '\n' {
				hit = f(strings.TrimSpace(string(r.line))) || hit
				r.line = nil
			} else if len(r.line) < 16384 {
				r.line = append(r.line, c)
			}
		}
		if hit {
			return true, nil
		}
		if n == 0 {
			time.Sleep(25 * time.Millisecond)
		}
	}
	return false, nil
}

// rawExec führt Python im Raw-REPL aus und liefert die Ausgabe.
func rawExec(p port, code string) (string, error) {
	b := []byte(code + "\x04")
	for len(b) > 0 {
		n := len(b)
		if n > 256 {
			n = 256
		}
		if e := writeAll(p, b[:n], 3*time.Second); e != nil {
			return "", e
		}
		b = b[n:]
		time.Sleep(5 * time.Millisecond)
	}
	if _, e := readUntil(p, "OK", 5*time.Second); e != nil {
		return "", e
	}
	out, e := readUntil(p, "\x04", 7*time.Second)
	if e != nil {
		return "", e
	}
	bad, e := readUntil(p, "\x04", 5*time.Second)
	if e != nil {
		return "", e
	}
	if bad = strings.TrimSpace(bad); bad != "" {
		l := strings.Split(bad, "\n")
		return "", fail("board_error", strings.TrimSpace(l[len(l)-1]))
	}
	_, e = readUntil(p, ">", 5*time.Second)
	return strings.TrimSpace(out), e
}

// Beide Programme nutzen den Watchdog (8 s). Er lässt sich nicht abschalten, deshalb füttert ihn jeder Schritt.
// Summer und LED aus, da das unterbrochene Programm sie eingeschaltet lassen kann.
const boardPrep = `
import os,hashlib,gc
from machine import WDT,Pin
from binascii import a2b_base64
w=WDT(timeout=8000)
Pin(1,Pin.OUT,value=0)
Pin(0,Pin.OUT,value=0)
gc.collect()
def rd(p):
    with open(p,'rb') as f:
        return f.read()
def kind(p):
    if p not in os.listdir():
        return 'none'
    with open(p,'rb') as f:
        l=f.readline().strip()
    return 'test' if l==b'# PBS-GERAETETEST-V1' else 'firmware' if l==b'# MicroPython, RP2040 Zero' else 'foreign'
print(os.uname().machine)
print(kind('main.py'),kind('pbs_main.bak'))
`

func upload(p port, name string, data []byte, from, to int) error {
	const size = 768
	if _, e := rawExec(p, fmt.Sprintf("w.feed()\nopen('%s','wb').close()", name)); e != nil {
		return e
	}
	for i := 0; i < len(data); i += size {
		end := i + size
		if end > len(data) {
			end = len(data)
		}
		if _, e := rawExec(p, fmt.Sprintf("w.feed()\nwith open('%s','ab') as f:\n f.write(a2b_base64('%s'))", name, base64.StdEncoding.EncodeToString(data[i:end]))); e != nil {
			return e
		}
		step(from+(to-from)*end/len(data), "copy")
	}
	_, e := rawExec(p, fmt.Sprintf("w.feed()\nd=rd('%s')\nif hashlib.sha256(d).digest()!=a2b_base64('%s'):\n raise ValueError('Uebertragung fehlerhaft')\ncompile(d,'%s','exec')\ndel d\ngc.collect()",
		name, sum64(data), name))
	return e
}

func sum64(b []byte) string {
	s := sha256.Sum256(b)
	return base64.StdEncoding.EncodeToString(s[:])
}

// install spielt "test" oder "firmware" auf und startet den Controller neu.
func install(p port, action string) error {
	step(5, "stop")
	if e := writeAll(p, []byte("\r\x03\x03"), 3*time.Second); e != nil {
		return e
	}
	time.Sleep(300 * time.Millisecond)
	if e := writeAll(p, []byte("\r\x01"), 3*time.Second); e != nil {
		return e
	}
	if _, e := readUntil(p, "raw REPL; CTRL-B to exit\r\n>", 5*time.Second); e != nil {
		return e
	}
	out, e := rawExec(p, boardPrep)
	if e != nil {
		return e
	}
	l := strings.Split(strings.ReplaceAll(out, "\r", ""), "\n")
	k := strings.Fields(l[len(l)-1])
	if !strings.Contains(out, "RP2040") || len(k) != 2 {
		return fail("board_wrong")
	}
	if k[0] == "foreign" || k[1] == "foreign" {
		return fail("board_foreign")
	}
	step(15, "copy")
	if action == "test" {
		if e = upload(p, "pbs_test.tmp", testProgram(cfg().lang()), 15, 80); e != nil {
			return e
		}
		step(85, "activate")
		// Vorhandene Firmware sichern; der Test stellt sie nach 2 s Tastendruck wieder her
		code := "w.feed()\n"
		if k[0] == "firmware" {
			code += "d=rd('main.py')\nwith open('pbs_main.bak','wb') as f:\n f.write(d)\nos.sync()\nif rd('pbs_main.bak')!=d:\n raise ValueError('Sicherung fehlerhaft')\n"
		} else if k[0] == "none" && k[1] != "none" {
			code += "os.remove('pbs_main.bak')\n"
		}
		_, e = rawExec(p, code+"os.rename('pbs_test.tmp','main.py')\nos.sync()")
	} else {
		if e = upload(p, "pbs_ui.tmp", firmware.UI, 15, 45); e == nil {
			e = upload(p, "pbs_test.tmp", firmware.Main, 45, 80)
		}
		if e != nil {
			return e
		}
		step(85, "activate")
		_, e = rawExec(p, "w.feed()\nos.rename('pbs_ui.tmp','ui.py')\nos.rename('pbs_test.tmp','main.py')\nif 'pbs_main.bak' in os.listdir():\n os.remove('pbs_main.bak')\nos.sync()")
	}
	if e != nil {
		return e
	}
	return writeAll(p, []byte("import machine\nmachine.reset()\x04"), 3*time.Second)
}

// awaitProgram wartet nach dem Neustart, bis sich das aufgespielte Programm meldet.
func awaitProgram(dev, action string) error {
	time.Sleep(2 * time.Second)
	end := time.Now().Add(40 * time.Second)
	for time.Now().Before(end) {
		p, e := openPort(dev)
		if e != nil {
			time.Sleep(500 * time.Millisecond)
			continue
		}
		r, ok := lineReader{p: p}, false
		if action == "test" {
			ok, _ = r.next(testSilence, func(l string) bool { return reTestLine.MatchString(l) })
		} else if writeAll(p, askVersion, time.Second) == nil {
			ok, _ = r.next(5*time.Second, func(l string) bool {
				var v Panel
				return json.Unmarshal([]byte(l), &v) == nil && v.Version == firmware.Version
			})
		}
		p.Close()
		if ok {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return fail("board_no_reply")
}

func runJob(dev, action string, own, keep bool) {
	e := setup(dev, action, own, keep)
	forget(dev)
	mu.Lock()
	job.Running, job.Done = false, e == nil
	if e != nil {
		m := asMsg(e)
		job.Error = &m
	} else {
		job.Percent, job.Step = 100, "done"
	}
	mu.Unlock()
	if e != nil {
		log.Println("Einrichtung", action, "fehlgeschlagen:", e)
	} else {
		log.Println("Einrichtung", action, "fertig auf", dev)
	}
}

// keep: Das angesteuerte Display bleibt, wie es ist, auch wenn ein anderes neue Firmware bekommt.
func setup(dev, action string, own, keep bool) error {
	if demoMode {
		for i := 5; i < 100; i += 5 {
			step(i, "copy")
			time.Sleep(150 * time.Millisecond)
		}
		return nil
	}
	if own {
		portMu.Lock() // wartet, bis die Anzeige den Anschluss freigibt
		defer portMu.Unlock()
	}
	otherMu.Lock()
	defer otherMu.Unlock()
	p, e := openPort(dev)
	if e != nil {
		return e
	}
	e = install(p, action)
	p.Close()
	if e != nil {
		return e
	}
	step(90, "restart")
	if e = awaitProgram(dev, action); e != nil {
		return e
	}
	if keep {
		return nil
	}
	// Eingerichteten Controller gleich als Anzeige verwenden
	return updateConfig(func(c *Config) error {
		if c.Device == dev {
			return errUnchanged
		}
		c.Device = dev
		return nil
	})
}

// testProgram ist der Gerätetest in der gewählten Sprache (Zeile LANG = "de" im Programm).
func testProgram(lang string) []byte {
	return bytes.Replace(firmware.Test, []byte(`LANG = "de"`), []byte(`LANG = "`+lang+`"`), 1)
}

func controllers() []string {
	r := append([]string{}, glob(serialGlob)...)
	if demoMode {
		r = demoChoices()["Serial"]
	}
	sort.Strings(r)
	return r
}

func getDevice(w http.ResponseWriter, r *http.Request) {
	devs, list := controllers(), displays()
	mu.Lock()
	v := map[string]interface{}{"Devices": devs, "Displays": list, "Boot": len(glob(bootGlob)) > 0, "Job": job, "Firmware": firmwareState(),
		"USB": state.USB, "Current": state.Config.Device, "Panel": state.Panel}
	mu.Unlock()
	send(w, v)
}

func postDevice(w http.ResponseWriter, r *http.Request) {
	var q struct {
		Device, Action string
		Keep           bool // angesteuertes Display nicht wechseln
	}
	if !receive(w, r, &q) {
		return
	}
	if q.Action != "test" && q.Action != "firmware" && q.Action != "blink" {
		sendError(w, 400, msg("bad_input"))
		return
	}
	if !slices.Contains(controllers(), q.Device) {
		sendError(w, 404, msg("no_device"))
		return
	}
	if q.Action == "blink" {
		if e := blink(q.Device); e != nil {
			sendError(w, 409, e)
			return
		}
		w.WriteHeader(204)
		return
	}
	if installing() {
		sendError(w, 409, msg("update_running"))
		return
	}
	if e := startJob(q.Device, q.Action, q.Keep); e != nil {
		sendError(w, 409, e)
		return
	}
	w.WriteHeader(202)
}

// startJob ist der einzige Weg, etwas auf den Controller zu spielen: immer nur ein Vorgang gleichzeitig.
func startJob(dev, action string, keep bool) error {
	own := !keep || sameDevice(dev, cfg().Device)
	mu.Lock()
	defer mu.Unlock()
	if job.Running {
		return fail("job_running")
	}
	job = Job{Action: action, Device: dev, Step: "wait_port", Running: true, own: own}
	go runJob(dev, action, own, keep)
	return nil
}

// panelVersion: Firmware-Version des verbundenen Controllers, leer = unbekannt. Aufruf nur mit mu.
func panelVersion() string {
	if state.Panel == nil {
		return ""
	}
	return state.Panel.Version
}
