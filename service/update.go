package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"pbsdisplay"
	"pbsdisplay/firmware"
)

// Update aus der Webseite: prüfen (GitHub-Release), dann install.sh außerhalb dieses Dienstes starten (systemd-run),
// weil es ihn neu startet. Den Fortschritt schreibt install.sh nach update.json; dieselbe Datei sagt der neuen
// Version, dass sie danach einmal die Display-Firmware aufspielen soll.

//go:embed install.sh
var installer string

const (
	installDir    = "/opt/pbsdisplay"
	updateUnit    = "pbsdisplay-update"
	checkInterval = 24 * time.Hour
	retryInterval = 15 * time.Minute
	projectURL    = "https://github.com/dirdante2/pbs-status-display"
	updateLimit   = 10 * time.Minute // so lange darf eine Installation höchstens dauern
	autoRetry     = 12 * time.Hour   // so lange wartet die Automatik nach einer fehlgeschlagenen Installation
)

// releaseAPI lässt sich zum Testen umbiegen, install.sh kennt dafür PBSDISPLAY_URL.
var releaseAPI = func() string {
	if u := os.Getenv("PBSDISPLAY_API"); u != "" {
		return u
	}
	return "https://api.github.com/repos/dirdante2/pbs-status-display/releases?per_page=20"
}()

type release struct {
	Version string
	Date    string
	Changes []Changes
	URL     string
}

// UpdateRun ist update.json. Step: download, install, check, ok, failed, rolled_back.
// Firmware (nur von der App): waiting, running, ok, failed, skipped. Auto: von selbst gestartet, nicht per Klick.
type UpdateRun struct {
	Version, From, Step string
	Error               string `json:",omitempty"`
	Time                int64
	Firmware            string `json:",omitempty"`
	Auto                bool   `json:",omitempty"`
}

func (u UpdateRun) final() bool {
	return u.Step == "ok" || u.Step == "failed" || u.Step == "rolled_back"
}

var updates = struct {
	sync.Mutex
	checking bool
	at       time.Time
	latest   *release
	err      *Msg
	demo     *UpdateRun
}{}

// changelog sind die Änderungen aller Versionen bis zur laufenden.
var changelog = parseChangelog(pbsdisplay.Changelog)

func updatePath() string { return filepath.Join(filepath.Dir(configPath), "update.json") }

// versionParts zerlegt X.Y.Z oder X.Y.Z.A (eigener Build) in Zahlen.
func versionParts(v string) (p [4]int, ok bool) {
	f := strings.Split(strings.TrimPrefix(v, "v"), ".")
	if len(f) < 3 || len(f) > 4 {
		return p, false
	}
	for i, s := range f {
		n, e := strconv.Atoi(s)
		if e != nil || n < 0 {
			return p, false
		}
		p[i] = n
	}
	return p, true
}

// newer: a ist eine höhere Version als b. Unlesbares ist nie neuer.
func newer(a, b string) bool {
	x, ok := versionParts(a)
	y, ok2 := versionParts(b)
	if !ok || !ok2 {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}

// fetchRelease holt die veröffentlichten Versionen; Changes enthält alle, die neuer als die laufende sind.
func fetchRelease() (*release, error) {
	if demoMode {
		time.Sleep(700 * time.Millisecond)
		now := time.Now().Format(time.RFC3339)
		return &release{Version: "9.9.9", Date: now, URL: projectURL + "/releases", Changes: []Changes{{"9.9.9", now, []Change{
			{"new", "Demo: Das Update wird nur vorgeführt, installiert wird nichts."}, {"fixed", "Demo: So sieht ein behobener Fehler aus."}}}}}, nil
	}
	c := http.Client{Timeout: 15 * time.Second}
	q, e := http.NewRequest("GET", releaseAPI, nil)
	if e != nil {
		return nil, e
	}
	q.Header.Set("Accept", "application/vnd.github+json")
	q.Header.Set("User-Agent", "pbsdisplay")
	r, e := c.Do(q)
	if e != nil {
		return nil, fail("update_offline")
	}
	defer r.Body.Close()
	var list []struct {
		Tag        string `json:"tag_name"`
		Body       string
		Published  string `json:"published_at"`
		URL        string `json:"html_url"`
		Draft      bool
		Prerelease bool
	}
	if r.StatusCode != 200 || json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&list) != nil {
		return nil, fail("update_check_failed", r.Status)
	}
	v := &release{Changes: []Changes{}}
	for _, d := range list {
		tag := strings.TrimPrefix(d.Tag, "v")
		if _, ok := versionParts(tag); !ok || d.Draft || d.Prerelease {
			continue
		}
		if v.Version == "" || newer(tag, v.Version) {
			v.Version, v.Date, v.URL = tag, d.Published, ""
			if strings.HasPrefix(d.URL, "https://github.com/") {
				v.URL = d.URL
			}
		}
		if newer(tag, version) {
			v.Changes = append(v.Changes, Changes{tag, d.Published, parseChanges(d.Body)})
		}
	}
	if v.Version == "" {
		return nil, fail("update_check_failed", "releases")
	}
	sort.SliceStable(v.Changes, func(i, j int) bool { return newer(v.Changes[i].Version, v.Changes[j].Version) })
	return v, nil
}

