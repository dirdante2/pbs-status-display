package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func hookSnap(alarms ...Alarm) Snapshot {
	s := demoSnapshot(0)
	s.Alarms, s.Notes = alarms, nil
	return s
}

func kinds(evs []Event) string {
	r := []string{}
	for _, e := range evs {
		r = append(r, e.Type)
	}
	return strings.Join(r, ",")
}

func TestObserve(t *testing.T) {
	c := Config{TaskHours: 24, Disks: []string{"/dev/disk/by-id/ata-X"}}
	st := &hookState{started: true}
	now := time.Now()
	full := Alarm{"store_full", "backup"}
	step := func(after time.Duration, s Snapshot, want string) {
		t.Helper()
		now = now.Add(after)
		evs, _ := st.observe(s, c, "", now)
		if kinds(evs) != want {
			t.Fatalf("%q statt %q", kinds(evs), want)
		}
	}
	step(0, hookSnap(full), "alarm")
	step(time.Second, hookSnap(full), "")
	step(time.Second, hookSnap(), "")
	step(time.Minute, hookSnap(full), "") // Flattern
	step(time.Second, hookSnap(), "")
	step(119*time.Second, hookSnap(), "")
	bad := hookSnap()
	bad.Notes = []Msg{msg("stores_unreadable")}
	step(time.Hour, bad, "") // nicht lesbar ist nicht behoben
	step(time.Second, hookSnap(), "")
	step(3*time.Minute, hookSnap(), "resolved")
	step(time.Second, hookSnap(), "")
	// anderer Pool-Zustand ersetzt den alten ohne „behoben“
	step(0, hookSnap(Alarm{"pool_state", "tank DEGRADED"}), "alarm")
	step(time.Second, hookSnap(Alarm{"pool_state", "tank FAULTED"}), "alarm")
	step(time.Hour, hookSnap(Alarm{"pool_state", "tank FAULTED"}), "")
	step(time.Second, hookSnap(), "")
	step(3*time.Minute, hookSnap(), "resolved")
	// Backup-Fehler: nie „behoben“, auch nicht erneut nach Quittieren und Neustart
	task := Alarm{"backup", "vm/1 01.02 03:04:05"}
	step(0, hookSnap(task), "alarm")
	step(time.Hour, hookSnap(), "")
	step(time.Hour, hookSnap(task), "")
	step(30*time.Hour, hookSnap(), "")
	step(30*time.Hour, hookSnap(), "")
	if len(st.Alarms) != 0 {
		t.Fatal(st.Alarms)
	}
	// abgewähltes Laufwerk verschwindet still
	step(0, hookSnap(Alarm{"disk_hot", "ata-X"}), "alarm")
	c.Disks = nil
	step(time.Hour, hookSnap(), "")
	step(time.Hour, hookSnap(), "")
	// Jobs: alte nicht, neue einmal
	s := hookSnap()
	s.f.Jobs = []FinishedJob{{"old", "backup", "vm/1", 1, st.Since - 5}, {"new", "verify", "s", now.Unix() - 60, now.Unix()}}
	step(time.Second, s, "job")
	step(time.Second, s, "")
	if evs, _ := st.observe(s, c, "9.9.9", now); kinds(evs) != "update" {
		t.Fatal(evs)
	}
	if evs, _ := st.observe(s, c, "9.9.9", now); len(evs) != 0 {
		t.Fatal(evs)
	}
}

func TestFinishedJobs(t *testing.T) {
	var s Snapshot
	tasks(&s, []byte(`[{"upid":"a","worker-type":"backup","worker-id":"store:vm/101","starttime":10,"endtime":90,"status":"OK"},{"upid":"b","worker-type":"backup","endtime":20,"status":"ERR"},{"upid":"c","worker-type":"backup","starttime":5}]`), 50)
	if len(s.f.Jobs) != 1 || s.f.Jobs[0] != (FinishedJob{"a", "backup", "vm/101", 10, 90}) {
		t.Fatal(s.f.Jobs)
	}
	if s = combine(Snapshot{}, s); len(s.f.Jobs) != 1 {
		t.Fatal("combine")
	}
	if b, _ := json.Marshal(s.f); strings.Contains(string(b), "Jobs") {
		t.Fatal("Jobs in der Statusantwort")
	}
}

