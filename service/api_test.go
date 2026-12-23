package main

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

type client struct {
	t      *testing.T
	h      http.Handler
	cookie *http.Cookie
	ip     string
}

func (c *client) do(method, path, body string, change ...func(*http.Request)) *httptest.ResponseRecorder {
	c.t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Host = "192.0.2.1:8787"
	r.RemoteAddr = c.ip + ":1234"
	if method == "POST" {
		r.Header.Set("Origin", "http://192.0.2.1:8787")
		r.Header.Set("Content-Type", "application/json")
	}
	if c.cookie != nil {
		r.AddCookie(c.cookie)
	}
	for _, f := range change {
		f(r)
	}
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, r)
	for _, k := range w.Result().Cookies() {
		c.cookie = k
	}
	return w
}

func (c *client) want(code int, method, path, body string, change ...func(*http.Request)) string {
	c.t.Helper()
	w := c.do(method, path, body, change...)
	if w.Code != code {
		c.t.Fatalf("%s %s: %d statt %d: %s", method, path, w.Code, code, w.Body)
	}
	return w.Body.String()
}

func routes(t *testing.T) [][]string {
	b, _ := os.ReadFile("api.go")
	r := regexp.MustCompile(`HandleFunc\("(GET|POST) (/api/[a-z/]+)"`).FindAllStringSubmatch(string(b), -1)
	if len(r) < 20 {
		t.Fatal("Routen", len(r))
	}
	return r
}

func TestAuth(t *testing.T) {
	tempConfig(t)
	hashRounds = 1000
	const pw, pw2 = `geheim-ä1`, `anders-ü2`
	c := &client{t: t, h: handler(), ip: "192.0.2.9"}
	locked := func() {
		t.Helper()
		old := lastWeb.Load()
		for _, r := range routes(t) {
			open := r[2] == "/api/session" || r[2] == "/api/login" || r[2] == "/api/setup"
			if w := c.do(r[1], r[2], "{}"); !open && w.Code != 401 {
				t.Fatal(r[2], w.Code)
			}
		}
		if c.want(401, "GET", "/api/gibtsnicht", ""); lastWeb.Load() != old {
			t.Fatal("Fremde wecken die Messung")
		}
	}
	setup := `{"Password":"` + pw + `","Language":"en"}`
	locked()
	if s := c.want(200, "GET", "/api/session", ""); !strings.Contains(s, `"Setup":true`) || !strings.Contains(s, `"SignedIn":false`) {
		t.Fatal(s)
	}
	c.want(409, "POST", "/api/login", `{"Password":"x"}`)
	c.want(400, "POST", "/api/setup", `{"Password":"kurz","Language":"de"}`)
	c.want(400, "POST", "/api/setup", `{"Password":"`+pw+`","Language":"fr"}`)
	// Fremde Herkunft, anderer Port, kein Origin, kein JSON, DNS-Rebinding
	for _, f := range []func(*http.Request){
		func(r *http.Request) { r.Header.Set("Origin", "http://boese.example") },
		func(r *http.Request) { r.Header.Set("Origin", "https://192.0.2.1:8007") },
		func(r *http.Request) { r.Header.Del("Origin") },
		func(r *http.Request) { r.Header.Set("Origin", "null") },
		func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") },
		func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "same-site") },
		func(r *http.Request) { r.Host = "boese.example"; r.Header.Set("Origin", "http://boese.example") },
	} {
		c.want(403, "POST", "/api/setup", setup, f)
	}
	c.want(204, "POST", "/api/setup", setup)
	if cfg().Language != "en" {
		t.Fatal("Sprache")
	}
	if st, _ := os.Stat(authPath()); st.Mode().Perm() != 0600 {
		t.Fatal(st.Mode())
	}
	if b, _ := os.ReadFile(authPath()); strings.Contains(string(b), pw) {
		t.Fatal("Klartext")
	}
	if k := c.cookie; !k.HttpOnly || k.SameSite != http.SameSiteStrictMode {
		t.Fatal(k)
	}
	c.want(200, "GET", "/api/status", "")
	first := c.cookie
	c.want(409, "POST", "/api/setup", setup)
	// Verfälschtes und abgelaufenes Cookie
	d, _ := currentAuth()
	c.cookie = &http.Cookie{Name: first.Name, Value: "9999999999." + strings.SplitN(first.Value, ".", 2)[1]}
	c.want(401, "GET", "/api/status", "")
	c.cookie = &http.Cookie{Name: first.Name, Value: "1000." + d.sign("1000")}
	c.want(401, "GET", "/api/status", "")
	c.cookie = nil
	locked()
	// Fehlversuche: Wartezeit nur für diese Adresse
	for i := 0; i < 2; i++ { // der dritte war die leere Anfrage aus locked()
		c.want(403, "POST", "/api/login", `{"Password":"falsch"}`)
	}
	if s := c.want(429, "POST", "/api/login", `{"Password":"`+pw+`"}`); !strings.Contains(s, "login_wait") {
		t.Fatal(s)
	}
	c.ip = "192.0.2.10"
	c.want(204, "POST", "/api/login", `{"Password":"`+pw+`"}`)
	c.want(403, "POST", "/api/password", `{"Old":"falsch","New":"`+pw2+`"}`)
	c.want(400, "POST", "/api/password", `{"Old":"`+pw+`","New":"kurz"}`)
	c.want(204, "POST", "/api/password", `{"Old":"`+pw+`","New":"`+pw2+`"}`)
	c.want(200, "GET", "/api/status", "")
	fresh := c.cookie
	c.cookie = first
	c.want(401, "GET", "/api/status", "")
	c.cookie = fresh
	c.want(204, "POST", "/api/logout", "{}")
	if c.cookie.MaxAge >= 0 {
		t.Fatal("Cookie bleibt")
	}
	// Reset bei laufendem Dienst, danach unlesbare Datei: gesperrt statt offen
	c.cookie = fresh
	if e := resetPassword(); e != nil {
		t.Fatal(e)
	}
	c.want(401, "GET", "/api/status", "")
	c.want(204, "POST", "/api/setup", setup)
	os.WriteFile(authPath(), []byte("{kaputt"), 0600)
	if s := c.want(200, "GET", "/api/session", ""); !strings.Contains(s, `"Locked":true`) || !strings.Contains(s, `"Setup":false`) {
		t.Fatal(s)
	}
	c.want(401, "GET", "/api/status", "")
	c.want(409, "POST", "/api/setup", setup)
	c.want(503, "POST", "/api/login", `{"Password":"`+pw+`"}`)
}

