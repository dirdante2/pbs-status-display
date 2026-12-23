package main

import (
	"embed"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"pbsdisplay/firmware"
)

// Webseite (web/) und ihre Schnittstelle /api/*. Alles unter /api/ verlangt eine Anmeldung, außer openAPI.

//go:embed web
var webFiles embed.FS

var openAPI = []string{"/api/session", "/api/login", "/api/setup"}

// moved: Adressen der Seiten bis 0.3.0
var moved = map[string]string{"/einstellungen": "/#/settings", "/einrichten": "/#/settings/device", "/alarme": "/#/alarms"}

func handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /api/session", getSession)
	m.HandleFunc("POST /api/setup", postSetup)
	m.HandleFunc("POST /api/login", postLogin)
	m.HandleFunc("POST /api/logout", postLogout)
	m.HandleFunc("POST /api/password", postPassword)
	m.HandleFunc("GET /api/status", getStatus)
	m.HandleFunc("GET /api/display", getDisplay)
	m.HandleFunc("POST /api/key", postKey)
	m.HandleFunc("POST /api/ack", postAck)
	m.HandleFunc("POST /api/recheck", postRecheck)
	m.HandleFunc("GET /api/pages", getPages)
	m.HandleFunc("POST /api/pages", postPages)
	m.HandleFunc("GET /api/alarms", getAlarms)
	m.HandleFunc("GET /api/config", getConfig)
	m.HandleFunc("POST /api/config", postConfig)
	m.HandleFunc("GET /api/shelly", getShelly)
	m.HandleFunc("GET /api/webhooks", getWebhooks)
	m.HandleFunc("POST /api/webhooks", postWebhook)
	m.HandleFunc("POST /api/webhooks/copy", postWebhookCopy)
	m.HandleFunc("POST /api/webhooks/delete", postWebhookDelete)
	m.HandleFunc("POST /api/webhooks/test", postWebhookTest)
	m.HandleFunc("POST /api/webhooks/preview", postWebhookPreview)
	m.HandleFunc("GET /api/webhooks/fields", getWebhookFields)
	m.HandleFunc("GET /api/device", getDevice)
	m.HandleFunc("POST /api/device", postDevice)
	m.HandleFunc("GET /api/update", getUpdate)
	m.HandleFunc("POST /api/update/check", postUpdateCheck)
	m.HandleFunc("POST /api/update/install", postUpdateInstall)
	m.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) { sendError(w, 404, msg("not_found")) })
	for from, to := range moved {
		m.Handle(from, http.RedirectHandler(to, http.StatusFound))
	}
	web, _ := fs.Sub(webFiles, "web")
	m.Handle("/", http.FileServerFS(web))
	return guard(m)
}

// guard: Kopfzeilen, Herkunft und Anmeldung, bevor irgendein Handler läuft.
func guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			if r.Method != "GET" && r.Method != "HEAD" {
				w.WriteHeader(405)
				return
			}
			h.Set("Cache-Control", "no-cache")
			next.ServeHTTP(w, r)
			return
		}
		h.Set("Cache-Control", "no-store")
		if r.Method != "GET" && !sameOrigin(r) {
			sendError(w, 403, msg("bad_origin"))
			return
		}
		if !slices.Contains(openAPI, r.URL.Path) {
			if !signedIn(r) {
				sendError(w, 401, msg("signed_out"))
				return
			}
			touchWeb() // erst nach der Anmeldung: Fremde wecken weder Messung noch Display
		}
		next.ServeHTTP(w, r)
	})
}