// updateDue: Die nächste Prüfung steht an; nach einem Fehlschlag (etwa ohne Internet) schon früher.
func updateDue(last time.Time, failed *Msg) bool {
	if failed != nil {
		return time.Since(last) >= retryInterval
	}
	return time.Since(last) >= checkInterval
}

// watchUpdates prüft von selbst auf neue Versionen, auch wenn niemand die Webseite öffnet. Installiert wird
// nur mit Config.AutoUpdate von selbst; der Aufruf je Minute holt nach, was gerade nicht ging.
func watchUpdates() {
	for ; ; time.Sleep(time.Minute) {
		checkUpdate(false)
		autoInstall()
	}
}

// checkUpdate fragt im Hintergrund nach einer neuen Version, von selbst höchstens einmal am Tag.
func checkUpdate(force bool) {
	updates.Lock()
	defer updates.Unlock()
	if updates.checking || !force && !updateDue(updates.at, updates.err) {
		return
	}
	updates.checking = true
	go func() {
		v, e := fetchRelease()
		updates.Lock()
		updates.checking, updates.at, updates.err = false, time.Now(), nil
		if e != nil {
			m := asMsg(e)
			updates.err = &m
		} else {
			updates.latest = v
		}
		updates.Unlock()
		if e == nil {
			autoInstall()
		}
	}()
}

// available: neuere Version oder "". Aufruf nur mit updates-Sperre.
func available() string {
	if updates.latest != nil && newer(updates.latest.Version, version) {
		return updates.latest.Version
	}
	return ""
}

func updateBadge() string {
	updates.Lock()
	defer updates.Unlock()
	return available()
}

func readRun() *UpdateRun {
	if demoMode {
		updates.Lock()
		defer updates.Unlock()
		if updates.demo == nil {
			return nil
		}
		v := *updates.demo
		return &v
	}
	b, e := os.ReadFile(updatePath())
	v := new(UpdateRun)
	if e != nil || json.Unmarshal(b, v) != nil {
		return nil
	}
	if !v.final() && time.Since(time.Unix(v.Time, 0)) > updateLimit {
		v.Step, v.Error = "failed", "timeout"
	}
	return v
}

func writeRun(v UpdateRun) error {
	if demoMode {
		updates.Lock()
		updates.demo = &v
		updates.Unlock()
		return nil
	}
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}
	return writeFile(updatePath(), append(b, '\n'), 0600)
}

// installing: Es läuft gerade eine Installation.
func installing() bool {
	v := readRun()
	return v != nil && !v.final()
}

// canInstall: Nur die Installation unter /opt/pbsdisplay mit systemd kann sich selbst aktualisieren.
func canInstall() bool {
	if demoMode {
		return true
	}
	exe, e := os.Executable()
	if e != nil || filepath.Dir(exe) != installDir || os.Geteuid() != 0 {
		return false
	}
	_, e = exec.LookPath("systemd-run")
	return e == nil
}

