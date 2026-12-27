package main

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

// Webhooks: Alle 2 s vergleicht watchWebhooks die Messung mit dem, was jeder Webhook schon gemeldet hat, und stellt neue
// Nachrichten in dessen Warteschlange. Gesendet wird je Webhook einzeln, ein toter Empfänger hält die anderen nicht auf.

// Webhook ist ein Empfänger mit eigenen Ereignissen, Daten und eigener Form der Nachricht.
type Webhook struct {
	ID, Name string
	On       bool
	URL      string
	Token    string    `json:",omitempty"`
	Secret   string    `json:",omitempty"` // unterschreibt jede Nachricht, siehe sign
	Events   []string  // aus webhookEvents
	Data     []string  // aus webhookData
	Text     string    // die Nachricht mit Platzhaltern: Text oder ein JSON-Objekt
	Schedule *Schedule `json:",omitempty"`
}

const (
	evAlarm    = "alarm"
	evResolved = "resolved"
	evJob      = "job"
	evUpdate   = "update"
	evStart    = "start"
	evSchedule = "schedule"
	evTest     = "test"
)

var webhookEvents = []string{evAlarm, evResolved, evJob, evUpdate, evStart, evSchedule}

const (
	webhookMax   = 10
	queueMax     = 100
	queueTime    = 24 * time.Hour
	resolveAfter = 2 * time.Minute
	jobWindow    = 48 * time.Hour // ältere beendete Jobs werden nie nachgemeldet
)

// Event ist eine Nachricht, noch ohne die Form des jeweiligen Webhooks.
type Event struct {
	ID                            string // bleibt bei Wiederholungen gleich, daran erkennt der Empfänger Doppelte
	Type, Title, Message, Urgency string
	Alarm, Target                 string
	Time                          time.Time
}

// FinishedJob ist ein erfolgreich beendetes Backup oder eine Prüfung.
type FinishedJob struct {
	ID, Kind, Name string
	Start, End     int64
}

type sentAlarm struct {
	Alarm
	Gone int64 `json:",omitempty"` // seit wann die Ursache weg ist
}

type queued struct {
	ID             int64
	Title          string
	EventID, Event string
	Body, Type     string
	At, Next       int64
	Tries          int
}

// hookState ist der Stand eines Webhooks in webhook.json. Since 0 = beginnt mit der nächsten Messung neu.
type hookState struct {
	Since   int64
	Alarms  []sentAlarm      `json:",omitempty"`
	Jobs    map[string]int64 `json:",omitempty"` // gemeldete Jobs mit Ende
	Update  string           `json:",omitempty"`
	Plan    string           `json:",omitempty"` // Zeitplan, zu dem PlanAt gehört
	PlanAt  int64            `json:",omitempty"` // letzter erledigter Termin
	Queue   []queued         `json:",omitempty"`
	LastOK  int64            `json:",omitempty"`
	LastTry int64            `json:",omitempty"`
	Error   *Msg             `json:",omitempty"`
	Dropped int              `json:",omitempty"`
	started bool
	busy    bool
}

// warningCodes sind Alarme über eine Grenze: Warnung statt Fehler.
var warningCodes = []string{"cpu_temp", "ram_full", "ram_hot", "nic_hot", "root_full", "store_full", "pool_full", "disk_hot"}

func poolOf(a Alarm) string {
	if i := strings.LastIndex(a.Arg, " "); a.Code == "pool_state" && i > 0 {
		return a.Arg[:i]
	}
	return a.Arg
}

type fate int

const (
	solved  fate = iota // Ursache ist nachweislich weg
	unknown             // gerade nicht messbar, abwarten
	dropped             // wird nicht mehr überwacht oder durch einen anderen Alarm ersetzt: still vergessen
)

