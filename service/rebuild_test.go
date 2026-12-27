package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"pbsdisplay/firmware"
)

// badFacts: Messwerte mit allen Fehlerarten.
func badFacts() Facts {
	return Facts{CPU: "97%", Temp: "93C", SlowDone: true, Root: &Store{Name: "/", Pct: 34, Free: 55 * (1 << 30)},
		Stores: []Store{{Name: "a", Pct: 50, Free: 1 << 40}, {Name: "b", Missing: true}},
		Pools: []Pool{{"a", "ONLINE", "60%", &Scan{"RESILVER", 45, 3900}, &PoolErrors{}}, {"c", "DEGRADED", "20%", &Scan{"SCRUB", -1, -1}, &PoolErrors{1, 2, 3, 4}},
			{Name: "b", Health: missing}},
		PoolIO: map[string][2]float64{"a": {12.3e6, 4e6}},
		Disks:  []Disk{{"ata-X", "OK", "40C"}, {"ata-Y", diskFailed, "61C"}, {"nvme-Z", missing, "--"}, {"ata-S", "STANDBY", "--"}},
		Tasks:  &TaskSum{Running: 0, Done: 3, Fail: 2, Failed: []string{"Backup vm/1 01.12 00:00:01", "Verify a 01.12 00:00:02"}},
		NICs: []NIC{{Name: "enp1s0", Speed: "2.5 Gbit/s", Master: "bond0", In: "1.0", Out: "2.0", Temp: "48C", Up: true, RX: 1.5 * (1 << 40), TX: 2.5 * (1 << 30)},
			{Name: "enp2s0", In: "--", Out: "--", Temp: "--", RX: -1, TX: 0}, {Name: "enp3s0", Speed: "100 Mbit/s", Half: true, Up: true, In: "0.0", Out: "0.0", Temp: "--"}},
		Shelly: &ShellyValue{}}
}

// ohne laufende Vorgänge, die gab es beim Festhalten der Seiten noch nicht
func demoFacts() Facts {
	f := demoSnapshot(0).f
	f.Active = nil
	return f
}

// testdata/menu_de.json ist die Ausgabe vor dem Umbau: Die deutschen Seiten müssen gleich bleiben.
func TestMenuGolden(t *testing.T) {
	b, e := os.ReadFile("testdata/menu_de.json")
	var want map[string][]struct {
		Title string
		Lines []string
		Sub   []struct {
			Title string
			Lines []string
		}
	}
	if e != nil || json.Unmarshal(b, &want) != nil {
		t.Fatal(e)
	}
	alarms := []Alarm{{"backup", "vm/1 01.12 00:00:01"}, {"disk_missing", "nvme-Z"}, {"pool_missing", "b"}}
	for name, got := range map[string][]Menu{"demo": buildMenu(demoFacts(), nil, german), "fehler": buildMenu(badFacts(), alarms, german),
		"start": buildMenu(Facts{}, nil, german), "leer": buildMenu(Facts{SlowDone: true}, nil, german)} {
		if len(got) != len(want[name]) {
			t.Fatal(name, len(got))
		}
		for i, m := range got {
			w := want[name][i]
			if m.Title != w.Title || !reflect.DeepEqual(m.Lines, w.Lines) || len(m.Sub) != len(w.Sub) {
				t.Errorf("%s: %q statt %q", name, m, w)
				continue
			}
			for j, p := range m.Sub {
				if p.Title != w.Sub[j].Title || !reflect.DeepEqual(p.Lines, w.Sub[j].Lines) {
					t.Errorf("%s: %q statt %q", name, p, w.Sub[j])
				}
			}
		}
	}
}