func getUpdate(w http.ResponseWriter, r *http.Request) {
	run, can, list, c := readRun(), canInstall(), displays(), cfg()
	mu.Lock()
	fw, j := firmwareState(), job
	mu.Unlock()
	updates.Lock()
	v := map[string]interface{}{"Version": version, "Checking": updates.checking, "Checked": nil, "Latest": updates.latest,
		"Available": available(), "Error": updates.err, "Run": run, "Supported": can, "Firmware": fw, "Displays": list, "Job": j, "Changelog": changelog, "Project": projectURL,
		"AutoUpdate": c.AutoUpdate, "AutoFirmware": c.AutoFirmware}
	if !updates.at.IsZero() {
		v["Checked"] = updates.at
	}
	updates.Unlock()
	send(w, v)
}

func postUpdateCheck(w http.ResponseWriter, r *http.Request) {
	checkUpdate(true)
	w.WriteHeader(202)
}

var installMu sync.Mutex

func postUpdateInstall(w http.ResponseWriter, r *http.Request) {
	e := beginInstall(false)
	if e == nil {
		w.WriteHeader(202)
		return
	}
	status := 409
	if c := asMsg(e).Code; c == "save_failed" || c == "update_start" {
		status = 500
	}
	sendError(w, status, e)
}

// beginInstall startet die Installation der neuen Version, per Klick oder von selbst (auto).
func beginInstall(auto bool) error {
	installMu.Lock()
	defer installMu.Unlock()
	v := updateBadge()
	switch {
	case v == "":
		return fail("update_none")
	case !canInstall():
		return fail("update_unsupported")
	case installing():
		return fail("update_running")
	case jobRunning():
		return fail("job_running")
	}
	run := UpdateRun{Version: v, From: version, Step: "download", Time: time.Now().Unix(), Auto: auto}
	if e := writeRun(run); e != nil {
		return fail("save_failed", e.Error())
	}
	if demoMode {
		go demoUpdate(run)
	} else if e := startInstaller(v, auto); e != nil {
		run.Step, run.Error = "failed", e.Error()
		writeRun(run)
		return fail("update_start", e.Error())
	}
	return nil
}

// autoAllowed: Die Automatik darf v installieren. Eine zurückgerollte Version fasst sie nie wieder an, sonst
// begänne nach jedem Rückfall alles von vorn; eine fehlgeschlagene (etwa ohne Internet) erst nach autoRetry.
func autoAllowed(run *UpdateRun, v string, now time.Time) bool {
	if run == nil || run.Version != v {
		return true
	}
	return run.Step == "failed" && now.Sub(time.Unix(run.Time, 0)) >= autoRetry
}

// autoInstall installiert eine gefundene neue Version von selbst, wenn das eingeschaltet ist.
func autoInstall() {
	v := updateBadge()
	if v == "" || !cfg().AutoUpdate || !canInstall() || installing() || jobRunning() || !autoAllowed(readRun(), v, time.Now()) {
		return
	}
	if e := beginInstall(true); e != nil {
		log.Println("Automatisches Update auf", v, "nicht gestartet:", e)
		return
	}
	log.Println("Automatisches Update auf", v, "gestartet")
}

// startInstaller startet dieses Programm mit -update als eigene systemd-Einheit: Sie überlebt den Neustart des
// Dienstes, und der feste Name verhindert zwei Installationen gleichzeitig.
func startInstaller(v string, auto bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	conf, e := filepath.Abs(configPath)
	if e != nil {
		return e
	}
	args := []string{"--quiet", "--collect", "--unit=" + updateUnit, "--property=RuntimeMaxSec=480"}
	for _, k := range []string{"PBSDISPLAY_URL", "PBSDISPLAY_API"} {
		if x := os.Getenv(k); x != "" {
			args = append(args, "--setenv="+k+"="+x)
		}
	}
	args = append(args, installDir+"/pbsdisplay", "-config", conf, "-update", v)
	if auto {
		args = append(args, "-auto")
	}
	out, e := exec.CommandContext(ctx, "systemd-run", args...).CombinedOutput()
	if e != nil {
		return fmt.Errorf("%w %s", e, strings.TrimSpace(string(out)))
	}
	return nil
}

