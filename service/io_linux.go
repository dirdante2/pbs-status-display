package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// usbFD: offener USB-Port für die Abmeldung beim Herunterfahren (-1 = keiner).
var usbFD atomic.Int64

func init() { usbFD.Store(-1) }

// ttyMu: höchstens ein Schreiben oder Schließen zur Zeit, damit nach der Abmeldung nichts mehr rausgeht.
var ttyMu sync.Mutex

// sayBye meldet dem Controller das geordnete Ende (Herunterfahren, Neustart, Dienst-Stopp): kein Verbindungsalarm,
// bis wieder Daten kommen. "bye" (5 min Schonfrist) ist für Firmware vor 1.5.0, die "off" nicht kennt. Der
// Zeilenumbruch vorn beendet ein angefangenes Paket. ttyMu bleibt gesperrt: Ein weiteres Paket höbe "off" auf.
func sayBye() {
	end := time.Now().Add(time.Second)
	for !ttyMu.TryLock() {
		if time.Now().After(end) {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	fd := usbFD.Load()
	if fd < 0 {
		return
	}
	for b := []byte("\n\"bye\"\n\"off\"\n"); len(b) > 0 && time.Now().Before(end); {
		n, e := ttyResult(syscall.Write(int(fd), b))
		if e != nil {
			log.Println("Abmeldung am Display:", e)
			return
		}
		if b = b[n:]; n == 0 {
			time.Sleep(5 * time.Millisecond)
		}
	}
}

func run(name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, name, args...).Output()
}

// link wählt je nach Device das virtuelle Display oder den USB-Controller; Änderungen greifen sofort.
func link() {
	for {
		c := cfg()
		if c.Device == virtualDevice {
			virtual()
			continue
		}
		if flashing() {
			mu.Lock()
			state.USB, state.Panel = msg("setup_running"), nil
			mu.Unlock()
			time.Sleep(500 * time.Millisecond)
			continue
		}
		portMu.Lock()
		otherMu.Lock() // eine Abfrage an dieses Display läuft höchstens noch wenige Sekunden
		otherMu.Unlock()
		err := session(c)
		portMu.Unlock()
		mu.Lock()
		state.USB = asMsg(err)
		state.Panel = nil
		mu.Unlock()
		time.Sleep(3 * time.Second)
	}
}

// tty ist der serielle Anschluss, nicht blockierend: Read liefert ohne Daten 0, nil.
type tty int

func (t tty) Read(b []byte) (int, error) { return ttyResult(syscall.Read(int(t), b)) }
func (t tty) Write(b []byte) (int, error) {
	ttyMu.Lock()
	defer ttyMu.Unlock()
	return ttyResult(syscall.Write(int(t), b))
}
func (t tty) Close() error {
	ttyMu.Lock()
	defer ttyMu.Unlock()
	return syscall.Close(int(t))
}

func ttyResult(n int, e error) (int, error) {
	if e == syscall.EAGAIN || e == syscall.EINTR {
		return 0, nil
	}
	if n < 0 {
		n = 0
	}
	return n, e
}

func openPort(dev string) (port, error) {
	fd, err := syscall.Open(dev, syscall.O_RDWR|syscall.O_NOCTTY|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fail("port_missing", dev)
		}
		return nil, fail("port_error", dev+": "+err.Error())
	}
	if _, err = run("stty", "-F", dev, "raw", "-echo", "115200"); err != nil {
		syscall.Close(fd)
		return nil, fail("port_error", "stty: "+err.Error())
	}
	return tty(fd), nil
}

func setUSB(m Msg) {
	mu.Lock()
	state.USB = m
	mu.Unlock()
}

// reply übernimmt die Antwort des Controllers. ack = sie bezieht sich auf die gesendeten Alarme: Ein gerade
// eingeschalteter Controller kennt noch keine, das ist keine Quittierung.
func reply(line string, ack bool, usb Msg) bool {
	var v Panel
	if json.Unmarshal([]byte(line), &v) != nil || v.Pending == nil {
		return false
	}
	if ack {
		notePanel(v)
	}
	mu.Lock()
	state.Panel, state.LastReply, state.USB = &v, time.Now(), usb
	mu.Unlock()
	return true
}

// released: Die Anzeige muss den Anschluss abgeben.
func released(c Config) error {
	if flashing() {
		return fail("setup_running")
	}
	if cfg().Device != c.Device {
		return fail("device_changed")
	}
	return nil
}

// hello erkennt das Programm auf dem Controller mit einer winzigen Anfrage. Der Gerätetest liest USB nicht:
// Volle Pakete würden seinen Puffer verstopfen, dann käme auch die Unterbrechung zum Aufspielen nicht mehr durch.
func hello(r *lineReader, c Config) error {
	if e := writeAll(r.p, askVersion, time.Second); e != nil {
		return e
	}
	test, blank := "", false
	seen := func(l string) bool {
		if m := reTestLine.FindStringSubmatch(l); m != nil {
			test = m[1]
			return true
		}
		blank = blank || strings.Contains(l, ">>>") || l == "'?'"
		return blank || reply(l, false, msg("connected"))
	}
	setUSB(msg("searching"))
	end := time.Now().Add(testSilence)
	for time.Now().Before(end) {
		if e := released(c); e != nil {
			return e
		}
		ok, e := r.next(time.Second, seen)
		if e != nil {
			return e
		}
		if ok {
			break
		}
	}
	if blank {
		return fail("no_firmware")
	}
	// Gerätetest: nur mitlesen, nie senden
	last := time.Now()
	for test != "" {
		setUSB(msg("testing", test))
		if e := released(c); e != nil {
			return e
		}
		ok, e := r.next(time.Second, seen)
		if e != nil {
			return e
		}
		if ok {
			last = time.Now()
		} else if time.Since(last) > testSilence {
			return fail("test_ended")
		}
	}
	return nil // Antwort erhalten oder Firmware vor 1.0.0, die "?" nicht kennt
}

func session(c Config) error {
	p, err := openPort(c.Device)
	if err != nil {
		return err
	}
	defer p.Close()
	r := &lineReader{p: p}
	if err = hello(r, c); err != nil {
		return err
	}
	usbFD.Store(int64(p.(tty)))
	defer usbFD.Store(-1)
	key := &remoteKey{}
	select {
	case <-blinkAsk:
	default:
	}
	for len(keyDown) > 0 {
		<-keyDown // Drücke von vor der Verbindung verwerfen
	}
	mu.Lock()
	early := !ready(state.Snapshot)
	mu.Unlock()
	if early {
		// Bis zur ersten vollständigen Messung gehen keine Pakete raus. Schonfrist, damit das Display so lange nicht
		// "keine Daten" meldet, etwa nach einem Absturz ohne Abmeldung.
		if e := writeAll(p, []byte("\"bye\"\n"), 2500*time.Millisecond); e != nil {
			return e
		}
	}
	for sent := 0; ; {
		start := time.Now()
		if e := released(c); e != nil {
			return e
		}
		mu.Lock()
		s := state.Snapshot
		mu.Unlock()
		c = cfg()
		b, usb := askVersion, msg("checking")
		if ready(s) {
			var e error
			if b, e = wire(s, c); e != nil {
				return e
			}
			sent++
			usb = msg("connected")
		}
		if e := writeAll(p, b, 2500*time.Millisecond); e != nil {
			return e
		}
		// Erst ab dem zweiten Paket ist sicher, dass die Antwort nicht noch zu einer früheren Abfrage gehört
		if e := attend(r, key, start, func(l string) bool { return reply(l, sent > 1, usb) }); e != nil {
			return e
		}
	}
}