// alarmFate entscheidet über einen gemeldeten Alarm, der in der Messung fehlt.
func alarmFate(a Alarm, s Snapshot, c Config) fate {
	noted := func(codes ...string) bool {
		return slices.ContainsFunc(s.Notes, func(m Msg) bool { return slices.Contains(codes, m.Code) })
	}
	watched := func(list []string) bool {
		return slices.ContainsFunc(list, func(v string) bool { return filepath.Base(v) == a.Arg })
	}
	if !s.f.SlowDone || covered(a, s) {
		return unknown
	}
	switch a.Code {
	case "cpu_temp":
		if noted("cpu_temp_missing") {
			return unknown
		}
	case "ram_full":
		if s.f.RAMTotal == 0 {
			return unknown
		}
	case "root_full":
		if noted("root_unreadable") {
			return unknown
		}
	case "ram_hot", "nic_hot":
		list := s.f.RAMTemp
		if a.Code == "nic_hot" {
			list = s.f.NICTemp
		}
		if !slices.ContainsFunc(list, func(x Sensor) bool { return x.Name == a.Arg }) {
			return unknown
		}
	case "store_full", "store_missing":
		if noted("stores_unreadable") {
			return unknown
		}
		i := slices.IndexFunc(s.f.Stores, func(x Store) bool { return x.Name == a.Arg })
		if i < 0 || s.f.Stores[i].Offline {
			return dropped
		}
		if s.f.Stores[i].Missing {
			return unknown
		}
	case "pool_state", "pool_full", "pool_error", "pool_missing":
		if noted("zfs_missing") || a.Code == "pool_error" && noted("scan_unreadable") {
			return unknown
		}
		name := poolOf(a)
		if a.Code == "pool_state" && slices.ContainsFunc(s.Alarms, func(x Alarm) bool { return x.Code == a.Code && poolOf(x) == name }) {
			return dropped // anderer Zustand, schon gemeldet
		}
		i := slices.IndexFunc(s.f.Pools, func(x Pool) bool { return x.Name == name })
		if i < 0 {
			return dropped
		}
		if s.f.Pools[i].Health == missing {
			return unknown
		}
	case "disk_missing", "disk_hot", "smart":
		if !watched(c.Disks) {
			return dropped
		}
		i := slices.IndexFunc(s.f.Disks, func(x Disk) bool { return x.ID == a.Arg })
		if i < 0 {
			return unknown
		}
		d := s.f.Disks[i]
		if d.Health == missing || a.Code == "disk_hot" && d.Temp == "--" || a.Code == "smart" && d.Health != "OK" {
			return unknown
		}
	case "nic_link", "nic_missing":
		if !watched(c.NICs) {
			return dropped
		}
		if a.Code == "nic_link" && slices.Contains(s.Alarms, Alarm{"nic_missing", a.Arg}) {
			return unknown
		}
	}
	return solved
}

func alarmEvent(a Alarm, lang string, now time.Time) Event {
	ev := Event{Type: evAlarm, Title: a.title(lang), Message: a.sentence(lang), Urgency: "error", Alarm: a.Code, Target: a.Arg, Time: now}
	if slices.Contains(warningCodes, a.Code) {
		ev.Urgency = "warning"
	}
	return ev
}

func resolvedEvent(a Alarm, lang string, now time.Time) Event {
	ev := alarmEvent(a, lang, now)
	ev.Type, ev.Urgency = evResolved, "info"
	ev.Title = say(lang, "hook.resolved", "text", ev.Title)
	ev.Message = say(lang, "hook.resolved", "text", ev.Message)
	return ev
}

func jobEvent(j FinishedJob, lang string) Event {
	key := "hook.job." + j.Kind
	took := Activity{Start: j.Start}.runtime(time.Unix(j.End, 0))
	return Event{Type: evJob, Title: say(lang, key), Message: say(lang, key+".text", "name", j.Name, "time", took), Urgency: "info", Target: j.Name, Time: time.Unix(j.End, 0)}
}

func startEvent(lang string, now time.Time) Event {
	return Event{Type: evStart, Title: say(lang, "hook.start"), Message: say(lang, "hook.start.text", "version", version), Urgency: "info", Target: version, Time: now}
}

func updateEvent(v, lang string, now time.Time) Event {
	return Event{Type: evUpdate, Title: say(lang, "hook.update"), Message: say(lang, "hook.update.text", "version", v), Urgency: "notice", Target: v, Time: now}
}

func testEvent(lang string, now time.Time) Event {
	return Event{Type: evTest, Title: say(lang, "hook.test"), Message: say(lang, "hook.test.text"), Urgency: "info", Time: now}
}