// Die Alarmtexte sind am Display die Kennung: deutsch unverändert, beide Sprachen umkehrbar.
func TestAlarmText(t *testing.T) {
	for want, a := range map[string]Alarm{"CPU Temperatur": {Code: "cpu_temp"}, "RAM voll": {Code: "ram_full"}, "RAM heiss Modul 1": {"ram_hot", "1"},
		"Netzwerkkarte heiss e": {"nic_hot", "e"}, "Netzwerkkarte fehlt e": {"nic_missing", "e"}, "Netzwerkkarte ohne Link e": {"nic_link", "e"},
		"System / voll": {Code: "root_full"}, "Store fehlt s": {"store_missing", "s"}, "Store voll s": {"store_full", "s"}, "ZFS Zustand p DEGRADED": {"pool_state", "p DEGRADED"},
		"ZFS voll p": {"pool_full", "p"}, "ZFS Fehler p": {"pool_error", "p"}, "Pool fehlt p": {"pool_missing", "p"}, "Disk fehlt d": {"disk_missing", "d"},
		"Disk heiss d": {"disk_hot", "d"}, "SMART d": {"smart", "d"}, "Backup vm": {"backup", "vm"}, "Verify vm": {"verify", "vm"}, "USB / Host": {Code: "link"}, "Weitere Alarme": {Code: "more"}} {
		if a.text(german) != want {
			t.Error(a.text(german), want)
		}
		for _, l := range []string{german, english} {
			if b, ok := parseAlarm(a.text(l)); !ok || b != a {
				t.Error(l, a, b)
			}
		}
		if (a.task() || a.Code == lostCode) && a.text(english) != want {
			t.Error("muss in beiden Sprachen gleich sein:", want)
		}
	}
}

// Jeder Text fürs Display hat eine Übersetzung und passt in 32 ASCII-Zeichen.
func TestDisplayTexts(t *testing.T) {
	src := ""
	for _, f := range []string{"menu.go", "ui.go", "virtual.go", "remote.go"} {
		b, _ := os.ReadFile(f)
		src += string(b)
	}
	n := 0
	for _, re := range []string{`\btf?\(("(?:[^"\\]|\\.)*")`, `\btrf?\([^,"]+(?:\(\))?(?:\.lang\(\))?, ("(?:[^"\\]|\\.)*")`} {
		for _, m := range regexp.MustCompile(re).FindAllStringSubmatch(src, -1) {
			var s string
			json.Unmarshal([]byte(m[1]), &s)
			n++
			if _, ok := englishText[s]; !ok {
				t.Errorf("ohne Übersetzung: %q", s)
			}
		}
	}
	if n < 50 {
		t.Fatal("Texte nicht gefunden", n)
	}
	verbs := regexp.MustCompile(`%[-+.0-9]*[a-z%]`)
	for de, en := range englishText {
		if !reflect.DeepEqual(verbs.FindAllString(de, -1), verbs.FindAllString(en, -1)) {
			t.Errorf("Platzhalter: %q %q", de, en)
		}
		if ascii(en) != en || ascii(de) != de {
			t.Errorf("nicht ASCII: %q %q", de, en)
		}
	}
	big := demoFacts()
	big.CPU, big.Temp, big.Power, big.Cores, big.Threads, big.RAM = "100%", "100C", "125.5W", 64, 128, "100%"
	for _, l := range []string{german, english} {
		for _, f := range []Facts{demoFacts(), badFacts(), {}, {SlowDone: true}, big} {
			for _, m := range buildMenu(f, []Alarm{{Code: "cpu_temp"}}, l) {
				for _, p := range append([]Page{m.Page}, m.Sub...) {
					for _, s := range append([]string{p.Title}, p.Lines...) {
						if len(s) > width || ascii(s) != s {
							t.Errorf("%s %d %q", l, len(s), s)
						}
					}
				}
			}
		}
	}
	// Mit Firmware 1.2.0 gleiche Hinweise auf beiden Seiten
	for _, s := range []string{"1: Anzeigen", "2: Quittieren", "Keine Verbindung"} {
		if !strings.Contains(string(firmware.UI), `"`+s+`"`) || !strings.Contains(string(firmware.UI), `"`+englishText[s]+`"`) {
			t.Error("ui.py:", s)
		}
	}
	if !strings.Contains(string(testProgram(english)), "\nLANG = \"en\"\n") || !strings.HasPrefix(string(firmware.Main), "# MicroPython, RP2040 Zero\n") {
		t.Error("Firmware-Kennzeichen")
	}
}

func ids(menu []Menu) string {
	s := []string{}
	for _, m := range menu {
		x := m.ID
		for _, p := range m.Sub {
			x += "," + strings.TrimPrefix(p.ID, m.ID+"/")
		}
		s = append(s, x)
	}
	return strings.Join(s, " ")
}