func send(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func sendError(w http.ResponseWriter, status int, e error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(asMsg(e))
}

// receive liest einen JSON-Körper; bei Fehlern ist die Antwort schon geschickt.
func receive(w http.ResponseWriter, r *http.Request, v interface{}) bool {
	d := json.NewDecoder(io.LimitReader(r.Body, 1<<19))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil {
		sendError(w, 400, msg("bad_input"))
		return false
	}
	return true
}

func getSession(w http.ResponseWriter, r *http.Request) {
	d, e := currentAuth()
	exe, _ := os.Executable()
	host, _ := os.Hostname()
	if demoMode {
		host, exe = "pbs-demo", "/opt/pbsdisplay/pbsdisplay"
	}
	v := map[string]interface{}{"Language": cfg().lang(), "Host": host, "Demo": demoMode, "Locked": e != nil,
		"Setup": e == nil && d == nil && (!demoMode || demoLogin), "SignedIn": signedIn(r), "Reset": exe + " -reset-password"}
	send(w, v)
}

func postSetup(w http.ResponseWriter, r *http.Request) {
	var q struct{ Password, Language string }
	if !receive(w, r, &q) {
		return
	}
	if !ownHost(r.Host) {
		sendError(w, 403, msg("setup_host"))
		return
	}
	if d, e := currentAuth(); d != nil || e != nil {
		sendError(w, 409, msg("setup_done"))
		return
	}
	if !validLang(q.Language) {
		sendError(w, 400, msg("bad_input"))
		return
	}
	if !hashing.TryLock() {
		sendError(w, 429, msg("login_wait", "1"))
		return
	}
	d, e := setPassword(q.Password, true)
	hashing.Unlock()
	if e != nil {
		sendError(w, 400, e)
		return
	}
	if e = updateConfig(func(c *Config) error { c.Language = q.Language; return nil }); e != nil {
		sendError(w, 500, e)
		return
	}
	d.setCookie(w, time.Now())
	w.WriteHeader(204)
}

func postLogin(w http.ResponseWriter, r *http.Request) {
	var q struct{ Password string }
	if !receive(w, r, &q) {
		return
	}
	d, e := currentAuth()
	if e != nil {
		sendError(w, 503, msg("auth_unreadable"))
		return
	}
	if d == nil {
		sendError(w, 409, msg("setup_first"))
		return
	}
	if e = verify(d, r, q.Password); e != nil {
		sendError(w, loginStatus(e), e)
		return
	}
	d.setCookie(w, time.Now())
	w.WriteHeader(204)
}

func loginStatus(e error) int {
	if asMsg(e).Code == "login_wait" {
		return 429
	}
	return 403
}

func postLogout(w http.ResponseWriter, r *http.Request) {
	if d, _ := currentAuth(); d != nil {
		http.SetCookie(w, &http.Cookie{Name: d.cookieName(), Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteStrictMode})
	}
	w.WriteHeader(204)
}

func postPassword(w http.ResponseWriter, r *http.Request) {
	var q struct{ Old, New string }
	if !receive(w, r, &q) {
		return
	}
	d, e := currentAuth()
	if e != nil || d == nil {
		sendError(w, 409, msg("demo_password"))
		return
	}
	if e = checkPassword(q.New); e != nil {
		sendError(w, 400, e)
		return
	}
	if e = verify(d, r, q.Old); e != nil {
		sendError(w, loginStatus(e), e)
		return
	}
	if d, e = setPassword(q.New, false); e != nil {
		sendError(w, 500, e)
		return
	}
	d.setCookie(w, time.Now())
	w.WriteHeader(204)
}

type firmwareInfo struct {
	Installed, Bundled string // Installed leer = Display meldet keine Version
	Outdated           bool
}

// firmwareState: Aufruf nur mit mu.
func firmwareState() firmwareInfo {
	v := firmwareInfo{Installed: panelVersion(), Bundled: firmware.Version}
	v.Outdated = state.Config.Device != virtualDevice && state.Panel != nil && newer(v.Bundled, v.Installed)
	return v
}

func getStatus(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	s, c, panel := state.Snapshot, state.Config, state.Panel
	v := map[string]interface{}{"Updated": s.Updated, "Facts": s.f, "Notes": s.Notes, "Alarms": alarmStates(), "Panel": panel,
		"USB": state.USB, "Device": c.Device, "Remote": c.Device == virtualDevice || remoteReady(), "Version": state.Version,
		"Firmware": firmwareState(), "Language": c.lang(), "Average": c.Average, "IdleSeconds": c.IdleSeconds, "TaskHours": c.TaskHours}
	mu.Unlock()
	v["Pages"] = arrange(buildMenu(s.f, s.Alarms, c.lang()), c)
	v["Update"] = updateBadge()
	send(w, v)
}

func getDisplay(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	v := screen
	if state.Config.Device != virtualDevice {
		v = deviceScreen()
	}
	mu.Unlock()
	send(w, v)
}

// canPress: Der Knopf der Webseite wirkt.
func canPress() bool {
	mu.Lock()
	defer mu.Unlock()
	return state.Config.Device == virtualDevice || remoteReady()
}

func pushKey(down bool, at time.Time) {
	select {
	case keyDown <- KeyEvent{down, at}:
	default:
	}
}

func postKey(w http.ResponseWriter, r *http.Request) {
	var q struct{ Down bool }
	if !receive(w, r, &q) {
		return
	}
	if !canPress() {
		sendError(w, 409, msg("no_remote"))
		return
	}
	pushKey(q.Down, time.Now())
	w.WriteHeader(204)
}

// postAck bestätigt alle offenen Alarme wie am Gerät: erster Druck zeigt sie an, zweiter bestätigt.
func postAck(w http.ResponseWriter, r *http.Request) {
	if !canPress() {
		sendError(w, 409, msg("no_remote"))
		return
	}
	mu.Lock()
	n := 0
	if p := state.Panel; p != nil && len(p.Pending) > 0 {
		n = 2
		if p.Confirm {
			n = 1
		}
	}
	mu.Unlock()
	now := time.Now()
	for i := 0; i < n; i++ {
		pushKey(true, now)
		pushKey(false, now)
	}
	w.WriteHeader(204)
}

func postRecheck(w http.ResponseWriter, r *http.Request) {
	checkNow()
	w.WriteHeader(204)
}

// getPages liefert alle einstellbaren Seiten, auch die ausgeblendeten. Ready = erste Prüfung ist durch.
func getPages(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	s, c := state.Snapshot, state.Config
	mu.Unlock()
	type item struct {
		Page
		Hidden, Fixed bool
		Sub           []item `json:",omitempty"`
	}
	make1 := func(p Page) item {
		return item{Page: p, Hidden: slices.Contains(c.Hidden, p.ID), Fixed: dynamicPage(p.ID)}
	}
	list := []item{}
	for _, m := range sortMenu(buildMenu(s.f, s.Alarms, c.lang()), c.Order) {
		x := make1(m.Page)
		for _, p := range m.Sub {
			x.Sub = append(x.Sub, make1(p))
		}
		list = append(list, x)
	}
	send(w, map[string]interface{}{"Pages": list, "Ready": s.f.SlowDone})
}

func postPages(w http.ResponseWriter, r *http.Request) {
	var q struct {
		Order, Hidden []string
		Reset         bool
	}
	if !receive(w, r, &q) {
		return
	}
	saved(w, updateConfig(func(c *Config) error {
		if q.Reset {
			c.Order, c.Hidden = nil, nil
			return nil
		}
		return mergeLayout(c, q.Order, q.Hidden)
	}))
}

func saved(w http.ResponseWriter, e error) {
	switch {
	case e == nil:
		w.WriteHeader(204)
	case asMsg(e).Code == "save_failed":
		sendError(w, 500, e)
	default:
		sendError(w, 400, e)
	}
}

func getAlarms(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	rows := alarmRows(state.Config, alarmStates())
	mu.Unlock()
	send(w, rows)
}

func getConfig(w http.ResponseWriter, r *http.Request) {
	c := cfg()
	c.Webhooks = nil // enthalten Tokens, siehe getWebhooks
	send(w, map[string]interface{}{"Config": c, "Choices": choices()})
}

func postConfig(w http.ResponseWriter, r *http.Request) {
	var p ConfigPatch
	if !receive(w, r, &p) {
		return
	}
	e := updateConfig(p.apply)
	if e == nil {
		checkNow()
	}
	saved(w, e)
}

func getShelly(w http.ResponseWriter, r *http.Request) {
	u := r.URL.Query().Get("url")
	if !reURL.MatchString(u) {
		sendError(w, 400, msg("bad_shelly"))
		return
	}
	if demoMode {
		a, b := 37.8, 12.4
		send(w, []ShellyChannelInfo{{0, "Backup-Server", true, &a}, {1, "Switch", true, &b}})
		return
	}
	list, e := shellyChannels(u)
	if e != nil {
		sendError(w, 502, e)
		return
	}
	send(w, list)
}