// observe vergleicht eine Messung mit dem schon Gemeldeten und liefert die neuen Ereignisse. Der Stand wird auch für
// nicht gewählte Ereignisse geführt, damit ein späteres Anhaken nichts Altes nachliefert.
// changed: Der Stand muss gespeichert werden.
func (st *hookState) observe(s Snapshot, c Config, latest string, now time.Time) (events []Event, changed bool) {
	lang := c.lang()
	if st.Since == 0 {
		st.Since, changed = now.Unix(), true
	}
	if !st.started {
		st.started = true
		events = append(events, startEvent(lang, now))
	}
	for _, a := range s.Alarms {
		i := slices.IndexFunc(st.Alarms, func(x sentAlarm) bool { return x.Alarm == a })
		if i >= 0 {
			st.Alarms[i].Gone = 0
			continue
		}
		st.Alarms, changed = append(st.Alarms, sentAlarm{Alarm: a}), true
		events = append(events, alarmEvent(a, lang, now))
	}
	keep := st.Alarms[:0:0]
	for _, x := range st.Alarms {
		if slices.Contains(s.Alarms, x.Alarm) {
			keep = append(keep, x)
			continue
		}
		wait := resolveAfter
		if x.task() {
			// Quittierte Fehler kommen nach einem Neustart des Dienstes wieder: so lange merken, wie sie auftauchen können.
			wait = time.Duration(c.TaskHours+1) * time.Hour
		} else if f := alarmFate(x.Alarm, s, c); f == unknown {
			x.Gone = 0
			keep = append(keep, x)
			continue
		} else if f == dropped {
			changed = true
			continue
		}
		if x.Gone == 0 {
			x.Gone = now.Unix()
		}
		if now.Sub(time.Unix(x.Gone, 0)) < wait {
			keep = append(keep, x)
			continue
		}
		changed = true
		if !x.task() {
			events = append(events, resolvedEvent(x.Alarm, lang, now))
		}
	}
	st.Alarms = keep

	oldest := max(st.Since, now.Add(-jobWindow).Unix())
	for _, j := range s.f.Jobs {
		if _, seen := st.Jobs[j.ID]; seen || j.End < oldest {
			continue
		}
		if st.Jobs == nil {
			st.Jobs = map[string]int64{}
		}
		st.Jobs[j.ID], changed = j.End, true
		events = append(events, jobEvent(j, lang))
	}
	for id, end := range st.Jobs {
		if end < now.Add(-jobWindow).Unix() {
			delete(st.Jobs, id)
			changed = true
		}
	}
	if latest != "" && latest != st.Update {
		st.Update, changed = latest, true
		events = append(events, updateEvent(latest, lang, now))
	}
	return events, changed
}

func (st *hookState) push(ev Event, body, contentType string, now time.Time) {
	id := now.UnixNano()
	if n := len(st.Queue); n > 0 {
		id = max(id, st.Queue[n-1].ID+1)
	}
	st.Queue = append(st.Queue, queued{ID: id, Title: ev.Title, EventID: ev.ID, Event: ev.Type, Body: body, Type: contentType, At: now.Unix()})
	if n := len(st.Queue) - queueMax; n > 0 {
		st.Queue = st.Queue[n:]
		st.Dropped += n
	}
}

// result verbucht einen Sendeversuch; gone: Die Nachricht wird verworfen.
func (st *hookState) result(q queued, e error, now time.Time) (gone bool) {
	st.LastTry = now.Unix()
	i := slices.IndexFunc(st.Queue, func(x queued) bool { return x.ID == q.ID })
	if e == nil {
		st.LastOK, st.Error = now.Unix(), nil
	} else {
		m := asMsg(e)
		st.Error = &m
	}
	if i < 0 {
		return false
	}
	if e != nil && !refused(e) && now.Sub(time.Unix(q.At, 0)) < queueTime {
		waits := []time.Duration{10 * time.Second, time.Minute, 5 * time.Minute, 15 * time.Minute}
		x := &st.Queue[i]
		x.Next = now.Add(waits[min(x.Tries, len(waits)-1)]).Unix()
		x.Tries++
		return false
	}
	st.Queue = slices.Delete(st.Queue, i, i+1)
	if e != nil {
		st.Dropped++
	}
	return e != nil
}

// refused: Der Empfänger lehnt genau diesen Inhalt ab. Erneut senden hilft nicht und hielte die übrigen auf.
func refused(e error) bool {
	m := asMsg(e)
	return m.Code == "webhook_status" && slices.Contains([]string{"400", "413", "415", "422"}, m.Arg)
}

// hooks: Stand aller Webhooks nach ID. Reihenfolge der Sperren: hooks vor mu.
var hooks = struct {
	sync.Mutex
	state map[string]*hookState
}{state: map[string]*hookState{}}