func TestRender(t *testing.T) {
	s := hookSnap()
	c := Config{ServerName: `Büro "1" \ <x>`}
	ev := alarmEvent(Alarm{"store_full", "backup"}, german, time.Now())
	get := func(h Webhook) string {
		t.Helper()
		b, _, e := render(h, c, s, ev)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	h := Webhook{Text: `{"content":"{{message}}\n{{server_address}}","ip":"{{server_address}}","n":1.50,"server_name":"eigen","l":["{{display_url}}","{{system_cpu}}"]}`, Data: []string{"server_name", "server_address", "storage"}}
	var m map[string]any
	if e := json.Unmarshal([]byte(get(h)), &m); e != nil {
		t.Fatal(e, get(h))
	}
	if m["content"] != "Der Backup-Speicher backup ist fast voll" || m["server_name"] != "eigen" || m["store_backup_pct"] != 61.3 || !strings.Contains(get(h), `"n":1.50`) || len(m["l"].([]any)) != 1 {
		t.Fatal(m)
	}
	for _, k := range []string{"ip", "server_address", "system_cpu", "display_url"} {
		if _, ok := m[k]; ok {
			t.Fatal(k)
		}
	}
	h.Text = `{"a":"{{server_name}}: {{details}}"}`
	m = nil
	if e := json.Unmarshal([]byte(get(h)), &m); e != nil || len(m) != 1 || !strings.HasPrefix(m["a"].(string), c.ServerName+": Servername: ") {
		t.Fatal(get(h))
	}
	h.Text = "Hallo {{server_name}}\nIP {{server_address}}\nGrund: {{message}}"
	if b := get(h); !strings.HasPrefix(b, "Hallo "+c.ServerName+"\nGrund: Der Backup-Speicher backup ist fast voll\nServername: ") || !strings.Contains(b, "Store backup belegt: 61.3 %") {
		t.Fatal(b)
	}
	h.Text = "{{details}}\nEnde"
	if b := get(h); !strings.HasSuffix(b, "\nEnde") || strings.Count(b, "Servername") != 1 {
		t.Fatal(b)
	}
	h.Data, h.Text = nil, "{{title}} auf {{server_name}}\nWeb: {{display_url}}\nEnde"
	if b := get(h); b != "Backup-Speicher voll auf "+c.ServerName+"\nEnde" {
		t.Fatal(b)
	}
	for text, ok := range map[string]bool{`{"a":"{{title}}"}`: true, `{"a":`: false, `{"a":1} x`: false, `{"a":{{title}}}`: false, "[PBS] {{title}}": true, "{{gibtsnicht}}": false, "{{text}}": false, "{{store_weg_pct}}": true, "{{ title }}": true, "{{a b}}": false, " ": false} {
		if e := checkWebhook(Webhook{Name: "x", URL: "http://x/y", Text: text}); (e == nil) != ok {
			t.Errorf("%q: %v", text, e)
		}
	}
	for text, line := range map[string]string{"{\n\"a\": 1,\n}": "3", "{\n\"a\": {{title}}\n}": "2", "{\"a\":1}\n\nx": "3", "{\n\"a\":": "2"} {
		if _, e := parseJSON(text); e == nil || !strings.HasSuffix(e.Error(), line) {
			t.Errorf("%q: %v", text, e)
		}
	}
	for _, u := range []string{"", "ftp://x", "http://", "http://a:b@x", "http://x/a b", "x"} {
		if checkWebhook(Webhook{Name: "x", URL: u, Text: "x"}) == nil {
			t.Error(u)
		}
	}
	// jeder Alarm hat Satz und Überschrift
	for code := range alarmText {
		if a := (Alarm{code, "x"}); code != moreCode && (strings.Contains(a.sentence(german), "alarm.") || strings.Contains(a.sentence(english), "{") || a.title(german) == code) {
			t.Error(code, a.sentence(german))
		}
	}
	// jeder Schlüssel mit Gerätenamen geht durch die Prüfung
	for _, f := range fields(c, s, ev) {
		if e := checkPlaces("{{" + f.Key + "}}"); e != nil {
			t.Error(f.Key)
		}
	}
}

type sink struct {
	sync.Mutex
	*httptest.Server
	code   int
	bodies []string
	token  string
}

func newSink(t *testing.T, code int) *sink {
	k := &sink{code: code}
	k.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		k.Lock()
		defer k.Unlock()
		k.token = r.Header.Get("X-Webhook-Token")
		k.bodies = append(k.bodies, string(b))
		w.WriteHeader(k.code)
	}))
	t.Cleanup(k.Close)
	return k
}

