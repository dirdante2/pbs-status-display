package main

import (
	"encoding/json"
	"errors"
	"log"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
)

// configPath ist die Konfigurationsdatei (-config); Änderungen aus dem Web werden dort gespeichert.
var configPath string

var (
	reTTY   = regexp.MustCompile(`^/dev/tty(ACM|USB)[0-9]+$`)
	rePool  = regexp.MustCompile(`^[A-Za-z0-9_.:-]{1,64}$`)
	reIface = regexp.MustCompile(`^[A-Za-z0-9_.-]{0,15}$`)
	reURL   = regexp.MustCompile(`^https?://[A-Za-z0-9.-]+(:[0-9]{1,5})?/?$`)
)

// checkConfig prüft eine Konfiguration aus dem Web; Listen ist dort nicht änderbar.
func checkConfig(c, old Config) error {
	if c.Listen != old.Listen {
		return fail("bad_input")
	}
	if c.Device != virtualDevice && !strings.HasPrefix(c.Device, "/dev/serial/by-id/") && !reTTY.MatchString(c.Device) || strings.Contains(c.Device, "..") {
		return fail("bad_device")
	}
	if c.Shelly != "" && !reURL.MatchString(c.Shelly) {
		return fail("bad_shelly")
	}
	if c.ShellyChannel < 0 || c.ShellyChannel > 15 {
		return fail("bad_input")
	}
	if !reIface.MatchString(c.Interface) {
		return fail("bad_interface", c.Interface)
	}
	for _, d := range c.Disks {
		if !strings.HasPrefix(d, "/dev/") || strings.Contains(d, "..") {
			return fail("bad_disk", d)
		}
	}
	for _, n := range c.NICs {
		if !reIface.MatchString(n) || n == "" {
			return fail("bad_interface", n)
		}
	}
	for _, p := range c.Pools {
		if !rePool.MatchString(p) {
			return fail("bad_pool", p)
		}
	}
	if e := checkServer(c); e != nil {
		return e
	}
	if !valid(c) {
		return fail("bad_range")
	}
	return nil
}

// saveMu: Lesen, Ändern und Speichern der Konfiguration laufen immer am Stück (Webseite, neue Laufwerke, Einrichtung).
var saveMu sync.Mutex

var errUnchanged = errors.New("unverändert")

// updateConfig ist der einzige Weg, die laufende Konfiguration zu ändern. f bekommt eine eigene Kopie.
func updateConfig(f func(*Config) error) error {
	saveMu.Lock()
	defer saveMu.Unlock()
	c := cfg().clone()
	if e := f(&c); e == errUnchanged {
		return nil
	} else if e != nil {
		return e
	}
	if e := saveConfig(c); e != nil {
		return fail("save_failed", e.Error())
	}
	mu.Lock()
	state.Config = c
	mu.Unlock()
	return nil
}

// recheck stößt die langsame Prüfung (Laufwerke, Pools, Backups) sofort an statt nach höchstens einer Minute.
var recheck = make(chan struct{}, 1)

func checkNow() {
	select {
	case recheck <- struct{}{}:
	default:
	}
}

// writeFile schreibt atomar (temporäre Datei + Umbenennen).
func writeFile(path string, b []byte, mode os.FileMode) error {
	tmp := path + ".neu"
	f, e := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
	if e != nil {
		return e
	}
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	if x := f.Close(); e == nil {
		e = x
	}
	if e != nil {
		os.Remove(tmp)
		return e
	}
	return os.Rename(tmp, path)
}

func saveConfig(c Config) error {
	if demoMode {
		return nil // Demo: Änderungen nur im Speicher
	}
	b, e := json.MarshalIndent(c, "", "  ")
	if e != nil {
		return e
	}
	return writeFile(configPath, append(b, '\n'), 0640)
}

// localDisks: fest eingebaute Laufwerke (ata-, nvme-, scsi-; ohne Partitionen, ohne USB),
// je physischem Gerät nur ein Name (ata-/nvme- vor scsi-).
func localDisks() []string {
	var names []string
	for _, pre := range []string{"ata-", "nvme-", "scsi-"} {
		for _, p := range glob("/dev/disk/by-id/" + pre + "*") {
			n := filepath.Base(p)
			if !strings.Contains(n, "-part") && !strings.HasPrefix(n, "nvme-eui.") && !strings.HasPrefix(n, "nvme-nvme.") {
				names = append(names, p)
			}
		}
	}
	seen := map[string]bool{}
	var r []string
	for _, p := range names {
		real, e := filepath.EvalSymlinks(p)
		if e != nil || seen[real] {
			continue
		}
		seen[real] = true
		r = append(r, p)
	}
	return r
}

// autoAddDisks nimmt neu erkannte Laufwerke dauerhaft in die erwarteten Disks auf.
// Entfernen nur über die Einstellungen im Web, damit ein Ausfall als „Disk fehlt“ gemeldet bleibt.
func autoAddDisks() {
	found := localDisks()
	var added []string
	e := updateConfig(func(c *Config) error {
		have := map[string]bool{}
		for _, d := range append(slices.Clone(c.Disks), c.Ignored...) {
			have[d], have[realPath(d)] = true, true
		}
		for _, p := range found {
			if real := realPath(p); !have[p] && !have[real] {
				added = append(added, p)
				have[p], have[real] = true, true
			}
		}
		if len(added) == 0 {
			return errUnchanged
		}
		c.Disks = append(c.Disks, added...)
		return nil
	})
	if e != nil {
		log.Println("Neue Laufwerke nicht gespeichert:", e)
	} else if len(added) > 0 {
		log.Println("Neue Laufwerke aufgenommen:", strings.Join(added, ", "))
	}
}