func hooksPath() string { return filepath.Join(filepath.Dir(configPath), "webhook.json") }

func loadHooks() {
	b, e := os.ReadFile(hooksPath())
	if errors.Is(e, os.ErrNotExist) {
		return
	}
	m := map[string]*hookState{}
	if e == nil {
		e = json.Unmarshal(b, &m)
	}
	if e != nil {
		log.Println("Webhook-Stand nicht lesbar, beginnt neu:", e)
		return
	}
	hooks.Lock()
	defer hooks.Unlock()
	for id, st := range m {
		if st == nil {
			continue
		}
		for i := range st.Alarms {
			if !st.Alarms[i].task() {
				st.Alarms[i].Gone = 0 // die 2 Minuten zählen erst ab der ersten neuen Messung
			}
		}
		st.started = st.Since == 0 // war ausgeschaltet
		hooks.state[id] = st
	}
}

// saveHooks: Aufruf nur mit hooks-Sperre.
func saveHooks() {
	if demoMode {
		return
	}
	b, e := json.Marshal(hooks.state)
	if e == nil {
		e = writeFile(hooksPath(), b, 0600)
	}
	if e != nil {
		log.Println("Webhook-Stand nicht gespeichert:", e)
	}
}

// watchWebhooks läuft immer; ohne eingeschaltete Webhooks tut es nichts.
func watchWebhooks() {
	loadHooks()
	for ; ; time.Sleep(activeEvery) {
		mu.Lock()
		s, c := state.Snapshot, state.Config
		mu.Unlock()
		if ready(s) {
			stepWebhooks(s, c, updateBadge(), time.Now())
		}
	}
}

// stepWebhooks ist ein Durchlauf: Ereignisse suchen, Stand speichern, dann senden.
func stepWebhooks(s Snapshot, c Config, latest string, now time.Time) {
	hooks.Lock()
	defer hooks.Unlock()
	changed := false
	for id := range hooks.state {
		if !slices.ContainsFunc(c.Webhooks, func(h Webhook) bool { return h.ID == id }) {
			delete(hooks.state, id)
			changed = true
		}
	}
	for _, h := range c.Webhooks {
		st := hooks.state[h.ID]
		if !h.On {
			if st != nil && st.Since != 0 { // ausgeschaltet: nur das letzte Ergebnis bleibt
				hooks.state[h.ID] = &hookState{LastOK: st.LastOK, LastTry: st.LastTry, Error: st.Error, started: true}
				changed = true
			}
			continue
		}
		if st == nil {
			st = &hookState{started: true} // eben erst angelegt: kein „Dienst gestartet“
			hooks.state[h.ID] = st
		}
		events, dirty := st.observe(s, c, latest, now)
		changed = changed || dirty
		if s.f.SlowDone { // vorher fehlen Werte im Bericht
			due, dirty := st.due(h, now)
			changed = changed || dirty
			if due {
				events = append(events, scheduleEvent(s, c.lang(), now))
			}
		}
		for _, ev := range events {
			if !slices.Contains(h.Events, ev.Type) {
				continue
			}
			ev.ID = randomID()
			body, contentType, e := render(h, c, s, ev)
			if e != nil {
				log.Printf("Webhook %s: %v", h.Name, e)
				m := asMsg(e)
				st.Error = &m
				st.Dropped++
				continue
			}
			st.push(ev, body, contentType, now)
			changed = true
		}
	}
	if changed {
		saveHooks()
	}
	for _, h := range c.Webhooks {
		if st := hooks.state[h.ID]; h.On && st != nil && !st.busy && len(st.Queue) > 0 && st.Queue[0].Next <= now.Unix() {
			st.busy = true
			go deliver(h, st, st.Queue[0])
		}
	}
}

// deliver sendet die älteste Nachricht und bei Erfolg gleich die folgenden. Die Reihenfolge bleibt erhalten.
func deliver(h Webhook, st *hookState, q queued) {
	for {
		e := postHook(h, Event{ID: q.EventID, Type: q.Event}, q.Body, q.Type)
		hooks.Lock()
		if st.result(q, e, time.Now()) {
			log.Printf("Webhook %s: „%s“ verworfen: %v", h.Name, q.Title, e)
		}
		if hooks.state[h.ID] == st {
			saveHooks()
		}
		if e != nil && !refused(e) || len(st.Queue) == 0 || hooks.state[h.ID] != st {
			st.busy = false
			hooks.Unlock()
			return
		}
		q = st.Queue[0]
		hooks.Unlock()
	}
}

