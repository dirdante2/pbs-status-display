package main

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"pbsdisplay"
)

func TestParseChangelog(t *testing.T) {
	got := parseChangelog("# Changelog\n\n## Unveröffentlicht\n\n## 1.1.0 – 2026-01-02\n- behoben: b\n- neu: a\r\nText\n- ohne\n\n## 1.0.0 – 2026-01-01\n- geändert: c\n")
	want := []Changes{{"1.1.0", "2026-01-02", []Change{{"new", "a"}, {"fixed", "b"}, {"", "ohne"}}}, {"1.0.0", "2026-01-01", []Change{{"changed", "c"}}}}
	if !reflect.DeepEqual(got, want) {
		t.Error(got)
	}
}

// Die Liste erscheint auf der Update-Seite: jede Version mit Datum, jeder Punkt mit Art und höchstens eine Zeile lang.
func TestChangelogStyle(t *testing.T) {
	list, found := parseChangelog(pbsdisplay.Changelog), false
	for i, c := range list {
		found = found || c.Version == version
		if _, e := time.Parse("2006-01-02", c.Date); c.Version != "" && e != nil {
			t.Error("Datum:", c.Version, c.Date)
		}
		if c.Version == "" && i > 0 || i > 0 && list[i-1].Version != "" && !newer(list[i-1].Version, c.Version) {
			t.Error("Reihenfolge:", c.Version)
		}
		for _, x := range c.Items {
			if x.Kind == "" || utf8.RuneCountInString(x.Text) > 120 {
				t.Error("neu:/geändert:/behoben: fehlt oder zu lang:", x.Text)
			}
		}
	}
	if !found {
		t.Error("Abschnitt fehlt:", version)
	}
}

// Nach übersprungenen Versionen stehen alle Änderungen dazwischen da; Entwürfe und Vorabversionen zählen nicht.
func TestFetchRelease(t *testing.T) {
	body, code := "", 200
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(code); w.Write([]byte(body)) }))
	defer s.Close()
	old, oldVersion := releaseAPI, version
	releaseAPI, version = s.URL, "1.0.0.7"
	defer func() { releaseAPI, version = old, oldVersion }()
	rel := func(v, extra string) string {
		return `{"tag_name":"v` + v + `","published_at":"2026-01-02T03:04:05Z","html_url":"https://github.com/x/` + v + `","body":"- neu: ` + v + `"` + extra + `}`
	}
	body = "[" + strings.Join([]string{rel("1.1.0", ""), rel("3.0.0", `,"draft":true`), rel("4.0.0", `,"prerelease":true`), rel("1.2.0", ""), rel("unlesbar", ""), rel("1.0.0", "")}, ",") + "]"
	v, e := fetchRelease()
	if e != nil || v.Version != "1.2.0" || v.URL != "https://github.com/x/1.2.0" || len(v.Changes) != 2 || v.Changes[0].Version != "1.2.0" || v.Changes[1].Items[0] != (Change{"new", "1.1.0"}) {
		t.Error(v, e)
	}
	for _, bad := range []string{"[]", "{}", "[" + rel("unlesbar", "") + "]"} {
		if body = bad; true {
			if v, e := fetchRelease(); e == nil {
				t.Error(bad, v)
			}
		}
	}
	if body, code = "[]", 403; true {
		if _, e := fetchRelease(); e == nil {
			t.Error("403")
		}
	}
}

func TestUpdateDue(t *testing.T) {
	now, m := time.Now(), msg("update_offline")
	for _, c := range []struct {
		age  time.Duration
		err  *Msg
		want bool
	}{{time.Hour, nil, false}, {25 * time.Hour, nil, true}, {5 * time.Minute, &m, false}, {time.Hour, &m, true}} {
		if updateDue(now.Add(-c.age), c.err) != c.want {
			t.Error(c)
		}
	}
	if !updateDue(time.Time{}, nil) {
		t.Error("nach dem Start")
	}
}

// Die Automatik darf nach einem Rückfall nicht dieselbe Version wieder installieren.
func TestAutoAllowed(t *testing.T) {
	now := time.Now()
	run := func(v, step string, age time.Duration) *UpdateRun {
		return &UpdateRun{Version: v, Step: step, Time: now.Add(-age).Unix()}
	}
	for _, c := range []struct {
		run  *UpdateRun
		want bool
	}{
		{nil, true}, {run("1.0.0", "rolled_back", time.Hour), true}, {run("2.0.0", "rolled_back", 900*time.Hour), false},
		{run("2.0.0", "failed", time.Hour), false}, {run("2.0.0", "failed", 13*time.Hour), true},
		{run("2.0.0", "ok", 900*time.Hour), false}, {run("2.0.0", "download", time.Minute), false},
	} {
		if autoAllowed(c.run, "2.0.0", now) != c.want {
			t.Error(c.run, c.want)
		}
	}
}