func TestArrange(t *testing.T) {
	menu := buildMenu(badFacts(), []Alarm{{Code: "ram_full"}}, german)
	seen := map[string]bool{}
	for _, m := range menu {
		for _, p := range append([]Page{m.Page}, m.Sub...) {
			if seen[p.ID] || p.ID == "" || !dynamicPage(p.ID) && !rePage.MatchString(p.ID) {
				t.Fatal("ID", p.ID)
			}
			seen[p.ID] = true
		}
	}
	normal := "alarme,1 uebersicht,cpu,strom,ram,host speicher,system,store:a,store:b,pool:a,pool:c,pool:b backups,1,2 datentraeger,ata-X,ata-Y,nvme-Z,ata-S netz,enp1s0,enp2s0,enp3s0"
	for _, c := range []struct {
		order, hidden []string
		want          string
	}{
		{nil, nil, normal},
		{[]string{"netz", "alarme", "speicher/pool:a", "netz/enp2s0", "weg", "netz"}, nil,
			"alarme,1 netz,enp2s0,enp1s0,enp3s0 uebersicht,cpu,strom,ram,host speicher,pool:a,system,store:a,store:b,pool:c,pool:b backups,1,2 datentraeger,ata-X,ata-Y,nvme-Z,ata-S"},
		{nil, []string{"alarme", "alarme/1", "backups/1", "uebersicht", "speicher", "netz/enp1s0", "netz/enp2s0", "netz/enp3s0", "datentraeger"}, "alarme,1 backups,1,2 netz"},
	} {
		if g := ids(arrange(menu, Config{Order: c.order, Hidden: c.hidden})); g != c.want {
			t.Errorf("%s\n%s", g, c.want)
		}
	}
	if ids(menu) != normal {
		t.Fatal("Vorlage verändert")
	}
	all := []string{"uebersicht", "speicher", "backups", "datentraeger", "netz"}
	if m := arrange(menu, Config{Hidden: all}); ids(m) != "alarme,1" {
		t.Fatal(ids(m))
	}
}

func TestMergeLayout(t *testing.T) {
	c := Config{Order: []string{"netz", "datentraeger/weg", "speicher", "backups"}, Hidden: []string{"datentraeger/weg", "speicher"}}
	if e := mergeLayout(&c, []string{"backups", "speicher", "netz", "netz"}, []string{"backups", "nichtgezeigt"}); e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(c.Order, []string{"backups", "speicher", "netz", "datentraeger/weg"}) || !reflect.DeepEqual(c.Hidden, []string{"backups", "datentraeger/weg"}) {
		t.Fatal(c.Order, c.Hidden)
	}
	for _, bad := range [][]string{{"alarme"}, {"backups/1"}, {"fremd"}, {"netz/a\nb"}, make([]string, maxPages+1)} {
		if mergeLayout(&c, bad, nil) == nil {
			t.Fatal(bad)
		}
	}
	if mergeLayout(&c, []string{"backups"}, []string{}) != nil || slices.Contains(c.Hidden, "backups") {
		t.Fatal("wieder einblenden")
	}
}

func TestPick(t *testing.T) {
	// "neu" kam erst nach dem Öffnen der Seite dazu und darf nicht als abgewählt gelten
	list, ign := pick{Shown: []string{"a", "b", "c"}, Selected: []string{"a", "c"}}.apply([]string{"a", "b", "neu"}, []string{"c", "x"})
	if !reflect.DeepEqual(list, []string{"a", "neu", "c"}) || !reflect.DeepEqual(ign, []string{"x", "b"}) {
		t.Fatal(list, ign)
	}
}