// 8 s: Die Testnachricht muss vor dem WriteTimeout der eigenen Webseite (10 s) fertig sein.
var webhookClient = http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}}

func randomID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// sign schickt Kennung, Ereignis und Zeit als Kopfdaten mit und unterschreibt sie samt Körper (HMAC-SHA256).
// Jeder Versuch bekommt eine frische Zeit.
func sign(r *http.Request, secret string, ev Event, body string, now time.Time) {
	test := "0"
	if ev.Type == evTest {
		test = "1"
	}
	ts := fmt.Sprint(now.Unix())
	m := hmac.New(sha256.New, []byte(secret))
	io.WriteString(m, "v1\n"+ts+"\n"+ev.ID+"\n"+ev.Type+"\n"+test+"\n"+body)
	for k, v := range map[string]string{"Version": "1", "Event-Id": ev.ID, "Event": ev.Type, "Timestamp": ts, "Test": test, "Signature": hex.EncodeToString(m.Sum(nil))} {
		r.Header.Set("X-Webhook-"+k, v)
	}
}

func postHook(h Webhook, ev Event, body, contentType string) error {
	r, e := http.NewRequestWithContext(context.Background(), "POST", h.URL, strings.NewReader(body))
	if e != nil {
		return fail("webhook_url")
	}
	r.Header.Set("Content-Type", contentType)
	r.Header.Set("User-Agent", "pbs-status-display")
	if h.Token != "" {
		r.Header.Set("X-Webhook-Token", h.Token)
		r.Header.Set("Authorization", "Bearer "+h.Token)
	}
	if h.Secret != "" {
		sign(r, h.Secret, ev, body, time.Now())
	}
	a, e := webhookClient.Do(r)
	if e != nil {
		var u *url.Error
		if errors.As(e, &u) {
			e = u.Err // ohne die Adresse, sie kann ein Geheimnis enthalten
			if u.Timeout() {
				return fail("webhook_timeout")
			}
		}
		return fail("webhook_offline", e.Error())
	}
	defer a.Body.Close()
	io.Copy(io.Discard, io.LimitReader(a.Body, 1<<16))
	if a.StatusCode < 200 || a.StatusCode > 299 {
		return fail("webhook_status", fmt.Sprint(a.StatusCode))
	}
	return nil
}

// --- Prüfen und Speichern

func plain(s string, limit int) bool {
	return utf8.ValidString(s) && utf8.RuneCountInString(s) <= limit && !strings.ContainsFunc(s, unicode.IsControl)
}

func webURL(s string) bool {
	u, e := url.Parse(s)
	return e == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" && u.User == nil && u.Fragment == "" &&
		plain(s, 1000) && !strings.ContainsFunc(s, unicode.IsSpace)
}

var reAddress = regexp.MustCompile(`^[\p{L}\p{N}.:\[\]_-]{1,253}$`)

// checkServer prüft die Serverangaben; leer ist immer erlaubt.
func checkServer(c Config) error {
	if !plain(c.ServerName, 100) {
		return fail("bad_input")
	}
	if c.ServerAddress != "" && !reAddress.MatchString(c.ServerAddress) {
		return fail("bad_address")
	}
	if c.DisplayURL != "" && !webURL(c.DisplayURL) {
		return fail("bad_display_url")
	}
	return nil
}

func subset(list, of []string) bool {
	return !slices.ContainsFunc(list, func(v string) bool { return !slices.Contains(of, v) })
}

func checkWebhook(h Webhook) error {
	if h.Name == "" || !plain(h.Name, 60) {
		return fail("webhook_name")
	}
	if !webURL(h.URL) {
		return fail("webhook_url")
	}
	for _, v := range []string{h.Token, h.Secret} {
		if len(v) > 500 || strings.ContainsFunc(v, func(r rune) bool { return r <= 32 || r > 126 }) {
			return fail("webhook_token")
		}
	}
	if !subset(h.Events, webhookEvents) || !subset(h.Data, webhookData) || utf8.RuneCountInString(h.Text) > 10000 {
		return fail("bad_input")
	}
	if (h.Schedule != nil || slices.Contains(h.Events, evSchedule)) && !h.Schedule.valid() {
		return fail("webhook_schedule")
	}
	if strings.TrimSpace(h.Text) == "" {
		return fail("webhook_empty")
	}
	if e := checkPlaces(h.Text); e != nil {
		return e
	}
	if isJSON(h.Text) {
		_, e := parseJSON(h.Text)
		return e
	}
	return nil
}

