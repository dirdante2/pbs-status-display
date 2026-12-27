package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Inhalt der Webhook-Nachrichten. fields() ist die einzige Quelle: Nachricht, Zusatzdaten und die
// Platzhalterliste der Webseite benutzen dieselben Schlüssel und Werte.

// field ist ein Wert mit festem Schlüssel. Value nil = nicht vorhanden, wird nie durch etwas anderes ersetzt.
type field struct {
	Key, Group string // Group: message oder eine Auswahl aus webhookData
	Label      string
	Unit       string `json:",omitempty"`
	Value      any
}

func (f field) text() string {
	switch v := f.Value.(type) {
	case nil:
		return ""
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	return fmt.Sprint(f.Value)
}

const messageGroup = "message"

// webhookData sind die wählbaren Daten: jede Serverangabe einzeln, dazu Gruppen von Messwerten.
var webhookData = []string{"server_name", "server_address", "display_url", "system", "storage", "disks", "backups", "network", "power"}

// webTexts sind die Texte der Webseite; Webhooks benutzen dieselben Sätze für Alarme.
var webTexts = sync.OnceValue(func() map[string]map[string]string {
	r := map[string]map[string]string{}
	for _, l := range []string{german, english} {
		m := map[string]string{}
		if b, e := webFiles.ReadFile("web/i18n/" + l + ".json"); e == nil {
			json.Unmarshal(b, &m)
		}
		r[l] = m
	}
	return r
})

// say liefert einen Text der Webseite; vars sind Paare aus Name und Wert.
func say(lang, key string, vars ...string) string {
	s := webTexts()[lang][key]
	if s == "" {
		return key
	}
	for i := 0; i+1 < len(vars); i += 2 {
		vars[i] = "{" + vars[i] + "}"
	}
	return strings.TrimSpace(strings.NewReplacer(vars...).Replace(s))
}

var reTaskArg = regexp.MustCompile(`^(.*) (\d\d)\.(\d\d) (\d\d:\d\d):\d\d$`)

// sentence ist der Alarm als Satz, wie auf der Webseite (web/js/names.js).
func (a Alarm) sentence(lang string) string {
	name, state, when := a.Arg, "", ""
	switch {
	case strings.HasPrefix(a.Code, "disk_") || a.Code == "smart":
		name = diskLabel(a.Arg)
	case a.Code == "pool_state":
		name, state = poolOf(a), a.Arg[strings.LastIndex(a.Arg, " ")+1:]
	case a.task():
		if m := reTaskArg.FindStringSubmatch(a.Arg); m != nil {
			name, when = m[1], say(lang, "taskdate", "day", m[2], "month", m[3], "time", m[4])
		}
	}
	return say(lang, "alarm."+a.Code, "name", name, "state", state, "when", when)
}

// title ist die Alarmart als Überschrift.
func (a Alarm) title(lang string) string {
	for _, d := range catalog {
		for _, c := range d.Codes {
			if c == a.Code {
				return say(lang, "alarmtype."+d.ID)
			}
		}
	}
	return a.Code
}

// diskLabel: ata-WDC_WD80_SERIAL → WDC WD80 (SERIAL)
func diskLabel(id string) string {
	for _, p := range []string{"ata-", "nvme-", "scsi-", "usb-"} {
		id = strings.TrimPrefix(id, p)
	}
	i := strings.LastIndex(id, "_")
	if i <= 0 {
		return strings.ReplaceAll(id, "_", " ")
	}
	return strings.ReplaceAll(id[:i], "_", " ") + " (" + id[i+1:] + ")"
}

func round(v float64, digits int) float64 {
	p := math.Pow(10, float64(digits))
	return math.Round(v*p) / p
}

// measured macht aus der kurzen Schreibweise der Messwerte ("41C", "9%", "3.1 MB/s") eine Zahl, "--" bleibt leer.
func measured(s string) any {
	s = strings.TrimSpace(strings.TrimRight(s, "CW%MBs/ "))
	if v, e := strconv.ParseFloat(s, 64); e == nil {
		return v
	}
	return nil
}

func given(s string) any {
	if s == "" || s == "--" {
		return nil
	}
	return s
}

func positive(v float64, unit float64, digits int) any {
	if v <= 0 {
		return nil
	}
	return round(v/unit, digits)
}

var reNoKey = regexp.MustCompile(`[^A-Za-z0-9]+`)

const gib = 1 << 30

// fields liefert alle Schlüssel in fester Reihenfolge, auch die ohne Wert.
func fields(c Config, s Snapshot, ev Event) []field {
	f, lang := s.f, c.lang()
	list := []field{}
	used := map[string]bool{}
	add := func(group, key, label, unit string, v any) {
		list = append(list, field{key, group, label, unit, v})
	}
	l := func(de, en string) string {
		if lang == english {
			return en
		}
		return de
	}
	// named bildet den eindeutigen Anfang der Schlüssel eines Stores, Pools, Laufwerks oder einer Karte.
	named := func(kind, name string) string {
		base := kind + "_" + strings.Trim(reNoKey.ReplaceAllString(name, "_"), "_")
		k := base
		for i := 2; used[k]; i++ {
			k = fmt.Sprintf("%s_%d", base, i)
		}
		used[k] = true
		return k + "_"
	}

	add(messageGroup, "title", l("Überschrift", "Title"), "", given(ev.Title))
	add(messageGroup, "message", l("Nachricht", "Message"), "", given(ev.Message))
	add(messageGroup, "urgency", l("Dringlichkeit", "Urgency"), "", given(ev.Urgency))
	add(messageGroup, "type", l("Art", "Type"), "", given(ev.Type))
	add(messageGroup, "time", l("Zeitpunkt", "Time"), "", ev.Time.Format(time.RFC3339))
	add(messageGroup, "alarm", l("Alarmart", "Alarm type"), "", given(ev.Alarm))
	add(messageGroup, "target", l("Betrifft", "Concerns"), "", given(ev.Target))

	add("server_name", "server_name", l("Servername", "Server name"), "", given(c.ServerName))
	add("server_address", "server_address", l("Öffentliche Adresse", "Public address"), "", given(c.ServerAddress))
	add("display_url", "display_url", l("Display-Webseite", "Display web page"), "", given(c.DisplayURL))

	host, _ := os.Hostname()
	if demoMode {
		host = "pbs-demo"
	}
	add("system", "system_hostname", "Hostname", "", given(host))
	add("system", "system_version", l("App-Version", "App version"), "", version)
	add("system", "system_uptime", l("Laufzeit", "Uptime"), "", given(f.Up))
	add("system", "system_cpu", l("CPU-Last", "CPU load"), "%", measured(f.CPU))
	add("system", "system_temp", l("CPU-Temperatur", "CPU temperature"), "°C", measured(f.Temp))
	add("system", "system_power", l("CPU-Leistung", "CPU power"), "W", measured(f.Power))
	add("system", "system_ram", l("RAM belegt", "RAM used"), "%", measured(f.RAM))
	add("system", "system_ram_used_gib", l("RAM belegt", "RAM used"), "GiB", positive(f.RAMUsed, gib, 1))
	add("system", "system_ram_total_gib", l("RAM gesamt", "RAM total"), "GiB", positive(f.RAMTotal, gib, 1))

	var rootPct, rootFree any
	if f.Root != nil {
		rootPct, rootFree = round(f.Root.Pct, 1), round(f.Root.Free/gib, 1)
	}
	add("storage", "root_pct", l("Systemspeicher belegt", "System drive used"), "%", rootPct)
	add("storage", "root_free_gib", l("Systemspeicher frei", "System drive free"), "GiB", rootFree)
	for _, x := range f.Stores {
		k, name := named("store", x.Name), "Datastore "+x.Name+" "
		var pct, free any
		state := missing
		if x.Offline {
			state = storeOffline
		} else if !x.Missing {
			pct, free, state = round(x.Pct, 1), round(x.Free/gib, 1), "OK"
		}
		add("storage", k+"state", name+l("Zustand", "state"), "", state)
		add("storage", k+"pct", name+l("belegt", "used"), "%", pct)
		add("storage", k+"free_gib", name+l("frei", "free"), "GiB", free)
	}
	for _, x := range f.Pools {
		k, name := named("pool", x.Name), l("ZFS-Pool ", "ZFS pool ")+x.Name+" "
		add("storage", k+"state", name+l("Zustand", "state"), "", given(x.Health))
		add("storage", k+"pct", name+l("belegt", "used"), "%", measured(x.Cap))
	}
	for _, x := range f.Disks {
		k, name := named("disk", x.ID), diskLabel(x.ID)+" "
		add("disks", k+"state", name+l("Zustand", "state"), "", given(x.Health))
		add("disks", k+"temp", name+l("Temperatur", "temperature"), "°C", measured(x.Temp))
	}

	var running, done, failed any
	if f.Tasks != nil {
		running, done, failed = f.Tasks.Running, f.Tasks.Done, f.Tasks.Fail
	}
	active := []string{}
	for _, a := range f.Active {
		active = append(active, a.label(lang))
	}
	span := fmt.Sprintf(" (%dh)", c.TaskHours)
	add("backups", "backup_running", l("Laufende Backups", "Backups running"), "", running)
	add("backups", "backup_ok", l("Backups erfolgreich", "Backups succeeded")+span, "", done)
	add("backups", "backup_failed", l("Backups und Prüfungen mit Fehler", "Backups and verifications failed")+span, "", failed)
	add("backups", "backup_active", l("Läuft gerade", "Running now"), "", given(strings.Join(active, ", ")))

	add("network", "network_interface", l("Netzwerkanschluss", "Network interface"), "", given(f.Iface))
	add("network", "network_ip", l("IP-Adresse", "IP address"), "", given(f.IP))
	add("network", "network_in", l("Empfang", "Receiving"), "MB/s", measured(f.In))
	add("network", "network_out", l("Senden", "Sending"), "MB/s", measured(f.Out))
	for _, x := range f.NICs {
		k, link := named("nic", x.Name), "down"
		if x.Up {
			link = "up"
		}
		add("network", k+"link", x.Name+" Link", "", link)
		add("network", k+"speed", x.Name+" "+l("Geschwindigkeit", "speed"), "", given(x.Speed))
	}

	var watt, kwh, volt any
	if x := f.Shelly; x != nil && x.OK {
		watt, kwh, volt = round(x.W, 1), round(x.Wh/1000, 1), round(x.V, 0)
	}
	add("power", "power_watt", l("Stromverbrauch", "Power draw"), "W", watt)
	add("power", "power_kwh", l("Energie", "Energy"), "kWh", kwh)
	add("power", "power_volt", l("Spannung", "Voltage"), "V", volt)
	return list
}

// Schlüssel mit Namen von Geräten: Ob es das Gerät gerade gibt, prüft das Speichern nicht.
var reNamedKey = regexp.MustCompile(`^(store_\w+_(state|pct|free_gib)|pool_\w+_(state|pct)|disk_\w+_(state|temp)|nic_\w+_(link|speed))$`)

var rePlace = regexp.MustCompile(`\{\{\s*(\w+)\s*\}\}`)

const detailsKey = "details"

var fixedKeys = sync.OnceValue(func() map[string]bool {
	m := map[string]bool{detailsKey: true}
	for _, f := range fields(Config{}, Snapshot{}, Event{}) {
		m[f.Key] = true
	}
	return m
})

// checkPlaces lehnt unbekannte Platzhalter ab.
func checkPlaces(s string) error {
	for _, m := range rePlace.FindAllStringSubmatch(s, -1) {
		k := m[1]
		if !fixedKeys()[k] && !reNamedKey.MatchString(k) {
			return fail("webhook_placeholder", m[0])
		}
	}
	if i := strings.Index(rePlace.ReplaceAllString(s, ""), "{{"); i >= 0 {
		return fail("webhook_placeholder", "{{")
	}
	return nil
}

// fill setzt Werte ein. Eine Zeile entfällt, wenn alle ihre Platzhalter leer sind. places: Es gab welche.
func fill(s string, values map[string]string) (out string, places bool) {
	lines := []string{}
	for _, line := range strings.Split(s, "\n") {
		found, filled := false, false
		line = rePlace.ReplaceAllStringFunc(line, func(p string) string {
			v := values[rePlace.FindStringSubmatch(p)[1]]
			found, filled = true, filled || v != ""
			return v
		})
		places = places || found
		if !found || filled {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n"), places
}

// isJSON: Beginnt die Nachricht mit einer geschweiften Klammer, ist sie JSON, mit einem Platzhalter {{…}} aber Text.
func isJSON(text string) bool {
	t := strings.TrimSpace(text)
	return strings.HasPrefix(t, "{") && !strings.HasPrefix(t, "{{")
}

// parseJSON liest genau ein Objekt; der Fehler nennt die Zeile.
func parseJSON(text string) (v map[string]any, e error) {
	d := json.NewDecoder(strings.NewReader(text))
	d.UseNumber()
	at := int64(len(text))
	if e = d.Decode(&v); e == nil {
		at = d.InputOffset()
		if rest := strings.TrimLeft(text[at:], " \t\r\n"); rest != "" {
			at = int64(len(text) - len(rest))
			e = errors.New("nach dem Objekt folgt noch etwas")
		}
	} else if x := (*json.SyntaxError)(nil); errors.As(e, &x) {
		at = max(x.Offset-1, 0)
	}
	if e != nil {
		return nil, fail("webhook_json", strconv.Itoa(1+strings.Count(text[:min(at, int64(len(text)))], "\n")))
	}
	return v, nil
}

// fillJSON setzt Werte nur in Zeichenketten ein; keep = false: Der Eintrag entfällt, weil nichts übrig blieb.
func fillJSON(v any, values map[string]string) (r any, keep bool) {
	switch x := v.(type) {
	case string:
		s, places := fill(x, values)
		return s, !places || s != ""
	case []any:
		list := []any{}
		for _, e := range x {
			if e, ok := fillJSON(e, values); ok {
				list = append(list, e)
			}
		}
		return list, true
	case map[string]any:
		for k, e := range x {
			if e, ok := fillJSON(e, values); ok {
				x[k] = e
			} else {
				delete(x, k)
			}
		}
	}
	return v, true
}

func encode(v any) []byte {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.Encode(v)
	return bytes.TrimSpace(b.Bytes())
}

const (
	typeJSON = "application/json"
	typeText = "text/plain; charset=utf-8"
)

// render baut die fertige Nachricht eines Webhooks. Angehakte Daten kommen dazu: im Text als Zeilen darunter, im JSON als
// weitere Schlüssel. Stehen sie mit {{details}} schon in der Nachricht, folgen sie nicht noch einmal.
func render(h Webhook, c Config, s Snapshot, ev Event) (body, contentType string, e error) {
	values := map[string]string{}
	extra, details := []field{}, []string{}
	for _, f := range fields(c, s, ev) {
		values[f.Key] = f.text()
		if f.Value != nil && slices.Contains(h.Data, f.Group) {
			extra = append(extra, f)
			details = append(details, strings.TrimSpace(f.Label+": "+f.text()+" "+f.Unit))
		}
	}
	values[detailsKey] = strings.Join(details, "\n")
	placed := slices.ContainsFunc(rePlace.FindAllStringSubmatch(h.Text, -1), func(m []string) bool { return m[1] == detailsKey })

	if isJSON(h.Text) {
		v, e := parseJSON(h.Text)
		if e != nil {
			return "", "", e
		}
		own := map[string]bool{} // eigene Schlüssel haben Vorrang, auch wenn sie leer entfallen
		for k := range v {
			own[k] = true
		}
		fillJSON(v, values)
		for _, f := range extra {
			if !placed && !own[f.Key] {
				v[f.Key] = f.Value
			}
		}
		return string(encode(v)), typeJSON, nil
	}

	text, _ := fill(h.Text, values)
	text = strings.TrimSpace(text)
	if !placed && len(details) > 0 {
		text = strings.TrimSpace(text + "\n" + values[detailsKey])
	}
	if h.Secret == "" {
		return text, typeText, nil
	}
	// Unterschriebener Text steht in einem Umschlag
	return string(encode(struct {
		Version int               `json:"version"`
		ID      string            `json:"id"`
		Type    string            `json:"type"`
		Data    map[string]string `json:"data"`
	}{1, ev.ID, ev.Type, map[string]string{"text": text}})), typeJSON, nil
}