func (k *sink) got() []string { k.Lock(); defer k.Unlock(); return slices.Clone(k.bodies) }

func idleHooks(t *testing.T) {
	t.Helper()
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		hooks.Lock()
		busy := false
		for _, st := range hooks.state {
			busy = busy || st.busy
		}
		hooks.Unlock()
		if !busy {
			return
		}
	}
	t.Fatal("Versand hängt")
}

func resetHooks() { hooks.Lock(); hooks.state = map[string]*hookState{}; hooks.Unlock() }

func TestDelivery(t *testing.T) {
	tempConfig(t)
	resetHooks()
	good, dead, picky := newSink(t, 204), newSink(t, 503), newSink(t, 422)
	c := cfg()
	c.ServerName, c.TaskHours = "Alpha", 24
	c.Webhooks = []Webhook{
		{ID: "g", Name: "g", On: true, URL: good.URL, Token: "geheim", Events: []string{evAlarm, evResolved, evStart}, Data: []string{"server_name"}, Text: `{"type":"{{type}}"}`},
		{ID: "d", Name: "d", On: true, URL: dead.URL, Events: []string{evAlarm}, Text: "{{message}}"},
		{ID: "p", Name: "p", On: true, URL: picky.URL, Events: []string{evAlarm}, Text: "{{message}}"},
		{ID: "o", Name: "o", URL: good.URL, Events: webhookEvents, Text: "{{message}}"},
	}
	now := time.Now()
	a, b := Alarm{"store_full", "backup"}, Alarm{Code: "ram_full"}
	stepWebhooks(hookSnap(a, b), c, "", now)
	idleHooks(t)
	if g := good.got(); len(g) != 2 || !strings.Contains(g[0], `"server_name":"Alpha"`) || good.token != "geheim" {
		t.Fatal(g)
	}
	if d := dead.got(); len(d) != 1 || strings.Contains(d[0], "Alpha") || len(hooks.state["d"].Queue) != 2 || hooks.state["d"].Error.Arg != "503" {
		t.Fatal(d)
	}
	if len(picky.got()) != 2 || hooks.state["p"].Dropped != 2 || len(hooks.state["p"].Queue) != 0 {
		t.Fatal(picky.got())
	}
	if i, e := os.Stat(hooksPath()); e != nil || i.Mode().Perm() != 0600 {
		t.Fatal(i, e)
	}
	// Neustart: nur „Dienst gestartet“, keine alten Alarme; Wartendes geht danach raus
	resetHooks()
	loadHooks()
	dead.Lock()
	dead.code = 200
	dead.Unlock()
	stepWebhooks(hookSnap(a, b), c, "", now.Add(time.Minute))
	idleHooks(t)
	if g := good.got(); len(g) != 3 || !strings.Contains(g[2], `"type":"start"`) {
		t.Fatal(g)
	}
	if len(dead.got()) != 3 || len(hooks.state["d"].Queue) != 0 {
		t.Fatal(dead.got())
	}
	// aus und wieder an: bestehende Alarme einmal neu
	c.Webhooks[0].On = false
	stepWebhooks(hookSnap(a, b), c, "", now)
	c.Webhooks[0].On = true
	stepWebhooks(hookSnap(a, b), c, "", now)
	idleHooks(t)
	if len(good.got()) != 5 {
		t.Fatal(good.got())
	}
	c.Webhooks = c.Webhooks[:1]
	stepWebhooks(hookSnap(a, b), c, "", now)
	if len(hooks.state) != 1 {
		t.Fatal("gelöschter Webhook hat noch Stand")
	}
	st := &hookState{}
	for i := 0; i < 130; i++ {
		st.push(Event{}, "x", "x", now)
	}
	if len(st.Queue) != queueMax || st.Dropped != 30 {
		t.Fatal(len(st.Queue), st.Dropped)
	}
	if q := st.Queue[0]; !st.result(q, fail("webhook_timeout"), now.Add(25*time.Hour)) || len(st.Queue) != queueMax-1 {
		t.Fatal("nach 24 h nicht verworfen")
	}
}

