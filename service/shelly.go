package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"
)

// shellyURL ist die Statusabfrage für einen Kanal der Shelly-Steckdose.
func shellyURL(base string, channel int) string {
	return fmt.Sprintf("%s/rpc/Switch.GetStatus?id=%d", strings.TrimRight(base, "/"), channel)
}

// ShellyChannelInfo ist ein schaltbarer Kanal zur Auswahl in den Einstellungen.
type ShellyChannelInfo struct {
	ID   int
	Name string
	On   bool
	W    *float64 // fehlt bei Kanälen ohne Leistungsmessung
}

var shellyClient = http.Client{Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}}

func shellyRPC(base, method string) (map[string]json.RawMessage, error) {
	r, e := shellyClient.Get(strings.TrimRight(base, "/") + "/rpc/" + method)
	if e != nil {
		return nil, fail("shelly_offline")
	}
	defer r.Body.Close()
	if r.StatusCode == 401 {
		return nil, fail("shelly_password")
	}
	d := map[string]json.RawMessage{}
	if r.StatusCode != 200 || json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)).Decode(&d) != nil {
		return nil, fail("shelly_unknown")
	}
	return d, nil
}

// shellyChannels liest alle Kanäle mit Namen und aktueller Leistung, nur lesend.
func shellyChannels(base string) ([]ShellyChannelInfo, error) {
	conf, e := shellyRPC(base, "Shelly.GetConfig")
	if e != nil {
		return nil, e
	}
	stat, e := shellyRPC(base, "Shelly.GetStatus")
	if e != nil {
		return nil, e
	}
	list := []ShellyChannelInfo{}
	for k, raw := range stat {
		if !strings.HasPrefix(k, "switch:") {
			continue
		}
		var s struct {
			ID     int
			Output bool
			Apower *float64
		}
		var c struct{ Name *string }
		if json.Unmarshal(raw, &s) != nil {
			continue
		}
		v := ShellyChannelInfo{ID: s.ID, On: s.Output, W: s.Apower}
		if json.Unmarshal(conf[k], &c) == nil && c.Name != nil {
			v.Name = *c.Name
		}
		list = append(list, v)
	}
	if len(list) == 0 {
		return nil, fail("shelly_no_channel")
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	return list, nil
}
