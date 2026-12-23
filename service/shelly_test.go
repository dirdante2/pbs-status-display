package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestShellyURL(t *testing.T) {
	if u := shellyURL("http://192.0.2.20/", 1); u != "http://192.0.2.20/rpc/Switch.GetStatus?id=1" {
		t.Fatal(u)
	}
}

func TestShellyChannels(t *testing.T) {
	code := 200
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(code)
		switch r.URL.Path {
		case "/rpc/Shelly.GetConfig":
			w.Write([]byte(`{"sys":{},"switch:0":{"id":0,"name":null},"switch:1":{"id":1,"name":"Backup"}}`))
		case "/rpc/Shelly.GetStatus":
			w.Write([]byte(`{"sys":{},"switch:1":{"id":1,"output":true,"apower":59.3},"switch:0":{"id":0,"output":false}}`))
		}
	}))
	defer s.Close()
	l, e := shellyChannels(s.URL)
	if e != nil || len(l) != 2 || l[0].ID != 0 || l[0].Name != "" || l[0].W != nil || l[1].Name != "Backup" || !l[1].On || *l[1].W != 59.3 {
		t.Fatal(l, e)
	}
	code = 401
	if _, e = shellyChannels(s.URL); e == nil || !strings.Contains(e.Error(), "shelly_password") {
		t.Fatal(e)
	}
	demoMode = true
	defer func() { demoMode = false }()
	for _, u := range []string{"", "file:///etc/passwd", "http://192.0.2.1/pfad"} {
		w := httptest.NewRecorder()
		handler().ServeHTTP(w, httptest.NewRequest("GET", "/api/shelly?url="+url.QueryEscape(u), nil))
		if w.Code != 400 {
			t.Fatal(u, w.Code)
		}
	}
}