func TestWebhookAPI(t *testing.T) {
	tempConfig(t)
	resetHooks()
	demoMode = true
	defer func() { demoMode = false }()
	s := demoSnapshot(0)
	mu.Lock()
	state.Snapshot = s
	mu.Unlock()
	k := newSink(t, 200)
	c := &client{t: t, h: handler(), ip: "192.0.2.12"}
	hook := func(id, url, more string) string {
		return `{"ID":"` + id + `","Name":"A","On":true,"URL":"` + url + `","Events":["alarm"],"Data":["system"],"Text":"{\"type\":\"{{type}}\",\"alarm\":\"{{alarm}}\"}"` + more + `}`
	}
	var r struct{ ID string }
	json.Unmarshal([]byte(c.want(200, "POST", "/api/webhooks", hook("", k.URL+"/a", `,"Token":"streng-geheim","Secret":"streng-geheim"`))), &r)
	if r.ID == "" {
		t.Fatal("ID")
	}
	c.want(200, "POST", "/api/webhooks", hook(r.ID, k.URL+"/b", "")) // Token bleibt
	if h := findHook(cfg(), r.ID); h.Token != "streng-geheim" || !strings.HasSuffix(h.URL, "/b") {
		t.Fatal(h)
	}
	c.want(400, "POST", "/api/webhooks", hook(r.ID, "http://192.0.2.99/b", ""))
	c.want(400, "POST", "/api/webhooks", hook("fremd", k.URL, ""))
	for _, p := range []string{"/api/webhooks", "/api/config", "/api/status", "/api/webhooks/fields"} {
		if b := c.want(200, "GET", p, ""); strings.Contains(b, "streng-geheim") {
			t.Fatal("Token in", p)
		}
	}
	c.want(204, "POST", "/api/webhooks/test", `{"ID":"`+r.ID+`"}`)
	if b := c.want(200, "GET", "/api/webhooks", ""); strings.Contains(b, `"LastOK":0`) {
		t.Fatal("Test zählt nicht als angekommen", b)
	}
	k.Lock()
	k.code = 500
	k.Unlock()
	c.want(502, "POST", "/api/webhooks/test", `{"ID":"`+r.ID+`"}`)
	if st := hooks.state[r.ID]; st.Error == nil || st.LastOK == 0 || len(st.Queue) != 0 {
		t.Fatal("fehlgeschlagener Test", st)
	}
	k.Lock()
	k.code, k.bodies = 200, k.bodies[:1]
	k.Unlock()
	if g := k.got(); len(g) != 1 || !strings.Contains(g[0], `"type":"test"`) || k.token != "streng-geheim" {
		t.Fatal(g)
	}
	if b := c.want(200, "POST", "/api/webhooks/preview", hook("", "", "")); !strings.Contains(b, "store_full") {
		t.Fatal(b)
	}
	var twin struct{ ID string }
	json.Unmarshal([]byte(c.want(200, "POST", "/api/webhooks/copy", `{"ID":"`+r.ID+`"}`)), &twin)
	if h := findHook(cfg(), twin.ID); twin.ID == r.ID || h == nil || h.On || h.Name != "A (Kopie)" || h.Token != "streng-geheim" || h.Secret != "streng-geheim" || h.Text != findHook(cfg(), r.ID).Text || checkWebhook(*h) != nil {
		t.Fatal(h)
	}
	c.want(204, "POST", "/api/webhooks/delete", `{"ID":"`+twin.ID+`"}`)
	c.want(400, "POST", "/api/webhooks/copy", `{"ID":"`+twin.ID+`"}`)
	c.want(200, "POST", "/api/webhooks", hook(r.ID, k.URL+"/b", `,"DropToken":true`))
	if findHook(cfg(), r.ID).Token != "" {
		t.Fatal("Token nicht entfernt")
	}
	for i := 1; i < webhookMax; i++ {
		c.want(200, "POST", "/api/webhooks", hook("", k.URL, ""))
	}
	c.want(400, "POST", "/api/webhooks", hook("", k.URL, ""))
	c.want(400, "POST", "/api/webhooks/copy", `{"ID":"`+r.ID+`"}`)
	c.want(204, "POST", "/api/webhooks/delete", `{"ID":"`+r.ID+`"}`)
	c.want(400, "POST", "/api/webhooks/delete", `{"ID":"`+r.ID+`"}`)
	c.want(204, "POST", "/api/config", `{"ServerName":"Büro","ServerAddress":"pbs.example.org","DisplayURL":"https://d.example.org/x"}`)
	c.want(400, "POST", "/api/config", `{"ServerAddress":"http://x"}`)
	c.want(400, "POST", "/api/config", `{"DisplayURL":"x"}`)
	c.want(204, "POST", "/api/config", `{"ServerName":"","ServerAddress":"","DisplayURL":""}`)
}