func TestTries(t *testing.T) {
	now := time.Now()
	for i, want := range []time.Duration{0, 0, 2, 4, 8, 16, 32, 60, 60} {
		noteTry("x", false, now)
		if w := wait("x", now); w != want*time.Second {
			t.Fatal(i, w)
		}
	}
	noteTry("x", true, now)
	if wait("x", now) != 0 {
		t.Fatal("bleibt gesperrt")
	}
}

func TestAPI(t *testing.T) {
	tempConfig(t)
	demoMode = true
	defer func() { demoMode = false }()
	s := demoSnapshot(0)
	mu.Lock()
	state.Snapshot = s
	mu.Unlock()
	c := &client{t: t, h: handler(), ip: "192.0.2.11"}
	var st struct {
		Pages []Menu
		Facts Facts
	}
	if json.Unmarshal([]byte(c.want(200, "GET", "/api/status", "")), &st) != nil || len(st.Pages) != 6 || st.Facts.Stores[0].Name != "backup" {
		t.Fatal(st)
	}
	c.want(204, "POST", "/api/pages", `{"Order":["netz","speicher"],"Hidden":["speicher"]}`)
	json.Unmarshal([]byte(c.want(200, "GET", "/api/status", "")), &st)
	if len(st.Pages) != 5 || st.Pages[1].ID != "netz" {
		t.Fatal(ids(st.Pages))
	}
	var all struct {
		Pages []struct {
			ID            string
			Hidden, Fixed bool
		}
	}
	json.Unmarshal([]byte(c.want(200, "GET", "/api/pages", "")), &all)
	if len(all.Pages) != 6 || !all.Pages[0].Fixed || !all.Pages[2].Hidden || all.Pages[2].ID != "speicher" {
		t.Fatal(all)
	}
	c.want(204, "POST", "/api/pages", `{"Reset":true}`)
	if len(cfg().Order)+len(cfg().Hidden) != 0 {
		t.Fatal(cfg())
	}
	c.want(204, "POST", "/api/config", `{"IdleSeconds":120,"Language":"en","Disks":{"Shown":["/dev/a"],"Selected":[]}}`)
	if v := cfg(); v.IdleSeconds != 120 || v.Language != "en" || v.AlarmSeconds != 60 || len(v.Ignored) != 1 {
		t.Fatal(v)
	}
	c.want(400, "POST", "/api/config", `{"Listen":"0.0.0.0:1"}`)
	c.want(400, "POST", "/api/config", `{"IdleSeconds":0}`)
	c.want(400, "POST", "/api/config", `{"Device":"/etc/passwd"}`)
	c.want(404, "GET", "/api/gibtsnicht", "")
	for from, to := range moved {
		if w := c.do("GET", from, ""); w.Code != 302 || w.Header().Get("Location") != to {
			t.Fatal(from, w.Code)
		}
	}
	for _, p := range []string{"/", "/app.css", "/js/main.js", "/i18n/de.json"} {
		c.want(200, "GET", p, "")
	}
}

