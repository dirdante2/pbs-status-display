package main

import (
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"maps"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Anmeldung mit einem Passwort für die ganze Seite. auth.json (0600, neben config.json) enthält den Passwort-Hash und
// den Schlüssel, mit dem die Sitzungs-Cookies signiert sind. Fehlt die Datei, legt der erste Besucher das Passwort
// fest; ist sie unlesbar, bleibt die Seite gesperrt.

const (
	sessionTime = 30 * 24 * time.Hour
	passwordMin = 8
	passwordMax = 256
)

// hashRounds ist im Test kleiner.
var hashRounds = 600000

type authData struct {
	ID         string // Teil des Cookie-Namens: Cookies trennen keine Ports, zwei Server über SSH-Tunnel sonst schon
	Salt, Hash []byte
	Rounds     int
	Secret     []byte
}

var auth = struct {
	sync.Mutex
	data  *authData
	err   error
	stamp os.FileInfo
}{}

// demoLogin: Demo mit Ersteinrichtung und Anmeldung, nur im Speicher.
var demoLogin bool

func authPath() string { return filepath.Join(filepath.Dir(configPath), "auth.json") }

// currentAuth liefert die gültigen Zugangsdaten; nil ohne Fehler = noch kein Passwort. Änderungen an der Datei
// (-reset-password bei laufendem Dienst) wirken bei der nächsten Anfrage.
func currentAuth() (*authData, error) {
	auth.Lock()
	defer auth.Unlock()
	return loadAuth()
}

func loadAuth() (*authData, error) {
	if demoMode {
		return auth.data, nil
	}
	st, e := os.Stat(authPath())
	if errors.Is(e, os.ErrNotExist) {
		auth.data, auth.stamp, auth.err = nil, nil, nil
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	if o := auth.stamp; o != nil && os.SameFile(o, st) && o.ModTime().Equal(st.ModTime()) && o.Size() == st.Size() {
		return auth.data, auth.err
	}
	auth.stamp, auth.data, auth.err = st, nil, nil
	b, e := os.ReadFile(authPath())
	d := new(authData)
	if e == nil {
		e = json.Unmarshal(b, d)
	}
	if e == nil && (d.ID == "" || len(d.Salt) < 16 || len(d.Hash) != 32 || len(d.Secret) != 32 || d.Rounds < 1) {
		e = errors.New("auth.json unvollständig")
	}
	if e != nil {
		auth.err = e
		return nil, e
	}
	auth.data = d
	return d, nil
}

func random(n int) []byte {
	b := make([]byte, n)
	rand.Read(b)
	return b
}

func checkPassword(p string) error {
	if utf8.RuneCountInString(p) < passwordMin {
		return fail("password_short", strconv.Itoa(passwordMin))
	}
	if len(p) > passwordMax {
		return fail("bad_input")
	}
	return nil
}

// setPassword speichert ein neues Passwort mit neuem Schlüssel: Alle bisherigen Sitzungen enden. first = nur, wenn
// noch keines festgelegt ist.
func setPassword(p string, first bool) (*authData, error) {
	if e := checkPassword(p); e != nil {
		return nil, e
	}
	d := &authData{ID: base64.RawURLEncoding.EncodeToString(random(6)), Salt: random(16), Rounds: hashRounds, Secret: random(32)}
	var e error
	if d.Hash, e = d.hash(p); e != nil {
		return nil, e
	}
	auth.Lock()
	defer auth.Unlock()
	if first {
		if old, e := loadAuth(); old != nil || e != nil {
			return nil, fail("setup_done")
		}
	}
	if !demoMode {
		b, e := json.Marshal(d)
		if e == nil {
			e = writeFile(authPath(), append(b, '\n'), 0600)
		}
		if e != nil {
			return nil, fail("save_failed", e.Error())
		}
		auth.stamp = nil
	}
	auth.data, auth.err = d, nil
	return d, nil
}

func resetPassword() error {
	e := os.Remove(authPath())
	if errors.Is(e, os.ErrNotExist) {
		return nil
	}
	return e
}

func (d *authData) hash(p string) ([]byte, error) {
	return pbkdf2.Key(sha256.New, p, d.Salt, d.Rounds, 32)
}

func (d *authData) cookieName() string { return "pbsdisplay_" + d.ID }

func (d *authData) sign(v string) string {
	m := hmac.New(sha256.New, d.Secret)
	m.Write([]byte(v))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

func (d *authData) setCookie(w http.ResponseWriter, now time.Time) {
	exp := strconv.FormatInt(now.Add(sessionTime).Unix(), 10)
	// Ohne Secure: Die Seite läuft im LAN über HTTP
	http.SetCookie(w, &http.Cookie{Name: d.cookieName(), Value: exp + "." + d.sign(exp), Path: "/", MaxAge: int(sessionTime.Seconds()), HttpOnly: true, SameSite: http.SameSiteStrictMode})
}

func (d *authData) valid(r *http.Request, now time.Time) bool {
	c, e := r.Cookie(d.cookieName())
	if e != nil {
		return false
	}
	exp, sig, ok := strings.Cut(c.Value, ".")
	if !ok || !hmac.Equal([]byte(sig), []byte(d.sign(exp))) {
		return false
	}
	t, e := strconv.ParseInt(exp, 10, 64)
	return e == nil && now.Unix() < t
}

// signedIn: Anfrage gehört zu einer gültigen Sitzung.
func signedIn(r *http.Request) bool {
	if demoMode && !demoLogin {
		return true
	}
	d, e := currentAuth()
	return e == nil && d != nil && d.valid(r, time.Now())
}

// Fehlversuche je Adresse: ab dem dritten wächst die Wartezeit bis eine Minute.
type tries struct {
	n     int
	until time.Time
}

var (
	throttle   = map[string]*tries{}
	throttleMu sync.Mutex
	hashing    sync.Mutex // höchstens eine Passwortprüfung gleichzeitig, sie kostet Rechenzeit
)

func wait(ip string, now time.Time) time.Duration {
	throttleMu.Lock()
	defer throttleMu.Unlock()
	if t := throttle[ip]; t != nil {
		return t.until.Sub(now)
	}
	return 0
}

func noteTry(ip string, ok bool, now time.Time) {
	throttleMu.Lock()
	defer throttleMu.Unlock()
	if ok {
		delete(throttle, ip)
		return
	}
	if len(throttle) > 1000 {
		maps.DeleteFunc(throttle, func(_ string, t *tries) bool { return now.After(t.until) })
	}
	t := throttle[ip]
	if t == nil || now.Sub(t.until) > time.Hour {
		t = &tries{}
		throttle[ip] = t
	}
	t.n++
	t.until = now
	if t.n >= 3 {
		t.until = now.Add(min(time.Minute, time.Second<<min(t.n-2, 6)))
	}
}

// clientKey ist die Adresse für die Drosselung. Ein Gerät hat beliebig viele IPv6-Adressen, daher zählt dort das Netz.
func clientKey(addr string) string {
	a, e := netip.ParseAddrPort(addr)
	if e != nil {
		return addr
	}
	ip := a.Addr().Unmap().WithZone("")
	if ip.Is4() {
		return ip.String()
	}
	n, _ := ip.Prefix(64)
	return n.String()
}

// verify prüft ein Passwort samt Wartezeit nach Fehlversuchen.
func verify(d *authData, r *http.Request, p string) error {
	ip := clientKey(r.RemoteAddr)
	if w := wait(ip, time.Now()); w > 0 {
		return fail("login_wait", strconv.Itoa(int(w.Seconds())+1))
	}
	if len(p) > passwordMax {
		return fail("login_wrong")
	}
	for end := time.Now().Add(3 * time.Second); !hashing.TryLock(); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(end) {
			return fail("login_wait", "1")
		}
	}
	defer hashing.Unlock()
	if w := wait(ip, time.Now()); w > 0 { // gleichzeitige Versuche derselben Adresse
		return fail("login_wait", strconv.Itoa(int(w.Seconds())+1))
	}
	h, e := d.hash(p)
	ok := e == nil && subtle.ConstantTimeCompare(h, d.Hash) == 1
	noteTry(ip, ok, time.Now())
	if !ok {
		return fail("login_wrong")
	}
	return nil
}

// sameOrigin: Schreibende Anfragen nur von der eigenen Seite. Der Vergleich enthält den Port, denn SameSite-Cookies
// gehen auch von anderen Diensten desselben Servers mit (etwa der PBS-Oberfläche auf 8007).
func sameOrigin(r *http.Request) bool {
	u, e := url.Parse(r.Header.Get("Origin"))
	site := r.Header.Get("Sec-Fetch-Site")
	return e == nil && u.Host != "" && strings.EqualFold(u.Host, r.Host) && (site == "" || site == "same-origin") &&
		strings.HasPrefix(r.Header.Get("Content-Type"), "application/json")
}

// ownHost: Das erste Passwort darf nur festlegen, wer die Seite über IP oder Servernamen öffnet. Sonst könnte eine
// fremde Webseite ihren Namen auf diese Adresse zeigen lassen (DNS-Rebinding) und das Passwort selbst setzen.
func ownHost(host string) bool {
	if h, _, e := net.SplitHostPort(host); e == nil {
		host = h
	}
	host = strings.ToLower(strings.Trim(host, "[]"))
	name, _ := os.Hostname()
	name = strings.ToLower(name)
	if net.ParseIP(host) != nil || !strings.Contains(host, ".") || host == name {
		return true
	}
	// Nur Endungen, die es im öffentlichen DNS nicht gibt: pbs.fremde-domain.de darf nicht als eigener Name gelten
	short, _, _ := strings.Cut(name, ".")
	rest, ok := strings.CutPrefix(host, short+".")
	return ok && short != "" && slices.Contains([]string{"local", "lan", "home.arpa", "fritz.box", "internal"}, rest)
}