// runInstaller führt das eingebettete install.sh aus (Aufruf über -update).
func runInstaller(v string, auto bool) int {
	if _, ok := versionParts(v); !ok {
		log.Println("Version ungültig:", v)
		return 2
	}
	args := []string{"-s", "--", "--from-app", "--version", v}
	if auto {
		args = append(args, "--auto")
	}
	c := exec.Command("sh", args...)
	c.Stdin, c.Stdout, c.Stderr = strings.NewReader(installer), os.Stdout, os.Stderr
	if e := c.Run(); e != nil {
		log.Println("Installation:", e)
		return 1
	}
	return 0
}

// afterUpdate läuft nach jedem Start: Hat gerade ein Update aus der Webseite geklappt, bekommt das Display einmal die
// neue Firmware. Erst wenn install.sh den Start bestätigt hat, sonst träfe ein Rückfall ein halb bespieltes Gerät.
func afterUpdate() {
	v := readRun()
	if v == nil {
		return
	}
	if v.Firmware == "waiting" || v.Firmware == "running" {
		// Der Dienst wurde mittendrin beendet; ohne Abschluss bliebe die Update-Seite für immer im Fortschritt stehen.
		v.Firmware = "failed"
		if e := writeRun(*v); e != nil {
			log.Println("update.json:", e)
		}
		return
	}
	if v.Version != version || v.Firmware != "" {
		return
	}
	for end := time.Now().Add(3 * time.Minute); !v.final(); {
		if time.Now().After(end) {
			return
		}
		time.Sleep(time.Second)
		if v = readRun(); v == nil {
			return
		}
	}
	if v.Step != "ok" || v.Firmware != "" {
		return
	}
	set := func(s string) {
		v.Firmware = s
		if e := writeRun(*v); e != nil {
			log.Println("update.json:", e)
		}
	}
	if v.Auto && !cfg().AutoFirmware {
		set("skipped") // die Update-Seite zeigt die ältere Firmware mit Verweis auf das Display
		return
	}
	set("waiting")
	dev := cfg().Device
	if dev == virtualDevice {
		set("skipped")
		return
	}
	if !awaitVersion(2 * time.Minute) {
		set("failed") // nicht verbunden oder im Gerätetest: Die Seite verweist auf das Display-Gerät
		return
	}
	mu.Lock()
	old := newer(firmware.Version, panelVersion())
	mu.Unlock()
	if !old {
		set("ok")
		return
	}
	set("running") // vor dem Versuch: Bricht er ab, wird er nicht von selbst wiederholt
	if e := startJob(dev, "firmware", false); e != nil {
		set("failed")
		return
	}
	for flashing() {
		time.Sleep(500 * time.Millisecond)
	}
	mu.Lock()
	ok := job.Done
	mu.Unlock()
	if ok {
		set("ok")
	} else {
		set("failed")
	}
}

// awaitVersion wartet, bis das Display seine Firmware-Version gemeldet hat.
func awaitVersion(limit time.Duration) bool {
	for end := time.Now().Add(limit); time.Now().Before(end); time.Sleep(500 * time.Millisecond) {
		mu.Lock()
		v := panelVersion()
		mu.Unlock()
		if v != "" {
			return true
		}
	}
	return false
}

func demoUpdate(v UpdateRun) {
	for _, s := range []string{"install", "check", "ok"} {
		time.Sleep(1500 * time.Millisecond)
		v.Step = s
		writeRun(v)
	}
	if v.Auto && !cfg().AutoFirmware {
		v.Firmware = "skipped"
		writeRun(v)
		return
	}
	v.Firmware = "running"
	writeRun(v)
	if e := startJob(demoChoices()["Serial"][0], "firmware", false); e == nil {
		for flashing() {
			time.Sleep(200 * time.Millisecond)
		}
	}
	v.Firmware = "ok"
	writeRun(v)
}