// hookInput ist ein Webhook aus dem Formular. Token oder Secret leer = das gespeicherte bleibt, Drop… entfernt es.
type hookInput struct {
	Webhook
	DropToken, DropSecret bool
}

func origin(s string) string {
	u, e := url.Parse(s)
	if e != nil {
		return ""
	}
	return strings.ToLower(u.Scheme + "://" + u.Host)
}

// merge ergänzt Token und Secret aus dem gespeicherten Webhook, aber nur für denselben Server.
func (in hookInput) merge(old *Webhook) (Webhook, error) {
	h := in.Webhook
	h.Name, h.URL = strings.TrimSpace(h.Name), strings.TrimSpace(h.URL)
	if old == nil {
		old = &Webhook{}
	}
	for _, x := range []struct {
		v    *string
		old  string
		drop bool
	}{{&h.Token, old.Token, in.DropToken}, {&h.Secret, old.Secret, in.DropSecret}} {
		if x.drop {
			*x.v = ""
		} else if *x.v == "" && x.old != "" {
			if origin(h.URL) != origin(old.URL) {
				return h, fail("webhook_token_again")
			}
			*x.v = x.old
		}
	}
	return h, checkWebhook(h)
}

func findHook(c Config, id string) *Webhook {
	if i := slices.IndexFunc(c.Webhooks, func(h Webhook) bool { return h.ID == id }); i >= 0 {
		return &c.Webhooks[i]
	}
	return nil
}

// --- Schnittstelle für die Webseite

type hookView struct {
	Webhook
	HasToken, HasSecret     bool
	Next                    int64 // nächster Termin des Zeitplans, 0 = keiner
	LastOK, LastTry         int64
	Error                   *Msg
	Waiting, Dropped, Tries int
}

func getWebhooks(w http.ResponseWriter, r *http.Request) {
	c := cfg()
	hooks.Lock()
	list := []hookView{}
	for _, h := range c.Webhooks {
		v := hookView{Webhook: h, HasToken: h.Token != "", HasSecret: h.Secret != ""}
		v.Token, v.Secret = "", ""
		if h.On && slices.Contains(h.Events, evSchedule) && h.Schedule.valid() {
			v.Next = h.Schedule.near(time.Now(), 1).Unix()
		}
		if st := hooks.state[h.ID]; st != nil {
			v.LastOK, v.LastTry, v.Error, v.Waiting, v.Dropped = st.LastOK, st.LastTry, st.Error, len(st.Queue), st.Dropped
		}
		list = append(list, v)
	}
	hooks.Unlock()
	send(w, map[string]any{"Webhooks": list, "Max": webhookMax, "Events": webhookEvents, "Data": webhookData})
}

func postWebhook(w http.ResponseWriter, r *http.Request) {
	var in hookInput
	if !receive(w, r, &in) {
		return
	}
	id := in.ID
	e := updateConfig(func(c *Config) error {
		old := findHook(*c, in.ID)
		if in.ID != "" && old == nil {
			return fail("webhook_gone")
		}
		h, e := in.merge(old)
		if e != nil {
			return e
		}
		if old != nil {
			*old = h
			return nil
		}
		if len(c.Webhooks) >= webhookMax {
			return fail("webhook_max")
		}
		id = randomID()
		h.ID = id
		c.Webhooks = append(c.Webhooks, h)
		return nil
	})
	if e != nil {
		saved(w, e)
		return
	}
	send(w, map[string]string{"ID": id})
}

// postWebhookCopy legt eine ausgeschaltete Kopie an, samt Token und Secret: Der Browser kennt beide nicht.
func postWebhookCopy(w http.ResponseWriter, r *http.Request) {
	var q struct{ ID string }
	if !receive(w, r, &q) {
		return
	}
	id := randomID()
	e := updateConfig(func(c *Config) error {
		old := findHook(*c, q.ID)
		if old == nil {
			return fail("webhook_gone")
		}
		if len(c.Webhooks) >= webhookMax {
			return fail("webhook_max")
		}
		h := *old
		h.ID, h.On = id, false
		h.Events, h.Data, h.Schedule = slices.Clone(h.Events), slices.Clone(h.Data), h.Schedule.clone()
		suffix, name := " ("+say(c.lang(), "hook.copy.name")+")", []rune(h.Name)
		h.Name = strings.TrimSpace(string(name[:min(len(name), 60-utf8.RuneCountInString(suffix))])) + suffix
		c.Webhooks = append(c.Webhooks, h)
		return nil
	})
	if e != nil {
		saved(w, e)
		return
	}
	send(w, map[string]string{"ID": id})
}

