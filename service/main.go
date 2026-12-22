package main

import (
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
)

//go:embed index.html
var html []byte

type Config struct {
	Device, Listen, Interface                                                                string
	Shelly                                                                                   string // Basis-URL einer Shelly-Steckdose (Gen2/3) für die Gesamtleistung, leer = aus
	ShellyChannel                                                                            int    // Kanal der Steckdose, zählt ab 0 (Steckdosenleiste: 0–3)
	Disks, Pools                                                                             []string
	Ignored                                                                                  []string // im Web abgewählte Laufwerke: nicht automatisch wieder aufnehmen
	NICs, IgnoredNICs                                                                        []string // überwachte Netzwerkkarten (automatisch aufgenommen) und im Web abgewählte
	CPUAlarmC, DiskAlarmC, FullPercent, IdleSeconds, AlarmSeconds, OfflineSeconds, TaskHours int
	RootFullPercent, PoolFullPercent, RAMPercent                                             int
	RAMTempC, NICTempC                                                                       int
}
type Snapshot struct {
	Menu          []Menu
	Alarms, Notes []string
	Updated       time.Time
	f             Facts
}

func (s *Snapshot) alarm(a string) { s.Alarms = append(s.Alarms, a) }
func (s *Snapshot) note(a string)  { s.Notes = append(s.Notes, a) }

type Panel struct {
	Display, Buzzer, Blink, Confirm bool
	Page, Sub                       int
	Pending                         []string
	Version                         string   // Firmware-Version, meldet der Controller selbst
	Remote                          bool     // Firmware versteht den Webknopf (ab 1.1.0)
	Lines                           []string `json:",omitempty"` // gezeigte Zeilen, leer = Anzeige aus
}
type Status struct {
	Config Config
	Snapshot
	Panel     *Panel
	LastReply time.Time
	USB       string
	Version   string
}

// version ist die App-Version (Dienst); die Firmware zählt eigenständig in firmware/main.py.
// Sie wird beim Build per -ldflags "-X main.version=X.Y.Z.A" gesetzt
var version = "0.3.0"
var mu sync.Mutex

// cfg liefert die aktuelle Konfiguration (im Web änderbar).
func cfg() Config {
	mu.Lock()
	defer mu.Unlock()
	return state.Config
}

var state Status

func pct(v int) bool { return v > 0 && v <= 100 }

// defaults ergänzt neue Schwellen in älteren Konfigurationen.
func defaults(c *Config) {
	for _, p := range []*int{&c.RootFullPercent, &c.PoolFullPercent} {
		if *p == 0 {
			*p = 90
		}
	}
	if c.RAMPercent == 0 {
		c.RAMPercent = 95
	}
	if c.RAMTempC == 0 {
		c.RAMTempC = 70
	}
	if c.NICTempC == 0 {
		c.NICTempC = 80
	}
}

func valid(c Config) bool {
	return c.Device != "" && c.IdleSeconds > 0 && c.IdleSeconds <= 3600 && c.AlarmSeconds > 0 && c.AlarmSeconds <= 600 && c.OfflineSeconds >= 6 && c.OfflineSeconds <= 600 && c.FullPercent > 0 && c.FullPercent <= 100 && c.CPUAlarmC > 0 && c.DiskAlarmC > 0 && c.TaskHours > 0 && c.TaskHours <= 8760 &&
		pct(c.RootFullPercent) && pct(c.PoolFullPercent) && pct(c.RAMPercent) && c.RAMTempC > 0 && c.NICTempC > 0
}
func ascii(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 32 || r > 126 {
			return '?'
		}
		return r
	}, s)
}

// Zeilenbreite des OLED: 256 px / 8 px Zeichen
const width = 32

func cut(v string) string {
	x := ascii(v)
	if len(x) > width {
		x = x[:width]
	}
	return x
}
func wirePage(p Page) []interface{} {
	r := []interface{}{cut(p.Title)}
	for _, l := range p.Lines {
		r = append(r, cut(l))
	}
	return r
}