// Gegenstück zu VerifySignature in pebble-webhook (internal/app/hook.go).
func TestNote(t *testing.T) {
	h := Webhook{Name: "x", URL: "http://x", Secret: "s3cret", Text: "Server {{server_name}}\nGrund: {{message}}"}
	ev := alarmEvent(Alarm{"store_full", "backup"}, german, time.Now())
	ev.ID = randomID()
	body, ct, e := render(h, Config{ServerName: "Alpha"}, hookSnap(), ev)
	var env struct {
		Version  int
		ID, Type string
		Data     struct{ Text string }
	}
	if e != nil || ct != typeJSON || json.Unmarshal([]byte(body), &env) != nil || env.Version != 1 || env.ID != ev.ID || env.Type != "alarm" || env.Data.Text != "Server Alpha\nGrund: Der Backup-Speicher backup ist fast voll" {
		t.Fatal(body, e)
	}
	bad := false
	k := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		g := func(k string) string { return r.Header.Get("X-Webhook-" + k) }
		m := hmac.New(sha256.New, []byte("s3cret"))
		m.Write([]byte("v1\n" + g("Timestamp") + "\n" + g("Event-Id") + "\n" + g("Event") + "\n" + g("Test") + "\n" + string(b)))
		bad = hex.EncodeToString(m.Sum(nil)) != g("Signature") || g("Event-Id") != env.ID || g("Event") != env.Type || g("Version") != "1" || g("Test") != "0"
	}))
	defer k.Close()
	h.URL = k.URL
	if e := postHook(h, ev, body, ct); e != nil || bad {
		t.Fatal("Signatur", e)
	}
	h.Secret = ""
	if b, ct, _ := render(h, Config{}, hookSnap(), ev); ct != typeText || b != "Grund: Der Backup-Speicher backup ist fast voll" {
		t.Fatal(b, ct)
	}
	old := Webhook{URL: "https://a/x", Secret: "s", Token: "t"}
	in := hookInput{Webhook: Webhook{Name: "x", URL: "https://a/y", Text: "x"}}
	if m, e := in.merge(&old); e != nil || m.Secret != "s" || m.Token != "t" {
		t.Fatal(m, e)
	}
	in.URL = "https://b/y"
	if _, e := in.merge(&old); e == nil {
		t.Fatal("Secret an anderen Server")
	}
}