func postWebhookDelete(w http.ResponseWriter, r *http.Request) {
	var q struct{ ID string }
	if !receive(w, r, &q) {
		return
	}
	saved(w, updateConfig(func(c *Config) error {
		if findHook(*c, q.ID) == nil {
			return fail("webhook_gone")
		}
		c.Webhooks = slices.DeleteFunc(c.Webhooks, func(h Webhook) bool { return h.ID == q.ID })
		return nil
	}))
}

func current() (Snapshot, Config) {
	mu.Lock()
	defer mu.Unlock()
	return state.Snapshot, state.Config
}

// postWebhookTest sendet sofort, auch wenn der Webhook aus ist, und an der Warteschlange vorbei.
func postWebhookTest(w http.ResponseWriter, r *http.Request) {
	var q struct{ ID string }
	if !receive(w, r, &q) {
		return
	}
	s, c := current()
	h := findHook(c, q.ID)
	if h == nil {
		sendError(w, 400, msg("webhook_gone"))
		return
	}
	ev := testEvent(c.lang(), time.Now())
	ev.ID = randomID()
	body, contentType, e := render(*h, c, s, ev)
	if e == nil {
		e = postHook(*h, ev, body, contentType)
	}
	hooks.Lock()
	if findHook(cfg(), h.ID) != nil { // inzwischen gelöscht: kein Stand mehr
		st := hooks.state[h.ID]
		if st == nil {
			st = &hookState{started: true}
			hooks.state[h.ID] = st
		}
		st.result(queued{ID: -1}, e, time.Now()) // steht in keiner Warteschlange
		saveHooks()
	}
	hooks.Unlock()
	if e != nil {
		sendError(w, 502, e)
		return
	}
	w.WriteHeader(204)
}

// sampleEvent ist ein Beispiel je Ereignisart, mit echten Namen dieses Servers, soweit vorhanden.
func sampleEvent(kind string, c Config, s Snapshot) Event {
	lang, now, store := c.lang(), time.Now(), "backup"
	if len(s.f.Stores) > 0 {
		store = s.f.Stores[0].Name
	}
	ev := Event{}
	switch a := (Alarm{"store_full", store}); kind {
	case evResolved:
		ev = resolvedEvent(a, lang, now)
	case evJob:
		j := FinishedJob{Kind: "backup", Name: "vm/101", Start: now.Unix() - 754, End: now.Unix()}
		if len(s.f.Jobs) > 0 {
			j = s.f.Jobs[0]
		}
		ev = jobEvent(j, lang)
	case evUpdate:
		ev = updateEvent(version, lang, now)
	case evStart:
		ev = startEvent(lang, now)
	case evSchedule:
		ev = scheduleEvent(s, lang, now)
	default:
		ev = alarmEvent(a, lang, now)
	}
	ev.ID = randomID()
	return ev
}

// postWebhookPreview zeigt je gewähltem Ereignis die fertige Nachricht zum Stand des Formulars, ohne zu senden.
// Von unterschriebenem Text zeigt es nur den Inhalt ohne den technischen Umschlag.
func postWebhookPreview(w http.ResponseWriter, r *http.Request) {
	var in hookInput
	if !receive(w, r, &in) {
		return
	}
	s, c := current()
	h := in.Webhook
	h.Name, h.URL, h.Token, h.Secret = "x", "http://x", "", "" // geprüft wird nur der Inhalt
	if e := checkWebhook(h); e != nil {
		sendError(w, 400, e)
		return
	}
	list := []map[string]string{}
	for _, kind := range webhookEvents {
		if !slices.Contains(h.Events, kind) {
			continue
		}
		body, _, e := render(h, c, s, sampleEvent(kind, c, s))
		if e != nil {
			sendError(w, 400, e)
			return
		}
		list = append(list, map[string]string{"Event": kind, "Body": body})
	}
	send(w, list)
}

func getWebhookFields(w http.ResponseWriter, r *http.Request) {
	s, c := current()
	send(w, fields(c, s, sampleEvent(evAlarm, c, s)))
}