// wire: [[[titel, z1, z2, z3, [[titel, z1, z2, z3], ...]], ...], alarme, idle, alarmdauer, offline, backup]
func wire(s Snapshot, c Config) ([]byte, error) {
	menu := make([][]Page, len(s.Menu))
	for i, m := range s.Menu {
		menu[i] = append([]Page{m.Page}, m.Sub...)
	}
	a := []string{}
	for _, v := range s.Alarms {
		a = append(a, ascii(v))
	}
	// 6. Feld: 1 = Backup läuft (LED pulsiert)
	busy := 0
	if s.f.Tasks != nil && s.f.Tasks.Running > 0 {
		busy = 1
	}
	for len(menu) > 0 {
		p := []interface{}{}
		for _, m := range menu {
			row := wirePage(m[0])
			sub := []interface{}{}
			for _, x := range m[1:] {
				sub = append(sub, wirePage(x))
			}
			p = append(p, append(row, sub))
		}
		b, err := json.Marshal([]interface{}{p, a, c.IdleSeconds, c.AlarmSeconds, c.OfflineSeconds, busy})
		if err != nil {
			return nil, err
		}
		if len(b) < 8000 {
			return append(b, '\n'), nil
		}
		// Platzmangel: zuerst hintere Unterseiten, dann hintere Hauptseiten
		last := len(menu) - 1
		for last >= 0 && len(menu[last]) == 1 {
			last--
		}
		if last >= 0 {
			menu[last] = menu[last][:len(menu[last])-1]
		} else {
			menu = menu[:len(menu)-1]
		}
	}
	return nil, fmt.Errorf("Zu viele Alarme oder keine Seiten")
}
func serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.URL.Path == "/display" || r.URL.Path == "/status" || r.URL.Path == "/alarmliste" {
		touchWeb()
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if r.URL.Path == "/config" {
		serveConfig(w, r)
		return
	}
	if r.URL.Path == "/shelly" {
		serveShelly(w, r)
		return
	}
	if r.URL.Path == "/controller" {
		serveSetup(w, r)
		return
	}
	if r.Method == "POST" && r.URL.Path == "/key" {
		mu.Lock()
		v := state.Config.Device == virtualDevice || remoteReady()
		mu.Unlock()
		b := make([]byte, 8)
		n, _ := io.ReadFull(io.LimitReader(r.Body, 8), b)
		switch {
		case !v:
			http.Error(w, "Controller nicht verbunden oder Firmware älter als 1.1.0", 409)
		case string(b[:n]) == "down" || string(b[:n]) == "up":
			select {
			case keyDown <- KeyEvent{string(b[:n]) == "down", time.Now()}:
			default:
			}
			w.WriteHeader(204)
		default:
			http.Error(w, "down oder up", 400)
		}
		return
	}
	if r.Method != "GET" {
		w.WriteHeader(405)
		return
	}
	switch r.URL.Path {
	case "/einstellungen":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(editHTML)
	case "/einrichten":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(setupHTML)
	case "/alarme":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(alarmsHTML)
	case "/alarmliste":
		serveAlarms(w, r)
	case "/display":
		mu.Lock()
		v := screen
		if state.Config.Device != virtualDevice {
			v = deviceScreen()
		}
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(v)
	case "/":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(html)
	case "/status":
		mu.Lock()
		v := state
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(v)
	default:
		http.NotFound(w, r)
	}
}
func combine(fast, slow Snapshot) Snapshot {
	s := Snapshot{Updated: time.Now(), f: fast.f}
	s.f.Stores, s.f.Root, s.f.Pools, s.f.Disks, s.f.Tasks, s.f.SlowDone = slow.f.Stores, slow.f.Root, slow.f.Pools, slow.f.Disks, slow.f.Tasks, slow.f.SlowDone
	for _, v := range []Snapshot{fast, slow} {
		s.Alarms = append(s.Alarms, v.Alarms...)
		s.Notes = append(s.Notes, v.Notes...)
	}
	sort.Strings(s.Alarms)
	s.Menu = buildMenu(s.f, s.Alarms)
	return s
}
func main() {
	path := flag.String("config", "config.json", "Konfiguration")
	demo := flag.Bool("demo", false, "Beispieldaten ohne USB")
	flag.Parse()
	f, err := os.Open(*path)
	if err != nil {
		log.Fatal(err)
	}
	var c Config
	d := json.NewDecoder(f)
	d.DisallowUnknownFields()
	err = d.Decode(&c)
	defaults(&c)
	if err != nil || !valid(c) {
		log.Fatal("Konfiguration ungueltig: ", err)
	}
	f.Close()
	configPath = *path
	if *demo {
		demoMode = true
		demoConfig(&c)
	}
	state.Config = c
	state.Version = version
	if *demo {
		state.USB = "Demo ohne USB"
		go demoLoop()
		go link()
	} else {
		state.USB = "Warte auf Controller"
		go monitor()
		go link()
	}
	// Herunterfahren (systemd stop/reboot): Controller abmelden, damit er nicht Alarm schlägt
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, os.Interrupt)
	go func() {
		<-sig
		sayBye()
		time.Sleep(300 * time.Millisecond)
		os.Exit(0)
	}()
	log.Println("Status auf", c.Listen)
	srv := http.Server{Addr: c.Listen, Handler: http.HandlerFunc(serve), ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
