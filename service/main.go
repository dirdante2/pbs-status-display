package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
)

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
	Language                                                                                 string    `json:",omitempty"` // de oder en, leer = de
	Average                                                                                  bool      `json:",omitempty"` // Durchschnitt über 20 Sekunden statt Live-Werten
	AutoUpdate, AutoFirmware                                                                 bool      `json:",omitempty"` // neue Versionen selbst installieren, danach auch das Display
	Order, Hidden                                                                            []string  `json:",omitempty"` // Seiten-IDs: Reihenfolge und ausgeblendete
	ServerName, ServerAddress, DisplayURL                                                    string    `json:",omitempty"` // Serverangaben für Webhooks, leer = nicht mitsenden
	Webhooks                                                                                 []Webhook `json:",omitempty"`
}

// clone kopiert auch die Listen: Eine geänderte Kopie darf die laufende Konfiguration nicht mitändern.
func (c Config) clone() Config {
	for _, l := range []*[]string{&c.Disks, &c.Pools, &c.Ignored, &c.NICs, &c.IgnoredNICs, &c.Order, &c.Hidden} {
		*l = slices.Clone(*l)
	}
	c.Webhooks = slices.Clone(c.Webhooks)
	for i := range c.Webhooks {
		h := &c.Webhooks[i]
		h.Events, h.Data, h.Schedule = slices.Clone(h.Events), slices.Clone(h.Data), h.Schedule.clone()
	}
	return c
}

func (c Config) lang() string {
	if validLang(c.Language) {
		return c.Language
	}
	return german
}

type Snapshot struct {
	Alarms  []Alarm
	Notes   []Msg
	Updated time.Time
	f       Facts
}

func (s *Snapshot) alarm(code string, arg ...string) {
	a := Alarm{Code: code}
	if len(arg) > 0 {
		a.Arg = arg[0]
	}
	s.Alarms = append(s.Alarms, a)
}
func (s *Snapshot) note(code string, arg ...string) { s.Notes = append(s.Notes, msg(code, arg...)) }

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
	USB       Msg
	Version   string
}

// version ist die App-Version (Dienst); die Firmware zählt eigenständig in firmware/main.py.
// Sie wird beim Build per -ldflags "-X main.version=X.Y.Z.A" gesetzt
var version = "0.7.0"
var mu sync.Mutex

// cfg liefert die aktuelle Konfiguration (im Web änderbar).
func cfg() Config {
	mu.Lock()
	defer mu.Unlock()
	return state.Config
}

// started: Beginn des Dienstes, siehe settle().
var started = time.Now()

// startDelay: So lange nach dem Start des Dienstes gibt es keine Alarme. Beim Einschalten des Servers sind Netzwerk,
// Laufwerke und Datastores noch nicht alle da.
const startDelay = time.Minute

// settle kennzeichnet Messungen aus der Startzeit und nimmt ihnen die Alarme.
func settle(s *Snapshot, age time.Duration) {
	if age < startDelay {
		s.f.Starting, s.Alarms = true, nil
	}
}

// ready: Die Messung darf ans USB-Display und in die Webhooks. Während der Startzeit fehlen die Alarme; das Display
// hielte sie für behoben und würde bereits bestätigte danach erneut melden.
func ready(s Snapshot) bool { return !s.Updated.IsZero() && !s.f.Starting }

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
		pct(c.RootFullPercent) && pct(c.PoolFullPercent) && pct(c.RAMPercent) && c.RAMTempC > 0 && c.NICTempC > 0 && (c.Language == "" || validLang(c.Language))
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

// packetMax: So viel nimmt der Controller je Zeile an (8192 Byte Puffer).
const packetMax = 8000

// wire: [[[titel, z1, z2, z3, [[titel, z1, z2, z3], ...]], ...], alarme, idle, alarmdauer, offline, backup, sprache, laufende Jobs]
func wire(s Snapshot, c Config) ([]byte, error) {
	busy := s.f.Tasks != nil && s.f.Tasks.Running > 0
	send, omitted := limitAlarms(s.Alarms)
	noteOmitted(omitted)
	texts := []string{}
	for _, a := range send {
		texts = append(texts, a.text(c.lang()))
	}
	return pack(arrange(buildMenu(s.f, s.Alarms, c.lang()), c), texts, busy, jobIcons(s.f.Active), c)
}