// Viele Fehler in einer Nacht: Das Paket bleibt klein, Hardwarealarme und einstellbare Seiten bleiben erhalten.
func TestManyAlarms(t *testing.T) {
	for _, n := range []int{40, 300} {
		s := Snapshot{f: badFacts()}
		s.f.Tasks.Failed = nil
		for i := 0; i < n; i++ {
			a := Alarm{"backup", fmt.Sprintf("vm/%d-ein-recht-langer-name 01.12 00:00:%02d", i, i%60)}
			s.Alarms = append(s.Alarms, a)
			s.f.Tasks.Failed = append(s.f.Tasks.Failed, a.text(german))
		}
		s.alarm("smart", "ata-Y")
		s.alarm("pool_missing", "b")
		sortAlarms(s.Alarms)
		b, e := wire(s, Config{IdleSeconds: 60, AlarmSeconds: 60, OfflineSeconds: 20, Order: []string{"backups", "netz"}})
		var pkt []json.RawMessage
		var alarms []string
		if e != nil || len(b) > packetMax || json.Unmarshal(b, &pkt) != nil || json.Unmarshal(pkt[1], &alarms) != nil {
			t.Fatal(n, len(b), e)
		}
		m, ok := parseMenus(pkt[0])
		if !ok || len(m) != 6 || len(m[2].Subs) != 3 || len(m[4].Subs) != 6 || len(m[5].Subs) != 4 {
			t.Fatal(n, "Seiten gekürzt", len(m))
		}
		if len(alarms) > maxAlarms+1 || !slices.Contains(alarms, "SMART ata-Y") || !slices.Contains(alarms, "Pool fehlt b") || slices.Contains(alarms, "Weitere Alarme") != (n > maxAlarms) {
			t.Fatal(n, alarms)
		}
		if n > maxAlarms {
			last := s.Alarms[0]
			for _, a := range s.Alarms {
				if a.task() && !slices.Contains(alarms, a.text(german)) {
					last = a
				}
			}
			notePanel(Panel{Pending: alarms})
			if taskAcked(last.text(german)) {
				t.Fatal("zu früh bestätigt")
			}
			notePanel(Panel{Pending: []string{}})
			if !taskAcked(last.text(german)) {
				t.Fatal("Rest nicht mitbestätigt", last)
			}
		}
	}
}

func tempConfig(t *testing.T) {
	t.Helper()
	old, path := state.Config, configPath
	configPath = filepath.Join(t.TempDir(), "config.json")
	b, _ := os.ReadFile("config.json")
	if e := os.WriteFile(configPath, b, 0600); e != nil {
		t.Fatal(e)
	}
	c, e := loadConfig(configPath)
	if e != nil {
		t.Fatal(e)
	}
	mu.Lock()
	state.Config = c
	mu.Unlock()
	t.Cleanup(func() { mu.Lock(); state.Config = old; mu.Unlock(); configPath = path })
}

func TestConfigParallel(t *testing.T) {
	tempConfig(t)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(3)
		go func() {
			defer wg.Done()
			updateConfig(func(c *Config) error { c.Disks = append(c.Disks, fmt.Sprintf("/dev/d%d", i)); return nil })
		}()
		go func() {
			defer wg.Done()
			updateConfig(func(c *Config) error { return mergeLayout(c, []string{"netz", "speicher"}, []string{"netz"}) })
		}()
		go func() {
			defer wg.Done()
			wire(Snapshot{f: badFacts()}, cfg())
		}()
	}
	wg.Wait()
	if len(cfg().Disks) != 20 {
		t.Fatal(cfg().Disks)
	}
	n := -5
	before := cfg()
	if updateConfig(ConfigPatch{IdleSeconds: &n, Disks: &pick{Shown: before.Disks}}.apply) == nil || !reflect.DeepEqual(cfg(), before) {
		t.Fatal("abgelehnte Änderung wirkt")
	}
	c, e := loadConfig(configPath)
	if e != nil || !reflect.DeepEqual(c.Disks, before.Disks) || !slices.Contains(c.Hidden, "netz") {
		t.Fatal(c, e)
	}
	// Felder einer neueren Version stören nicht
	os.WriteFile(configPath, []byte(`{"Neu":1,"Device":"virtuell","CPUAlarmC":90,"DiskAlarmC":55,"FullPercent":90,"IdleSeconds":60,"AlarmSeconds":60,"OfflineSeconds":20,"TaskHours":24}`), 0600)
	if _, e := loadConfig(configPath); e != nil {
		t.Fatal(e)
	}
}

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"0.4.0", "0.3.0", true}, {"v0.4.0", "0.3.0.28", true}, {"0.3.0", "0.3.0.28", false}, {"0.3.0.10", "0.3.0.9", true}, {"0.10.0", "0.9.9", true}, {"0.3.0", "0.3.0", false}, {"x", "0.1.0", false}, {"1.2.0", "", false}, {"1.2", "1.1.0", false}} {
		if newer(c.a, c.b) != c.want {
			t.Error(c)
		}
	}
}