// Jeder Code, den der Dienst liefert, hat in beiden Sprachen einen Text; die Wörterbücher haben gleiche Schlüssel.
func TestTranslations(t *testing.T) {
	dict := map[string]map[string]string{}
	for _, l := range []string{german, english} {
		b, _ := webFiles.ReadFile("web/i18n/" + l + ".json")
		m := map[string]string{}
		if e := json.Unmarshal(b, &m); e != nil {
			t.Fatal(l, e)
		}
		dict[l] = m
	}
	holes := regexp.MustCompile(`\{[a-z]+\}`)
	count := func(s string) string {
		h := holes.FindAllString(s, -1)
		m := map[string]bool{}
		r := []string{}
		for _, x := range h {
			if !m[x] {
				m[x] = true
				r = append(r, x)
			}
		}
		if len(r) > 1 && r[0] > r[1] {
			r[0], r[1] = r[1], r[0]
		}
		return strings.Join(r, "")
	}
	for a, b := range map[string]string{german: english, english: german} {
		for k, v := range dict[a] {
			if o, ok := dict[b][k]; !ok || v == "" {
				t.Errorf("%s fehlt in %s", k, b)
			} else if count(v) != count(o) {
				t.Errorf("Platzhalter in %s", k)
			}
		}
	}
	need := map[string]bool{}
	files, _ := fs.Glob(os.DirFS("."), "*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, _ := os.ReadFile(f)
		for _, m := range regexp.MustCompile(`\b(msg|fail|s\.note|step)\((?:\d+, |from\+[^"]*, )?"([a-z_0-9]+)"`).FindAllStringSubmatch(string(b), -1) {
			if m[1] == "step" {
				need["step."+m[2]] = true
			} else {
				need["msg."+m[2]] = true
			}
		}
	}
	need["step.wait_port"] = true
	for _, a := range activityText {
		need["activity."+a.Kind] = true
	}
	for c := range alarmText {
		need["alarm."+c] = c != moreCode
	}
	for _, d := range catalog {
		need["alarmtype."+d.ID], need["alarmtype."+d.ID+".when"], need["group."+d.Group] = true, true, true
	}
	if len(need) < 80 {
		t.Fatal("Codes nicht gefunden", len(need))
	}
	for k, yes := range need {
		if yes && dict[german][k] == "" {
			t.Errorf("Text fehlt: %s", k)
		}
	}
	// Schlüssel, die die Oberfläche benutzt: t('…') und data-t
	fs.WalkDir(webFiles, "web/js", func(p string, d fs.DirEntry, _ error) error {
		if d.IsDir() {
			return nil
		}
		b, _ := webFiles.ReadFile(p)
		for _, m := range regexp.MustCompile(`\bt\('([a-zA-Z0-9_.]+)'`).FindAllStringSubmatch(string(b), -1) {
			if dict[german][m[1]] == "" {
				t.Errorf("%s: %s", p, m[1])
			}
		}
		return nil
	})
}

func TestOwnHost(t *testing.T) {
	name, _ := os.Hostname()
	name, _, _ = strings.Cut(strings.ToLower(name), ".")
	for h, want := range map[string]bool{"192.0.2.1:8787": true, "[fe80::1]:8787": true, "localhost:8787": true, name + ":8787": true, name + ".local": true,
		name + ".example.com:8787": false, "example.com": false, name + ".lan.example.com": false} {
		if ownHost(h) != want {
			t.Error(h)
		}
	}
	for a, want := range map[string]string{"192.0.2.1:5": "192.0.2.1", "[::ffff:192.0.2.1]:5": "192.0.2.1", "[2001:db8::1:2]:5": "2001:db8::/64", "[fe80::7%eth0]:5": "fe80::/64"} {
		if clientKey(a) != want {
			t.Error(a, clientKey(a))
		}
	}
}