func realPath(p string) string {
	if real, e := filepath.EvalSymlinks(p); e == nil {
		return real
	}
	return p
}

// pick ist eine Auswahl aus dem Web: was die Seite angeboten hat und was davon angehakt war. Was erst danach
// erkannt wurde, steht in keiner der beiden Listen und bleibt unverändert.
type pick struct{ Shown, Selected []string }

func (p pick) apply(list, ignored []string) (newList, newIgnored []string) {
	newList, newIgnored = []string{}, []string{}
	add := func(l *[]string, v string) {
		if !slices.Contains(*l, v) {
			*l = append(*l, v)
		}
	}
	for _, v := range list {
		if !slices.Contains(p.Shown, v) || slices.Contains(p.Selected, v) {
			add(&newList, v)
		}
	}
	for _, v := range p.Selected {
		add(&newList, v)
	}
	for _, v := range append(slices.Clone(ignored), p.Shown...) {
		if !slices.Contains(newList, v) {
			add(&newIgnored, v)
		}
	}
	return
}

// physNICs: physische Netzwerkkarten (mit Gerät, ohne bond/bridge/vlan).
func physNICs() []string {
	var r []string
	for _, p := range glob("/sys/class/net/*") {
		if _, e := os.Stat(p + "/device"); e == nil {
			r = append(r, filepath.Base(p))
		}
	}
	return r
}

// autoAddNICs nimmt neue Netzwerkkarten dauerhaft in die Überwachung auf (Entfernen nur im Web).
func autoAddNICs() {
	found := physNICs()
	var added []string
	e := updateConfig(func(c *Config) error {
		for _, n := range found {
			if !slices.Contains(c.NICs, n) && !slices.Contains(c.IgnoredNICs, n) {
				added = append(added, n)
			}
		}
		if len(added) == 0 {
			return errUnchanged
		}
		c.NICs = append(c.NICs, added...)
		return nil
	})
	if e != nil {
		log.Println("Neue Netzwerkkarten nicht gespeichert:", e)
	} else if len(added) > 0 {
		log.Println("Neue Netzwerkkarten aufgenommen:", strings.Join(added, ", "))
	}
}

// diskChoices: alle Laufwerke, je Gerät nur ein Name. Steht eines schon in der Konfiguration, zählt dieser Name.
func diskChoices(c Config) []string {
	r := []string{}
	seen := map[string]bool{}
	add := func(p string) {
		if real := realPath(p); !seen[real] {
			seen[real] = true
			r = append(r, p)
		}
	}
	all := localDisks()
	for _, p := range glob("/dev/disk/by-id/usb-*") {
		if !strings.Contains(filepath.Base(p), "-part") {
			all = append(all, p)
		}
	}
	for _, p := range append(slices.Clone(c.Disks), c.Ignored...) {
		if _, e := os.Stat(p); e == nil {
			add(p)
		}
	}
	for _, p := range all {
		add(p)
	}
	return r
}

// choices: vorhandene Laufwerke, Pools, Netzwerkkarten und Anschlüsse als Auswahl in den Einstellungen.
func choices() map[string][]string {
	if demoMode {
		return demoChoices()
	}
	r := map[string][]string{"Disks": diskChoices(cfg()), "Pools": {}, "Serial": {}, "NICs": append([]string{}, physNICs()...), "Interfaces": {}}
	if b, e := run("zpool", "list", "-H", "-o", "name"); e == nil {
		r["Pools"] = append(r["Pools"], strings.Fields(string(b))...)
	}
	r["Serial"] = append(r["Serial"], glob("/dev/serial/by-id/*")...)
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && !n.IP.IsLoopback() {
				r["Interfaces"] = append(r["Interfaces"], i.Name)
				break
			}
		}
	}
	for _, v := range r {
		sort.Strings(v)
	}
	return r
}

// ConfigPatch enthält nur die Felder, die eine Einstellungsseite wirklich ändert.
type ConfigPatch struct {
	Device, Interface, Shelly, Language                                                         *string
	ShellyChannel, CPUAlarmC, DiskAlarmC, FullPercent, IdleSeconds, AlarmSeconds                *int
	OfflineSeconds, TaskHours, RootFullPercent, PoolFullPercent, RAMPercent, RAMTempC, NICTempC *int
	Average                                                                                     *bool
	ServerName, ServerAddress, DisplayURL                                                       *string
	Disks, Pools, NICs                                                                          *pick
}

func (p ConfigPatch) apply(c *Config) error {
	old := *c
	src, dst := reflect.ValueOf(p), reflect.ValueOf(c).Elem()
	for i := 0; i < src.NumField(); i++ {
		if f := src.Field(i); !f.IsNil() && f.Type() != reflect.TypeOf((*pick)(nil)) {
			dst.FieldByName(src.Type().Field(i).Name).Set(f.Elem())
		}
	}
	if p.Disks != nil {
		c.Disks, c.Ignored = p.Disks.apply(c.Disks, c.Ignored)
	}
	if p.NICs != nil {
		c.NICs, c.IgnoredNICs = p.NICs.apply(c.NICs, c.IgnoredNICs)
	}
	if p.Pools != nil {
		c.Pools, _ = p.Pools.apply(c.Pools, nil)
	}
	return checkConfig(*c, old)
}