func pack(menu []Menu, alarms []string, busy bool, icons string, c Config) ([]byte, error) {
	a := []string{}
	for _, v := range alarms {
		a = append(a, ascii(v))
	}
	// 6. Feld: 1 = Backup läuft (LED pulsiert)
	run := 0
	if busy {
		run = 1
	}
	for i := range menu {
		if dynamicPage(menu[i].ID+"/") && len(menu[i].Sub) > maxAlarms {
			menu[i].Sub = menu[i].Sub[:maxAlarms]
		}
	}
	for len(menu) > 0 {
		p := []interface{}{}
		for _, m := range menu {
			sub := []interface{}{}
			for _, x := range m.Sub {
				sub = append(sub, wirePage(x))
			}
			p = append(p, append(wirePage(m.Page), sub))
		}
		b, err := json.Marshal([]interface{}{p, a, c.IdleSeconds, c.AlarmSeconds, c.OfflineSeconds, run, c.lang(), icons})
		if err != nil {
			return nil, err
		}
		if len(b) < packetMax {
			return append(b, '\n'), nil
		}
		menu = trim(menu)
	}
	return nil, fail("packet_size")
}

// trim nimmt bei Platzmangel eine Seite weg: zuerst einzelne Backup-Fehler und Alarme (sie stehen auch in der
// Alarmliste), dann hintere Unterseiten, dann hintere Hauptseiten.
func trim(menu []Menu) []Menu {
	cut := func(i int) []Menu {
		menu[i].Sub = menu[i].Sub[:len(menu[i].Sub)-1]
		return menu
	}
	for _, id := range []string{"backups", "alarme"} {
		for i := range menu {
			if menu[i].ID == id && len(menu[i].Sub) > 0 {
				return cut(i)
			}
		}
	}
	for i := len(menu) - 1; i >= 0; i-- {
		if len(menu[i].Sub) > 0 {
			return cut(i)
		}
	}
	return menu[:len(menu)-1]
}
func combine(fast, slow Snapshot) Snapshot {
	s := Snapshot{Updated: time.Now(), f: fast.f}
	s.f.Stores, s.f.Root, s.f.Pools, s.f.Disks, s.f.Tasks, s.f.Active, s.f.SlowDone = slow.f.Stores, slow.f.Root, slow.f.Pools, slow.f.Disks, slow.f.Tasks, slow.f.Active, slow.f.SlowDone
	s.f.Jobs = slow.f.Jobs
	for _, v := range []Snapshot{fast, slow} {
		s.Alarms = append(s.Alarms, v.Alarms...)
		s.Notes = append(s.Notes, v.Notes...)
	}
	all := s
	s.Alarms = nil
	for _, a := range all.Alarms {
		if !covered(a, all) {
			s.Alarms = append(s.Alarms, a)
		}
	}
	sortAlarms(s.Alarms)
	return s
}

// loadConfig liest die Konfiguration. Unbekannte Felder (etwa von einer neueren Version) stören nicht.
func loadConfig(path string) (c Config, e error) {
	b, e := os.ReadFile(path)
	if e != nil {
		return c, e
	}
	if e = json.Unmarshal(b, &c); e != nil {
		return c, e
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if e := d.Decode(new(Config)); e != nil {
		log.Println("Konfiguration:", e)
	}
	defaults(&c)
	if !valid(c) {
		return c, errors.New("Werte außerhalb der Grenzen")
	}
	return c, nil
}

// defaultConfig: config.json im aktuellen Ordner, sonst neben dem Programm (für Aufrufe von Hand).
func defaultConfig() string {
	const name = "config.json"
	if _, e := os.Stat(name); e != nil {
		if exe, e := os.Executable(); e == nil {
			return filepath.Join(filepath.Dir(exe), name)
		}
	}
	return name
}

func main() {
	path := flag.String("config", defaultConfig(), "Konfiguration")
	demo := flag.Bool("demo", false, "Beispieldaten ohne USB")
	demoSetup := flag.Bool("demo-setup", false, "wie -demo, beginnt aber mit der Ersteinrichtung und verlangt die Anmeldung")
	reset := flag.Bool("reset-password", false, "Passwort löschen, die Webseite fragt danach nach einem neuen")
	update := flag.String("update", "", "diese Version installieren (ruft die Webseite auf)")
	auto := flag.Bool("auto", false, "zu -update: Die App hat das Update selbst gestartet")
	flag.Parse()
	configPath = *path
	if *reset {
		if e := resetPassword(); e != nil {
			log.Fatal(e)
		}
		fmt.Println("Passwort gelöscht. Webseite öffnen und ein neues festlegen.")
		fmt.Println("Password removed. Open the web page and choose a new one.")
		return
	}
	if *update != "" {
		os.Exit(runInstaller(*update, *auto))
	}
	c, err := loadConfig(*path)
	if err != nil {
		log.Fatal("Konfiguration ungültig: ", err)
	}
	if *demo = *demo || *demoSetup; *demo {
		demoMode, demoLogin = true, *demoSetup
		demoConfig(&c)
	}
	state.Config = c
	state.Version = version
	go watchUpdates()
	if *demo {
		state.USB = msg("virtual")
		go demoLoop()
		go link()
	} else {
		state.USB = msg("waiting")
		go monitor()
		go link()
		go afterUpdate()
		go watchWebhooks() // nicht in der Demo: Dort sendet nur „Test senden“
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
	srv := http.Server{Addr: c.Listen, Handler: handler(), ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