func TestSchedule(t *testing.T) {
	loc, e := time.LoadLocation("Europe/Berlin")
	if e != nil {
		t.Skip(e)
	}
	at := func(s string) time.Time { v, _ := time.ParseInLocation("2006-01-02 15:04", s, loc); return v }
	week := &Schedule{"week", []int{1, 4}, "09:00"}
	month := &Schedule{"month", []int{1, 31}, "09:00"}
	for _, x := range []struct {
		p          *Schedule
		now        string
		last, next string
	}{
		{week, "2026-12-23 10:00", "2026-12-21 09:00", "2026-12-24 09:00"}, // Mittwoch
		{week, "2026-12-24 08:59", "2026-12-21 09:00", "2026-12-24 09:00"},
		{week, "2026-12-24 09:00", "2026-12-24 09:00", "2026-12-28 09:00"},
		{month, "2027-02-10 10:00", "2027-02-01 09:00", "2027-02-28 09:00"},
		{month, "2027-03-31 10:00", "2027-03-31 09:00", "2027-04-01 09:00"}, // nach der Zeitumstellung
		{&Schedule{"month", []int{15}, "23:30"}, "2027-01-01 00:00", "2026-12-15 23:30", "2027-01-15 23:30"},
		{&Schedule{"week", []int{7}, "00:00"}, "2027-03-28 12:00", "2027-03-28 00:00", "2027-04-04 00:00"},
	} {
		if l, n := x.p.near(at(x.now), -1), x.p.near(at(x.now), 1); !l.Equal(at(x.last)) || !n.Equal(at(x.next)) {
			t.Errorf("%v %s: %v %v", x.p, x.now, l, n)
		}
	}
	h := Webhook{Events: []string{evSchedule}, Schedule: week}
	st := &hookState{}
	step := func(now string, want bool) {
		t.Helper()
		if due, _ := st.due(h, at(now)); due != want {
			t.Fatal(now, due)
		}
	}
	step("2026-12-24 10:00", false) // neu angelegt: der Termin von heute früh zählt nicht
	step("2026-12-28 08:59", false)
	step("2026-12-28 09:00", true)
	step("2026-12-28 09:01", false)
	step("2027-01-20 11:00", true) // lange aus: einmal nachholen
	step("2027-01-20 11:01", false)
	h.Schedule = &Schedule{"week", []int{3}, "08:00"} // geändert am Mittwoch um 11: nicht sofort
	step("2027-01-20 11:02", false)
	step("2027-01-27 08:00", true)
	for _, p := range []*Schedule{nil, {"week", nil, "09:00"}, {"week", []int{8}, "09:00"}, {"month", []int{0}, "09:00"}, {"day", []int{1}, "09:00"}, {"week", []int{1}, "9:00"}, {"week", []int{1}, "24:00"}} {
		if p.valid() {
			t.Error(p)
		}
	}
	if ev := scheduleEvent(hookSnap(Alarm{Code: "ram_full"}), german, at("2027-01-27 08:00")); ev.Urgency != "warning" || !strings.Contains(ev.Message, "- Der Arbeitsspeicher") {
		t.Fatal(ev)
	}
	// Ganzer Weg: der Termin landet genau einmal beim Empfänger, der Stand übersteht einen Neustart
	tempConfig(t)
	resetHooks()
	k := newSink(t, 200)
	c := cfg()
	c.TaskHours = 24
	c.Webhooks = []Webhook{{ID: "s", Name: "s", On: true, URL: k.URL, Text: "{{message}}", Events: []string{evSchedule}, Schedule: week}}
	for _, now := range []string{"2026-12-24 10:00", "2026-12-28 09:00", "2026-12-28 09:01"} {
		stepWebhooks(hookSnap(), c, "", at(now))
		idleHooks(t)
	}
	resetHooks()
	loadHooks()
	stepWebhooks(hookSnap(), c, "", at("2026-12-28 09:05"))
	idleHooks(t)
	if g := k.got(); len(g) != 1 || g[0] != "Statusbericht: keine aktiven Alarme" {
		t.Fatal(g)
	}
}