// Nach einem Update bekommt das Display genau einmal die neue Firmware, aber nie nach einem Rückfall.
func TestAfterUpdate(t *testing.T) {
	tempConfig(t)
	oldPanel := state.Panel
	defer func() { mu.Lock(); state.Panel = oldPanel; mu.Unlock() }()
	run := func(v UpdateRun, dev, fw string) string {
		mu.Lock()
		state.Config.Device, state.Panel, job = dev, &Panel{Version: fw}, Job{}
		mu.Unlock()
		v.Time = time.Now().Unix()
		if e := writeRun(v); e != nil {
			t.Fatal(e)
		}
		afterUpdate()
		mu.Lock()
		defer mu.Unlock()
		return readRun().Firmware + "/" + job.Action
	}
	ok := UpdateRun{Version: version, Step: "ok"}
	const dev = "/dev/serial/by-id/fehlt"
	for _, c := range []struct {
		name    string
		v       UpdateRun
		dev, fw string
		want    string
	}{
		{"alt", ok, dev, "1.1.0", "failed/firmware"}, // Gerät gibt es nicht, der Versuch zählt
		{"aktuell", ok, dev, firmware.Version, "ok/"},
		{"virtuell", ok, virtualDevice, "1.0.0", "skipped/"},
		{"Rückfall", UpdateRun{Version: version, Step: "rolled_back"}, dev, "1.0.0", "/"},
		{"andere Version", UpdateRun{Version: "9.9.9", Step: "ok"}, dev, "1.0.0", "/"},
		{"abgebrochen", UpdateRun{Version: version, Step: "ok", Firmware: "running"}, dev, "1.0.0", "failed/"},
		{"schon versucht", UpdateRun{Version: version, Step: "ok", Firmware: "failed"}, dev, "1.0.0", "failed/"},
	} {
		if g := run(c.v, c.dev, c.fw); g != c.want {
			t.Error(c.name, g)
		}
	}
}

// Nach einem automatischen Update entscheidet der Schalter über das Display, nach einem Klick nicht.
func TestAfterAutoUpdate(t *testing.T) {
	tempConfig(t)
	oldPanel := state.Panel
	defer func() { mu.Lock(); state.Panel = oldPanel; mu.Unlock() }()
	for _, c := range []struct {
		auto, display bool
		want          string
	}{{true, false, "skipped"}, {true, true, "ok"}, {false, false, "ok"}} {
		mu.Lock()
		state.Config.Device, state.Panel, job = "/dev/serial/by-id/fehlt", &Panel{Version: firmware.Version}, Job{}
		mu.Unlock()
		if e := updateConfig(ConfigPatch{AutoUpdate: &c.auto, AutoFirmware: &c.display}.apply); e != nil {
			t.Fatal(e)
		}
		if x := cfg(); x.AutoUpdate != c.auto || x.AutoFirmware != c.display {
			t.Fatal("nicht gespeichert")
		}
		if e := writeRun(UpdateRun{Version: version, Step: "ok", Auto: c.auto, Time: time.Now().Unix()}); e != nil {
			t.Fatal(e)
		}
		afterUpdate()
		if g := readRun().Firmware; g != c.want {
			t.Error(c, g)
		}
	}
}

// Ein frisch gestartetes Display meldet keine offenen Alarme; das ist keine Bestätigung.
func TestRebootIsNoAck(t *testing.T) {
	const a = "Backup neustart 01.12 00:00:00"
	notePanel(Panel{Pending: []string{a}})
	reply(`{"pending":[]}`, false, msg("checking"))
	if taskAcked(a) {
		t.Fatal("bestätigt")
	}
	reply(`{"pending":[]}`, true, msg("connected"))
	if !taskAcked(a) {
		t.Fatal("nicht bestätigt")
	}
}
