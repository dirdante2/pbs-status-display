package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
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
		err := session(c)
		mu.Lock()
		state.USB = err.Error()
		state.Panel = nil
		mu.Unlock()
		time.Sleep(3 * time.Second)
	}
}
func session(c Config) error {
	fd, err := syscall.Open(c.Device, syscall.O_RDWR|syscall.O_NOCTTY|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return fmt.Errorf("%s: %w", c.Device, err)
	}
	defer syscall.Close(fd)
	usbFD.Store(int64(fd))
	defer usbFD.Store(-1)
	if _, err = run("stty", "-F", c.Device, "raw", "-echo", "115200"); err != nil {
		return fmt.Errorf("stty: %w", err)
	}
	for {
		start := time.Now()
		mu.Lock()
		s := state.Snapshot
		mu.Unlock()
		if cfg().Device != c.Device {
			return fmt.Errorf("Gerät geändert")
		}
		c = cfg()
		b, e := wire(s, c)
		if e != nil {
			return e
		}
		var line []byte
		var buf [1024]byte
		ok := false
		for time.Since(start) < 2500*time.Millisecond {
			if len(b) > 0 {
				n, e := syscall.Write(fd, b)
				if e != nil && e != syscall.EAGAIN {
					return e
				}
				if n > 0 {
					b = b[n:]
				}
			}
			n, e := syscall.Read(fd, buf[:])
			if e != nil && e != syscall.EAGAIN {
				return e
			}
			for i := 0; i < n; i++ {
				if buf[i] == '\n' {
					var p Panel
					if json.Unmarshal(line, &p) == nil && p.Pending != nil {
						notePanel(p)
						mu.Lock()
						state.Panel = &p
						state.LastReply = time.Now()
						state.USB = "Verbunden"
						mu.Unlock()
						ok = true
					}
					line = nil
				} else if len(line) < 16384 {
					line = append(line, buf[i])
				}
			}
			if ok && len(b) == 0 {
				break
			}
			time.Sleep(25 * time.Millisecond)
		}
		if !ok || len(b) > 0 {
			return fmt.Errorf("Keine Antwort vom Display")
		}
		time.Sleep(2*time.Second - time.Since(start))
	}
}
