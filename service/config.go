package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

//go:embed edit.html
var editHTML []byte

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
		return fmt.Errorf("Webadresse ist nur in der Datei änderbar")
	}
	if c.Device != virtualDevice && !strings.HasPrefix(c.Device, "/dev/serial/by-id/") && !reTTY.MatchString(c.Device) {
		return fmt.Errorf("USB-Gerät: „virtuell“, /dev/serial/by-id/… oder /dev/ttyACM…")
	}
	if strings.Contains(c.Device, "..") {
		return fmt.Errorf("USB-Gerät ungültig")
	}
	if c.Shelly != "" && !reURL.MatchString(c.Shelly) {
		return fmt.Errorf("Shelly: http://IP-oder-Name, ohne Pfad")
	}
	if c.ShellyChannel < 0 || c.ShellyChannel > 15 {
		return fmt.Errorf("Shelly-Kanal: 0 bis 15")
	}
	if !reIface.MatchString(c.Interface) {
		return fmt.Errorf("Netzwerkschnittstelle ungültig")
	}
	for _, d := range c.Disks {
		if !strings.HasPrefix(d, "/dev/") || strings.Contains(d, "..") {
			return fmt.Errorf("Laufwerk ungültig: %s", d)
		}
	}
	for _, n := range c.NICs {
		if !reIface.MatchString(n) || n == "" {
			return fmt.Errorf("Netzwerkkarte ungültig: %s", n)
		}
	}
	for _, p := range c.Pools {
		if !rePool.MatchString(p) {
			return fmt.Errorf("Poolname ungültig: %s", p)
		}
	}
	if !valid(c) {
		return fmt.Errorf("Werte außerhalb der Grenzen")
	}
	return nil
}

// saveConfig schreibt atomar (temporäre Datei + Umbenennen).
func saveConfig(c Config) error {
	if demoMode {
		return nil // Demo: Änderungen nur im Speicher
	}
	b, e := json.MarshalIndent(c, "", "  ")
	if e != nil {
		return e
	}
	tmp := configPath + ".neu"
	if e = os.WriteFile(tmp, append(b, '\n'), 0640); e != nil {
		return e
	}
	return os.Rename(tmp, configPath)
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
	c := cfg()
	have := map[string]bool{}
	for _, d := range append(append([]string{}, c.Disks...), c.Ignored...) {
		have[d] = true
		if real, e := filepath.EvalSymlinks(d); e == nil {
			have[real] = true
		}
	}
	var added []string
	for _, p := range localDisks() {
		real, _ := filepath.EvalSymlinks(p)
		if !have[p] && !have[real] {
			added = append(added, p)
			have[p], have[real] = true, true
		}
	}
	if len(added) == 0 {
		return
	}
	c.Disks = append(append([]string{}, c.Disks...), added...)
	if e := saveConfig(c); e != nil {
		log.Println("Neue Laufwerke nicht gespeichert:", e)
		return
	}
	mu.Lock()
	state.Config = c
	mu.Unlock()
	log.Println("Neue Laufwerke aufgenommen:", strings.Join(added, ", "))
}

// ignoredList: abgewählte Einträge merken, wieder angehakte vergessen.
func ignoredList(oldList, oldIgnored, newList []string) []string {
	keep := map[string]bool{}
	for _, d := range newList {
		keep[d] = true
	}
	r := []string{}
	seen := map[string]bool{}
	for _, d := range append(append([]string{}, oldIgnored...), oldList...) {
		if !keep[d] && !seen[d] {
			seen[d] = true
			r = append(r, d)
		}
	}
	return r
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
	c := cfg()
	have := map[string]bool{}
	for _, n := range append(append([]string{}, c.NICs...), c.IgnoredNICs...) {
		have[n] = true
	}
	var added []string
	for _, n := range physNICs() {
		if !have[n] {
			added = append(added, n)
		}
	}
	if len(added) == 0 {
		return
	}
	c.NICs = append(append([]string{}, c.NICs...), added...)
	if e := saveConfig(c); e != nil {
		log.Println("Neue Netzwerkkarten nicht gespeichert:", e)
		return
	}
	mu.Lock()
	state.Config = c
	mu.Unlock()
	log.Println("Neue Netzwerkkarten aufgenommen:", strings.Join(added, ", "))
}

// choices: vorhandene Laufwerke, Pools und serielle Geräte als Auswahl im Formular.
func choices() map[string][]string {
	if demoMode {
		return demoChoices()
	}
	r := map[string][]string{"Disks": {}, "Pools": {}, "Serial": {}, "NICs": physNICs()}
	for _, p := range glob("/dev/disk/by-id/*") {
		n := filepath.Base(p)
		if strings.Contains(n, "-part") {
			continue
		}
		for _, pre := range []string{"ata-", "nvme-", "scsi-", "usb-"} {
			if strings.HasPrefix(n, pre) && !strings.HasPrefix(n, "nvme-eui.") {
				r["Disks"] = append(r["Disks"], p)
				break
			}
		}
	}
	if b, e := run("zpool", "list", "-H", "-o", "name"); e == nil {
		r["Pools"] = strings.Fields(string(b))
	}
	r["Serial"] = append(r["Serial"], glob("/dev/serial/by-id/*")...)
	for _, v := range r {
		sort.Strings(v)
	}
	return r
}

func serveConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"Config": cfg(), "Choices": choices()})
	case "POST":
		var c Config
		d := json.NewDecoder(io.LimitReader(r.Body, 65536))
		d.DisallowUnknownFields()
		if e := d.Decode(&c); e != nil {
			http.Error(w, "Ungültige Daten", 400)
			return
		}
		old := cfg()
		c.Ignored = ignoredList(old.Disks, old.Ignored, c.Disks)
		c.IgnoredNICs = ignoredList(old.NICs, old.IgnoredNICs, c.NICs)
		if e := checkConfig(c, old); e != nil {
			http.Error(w, e.Error(), 400)
			return
		}
		if e := saveConfig(c); e != nil {
			http.Error(w, "Speichern fehlgeschlagen: "+e.Error(), 500)
			return
		}
		mu.Lock()
		state.Config = c
		mu.Unlock()
		w.WriteHeader(204)
	default:
		w.WriteHeader(405)
	}
}
