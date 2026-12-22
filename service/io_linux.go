package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

// usbFD: offener USB-Port für die Abmeldung beim Herunterfahren (-1 = keiner).
var usbFD atomic.Int64

func init() { usbFD.Store(-1) }

// sayBye meldet dem Controller ein geordnetes Herunterfahren: 5 min Schonfrist statt Verbindungsalarm.
func sayBye() {
	if fd := usbFD.Load(); fd >= 0 {
		syscall.Write(int(fd), []byte("\"bye\"\n"))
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
			state.USB, state.Panel = "Controller wird eingerichtet", nil
			mu.Unlock()
			time.Sleep(500 * time.Millisecond)
			continue
		}
		portMu.Lock()
		err := session(c)
		portMu.Unlock()
		mu.Lock()
		state.USB = err.Error()
		state.Panel = nil
		mu.Unlock()
		time.Sleep(3 * time.Second)
	}
}

// tty ist der serielle Anschluss, nicht blockierend: Read liefert ohne Daten 0, nil.
type tty int

func (t tty) Read(b []byte) (int, error)  { return ttyResult(syscall.Read(int(t), b)) }
func (t tty) Write(b []byte) (int, error) { return ttyResult(syscall.Write(int(t), b)) }
func (t tty) Close() error                { return syscall.Close(int(t)) }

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
		return nil, fmt.Errorf("%s: %w", dev, err)
	}
	if _, err = run("stty", "-F", dev, "raw", "-echo", "115200"); err != nil {
		syscall.Close(fd)
		return nil, fmt.Errorf("stty: %w", err)
	}
	return tty(fd), nil
}

func setUSB(s string) {
	mu.Lock()
	state.USB = s
	mu.Unlock()
}

func reply(line string) bool {
	var v Panel
	if json.Unmarshal([]byte(line), &v) != nil || v.Pending == nil {
		return false
	}
	notePanel(v)
	mu.Lock()
	state.Panel, state.LastReply, state.USB = &v, time.Now(), "Verbunden"
	mu.Unlock()
	return true
}

// released: Die Anzeige muss den Anschluss abgeben.
func released(c Config) error {
	if flashing() {
		return fmt.Errorf("Controller wird eingerichtet")
	}
	if cfg().Device != c.Device {
		return fmt.Errorf("Gerät geändert")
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
			test = m[1] + "/8 " + m[2]
			return true
		}
		blank = blank || strings.Contains(l, ">>>") || l == "'?'"
		return blank || reply(l)
	}
	setUSB("Suche Controller-Programm")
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
		return fmt.Errorf("Controller ohne Firmware – unter „Controller einrichten“ aufspielen")
	}
	// Gerätetest: nur mitlesen, nie senden
	last := time.Now()
	for test != "" {
		setUSB("Gerätetest läuft · Seite " + test)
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
			return fmt.Errorf("Gerätetest beendet")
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
	for {
		start := time.Now()
		if e := released(c); e != nil {
			return e
		}
		mu.Lock()
		s := state.Snapshot
		mu.Unlock()
		c = cfg()
		b, e := wire(s, c)
		if e != nil {
			return e
		}
		if e = writeAll(p, b, 2500*time.Millisecond); e != nil {
			return e
		}
		ok, e := r.next(2500*time.Millisecond-time.Since(start), reply)
		if e != nil {
			return e
		}
		if !ok {
			return fmt.Errorf("Keine Antwort vom Display")
		}
		time.Sleep(2*time.Second - time.Since(start))
	}
}
