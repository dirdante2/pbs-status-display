package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// hwmonTemps liest RAM-Temperaturen (spd5118/jc42) und Netzwerkkarten (hwmon, dessen Gerät zu einer Schnittstelle gehört).
func hwmonTemps() (ram, nic []Sensor) {
	for _, p := range glob("/sys/class/hwmon/hwmon*") {
		name := read(p + "/name")
		v := num(read(p+"/temp1_input")) / 1000
		if v <= 0 {
			continue
		}
		switch {
		case name == "spd5118" || name == "jc42":
			ram = append(ram, Sensor{fmt.Sprintf("Modul %d", len(ram)+1), v})
		default:
			dev, e := filepath.EvalSymlinks(p + "/device")
			if e != nil {
				continue
			}
			for i := 0; i < 4 && dev != "/"; i++ {
				if ifs, _ := os.ReadDir(dev + "/net"); len(ifs) > 0 {
					nic = append(nic, Sensor{ifs[0].Name(), v})
					break
				}
				dev = filepath.Dir(dev)
			}
		}
	}
	sort.Slice(nic, func(i, j int) bool { return nic[i].Name < nic[j].Name })
	return
}

var shelly = struct {
	sync.Mutex
	v  ShellyValue
	at time.Time
}{}

func shellyLoop() {
	cl := http.Client{Timeout: 3 * time.Second}
	for {
		u := cfg().Shelly
		v := ShellyValue{}
		if u != "" {
			if r, e := cl.Get(strings.TrimRight(u, "/") + "/rpc/Switch.GetStatus?id=0"); e == nil {
				var d struct {
					Apower, Voltage *float64
					Aenergy         struct{ Total float64 }
				}
				if json.NewDecoder(r.Body).Decode(&d) == nil && d.Apower != nil {
					v = ShellyValue{W: *d.Apower, Wh: d.Aenergy.Total, OK: true}
					if d.Voltage != nil {
						v.V = *d.Voltage
					}
				}
				r.Body.Close()
			}
		}
		shelly.Lock()
		shelly.v, shelly.at = v, time.Now()
		shelly.Unlock()
		pause(5 * time.Second)
	}
}

// currentShelly: letzter Wert, nil wenn nicht konfiguriert; OK=false wenn nicht erreichbar.
func currentShelly() *ShellyValue {
	if cfg().Shelly == "" {
		return nil
	}
	shelly.Lock()
	defer shelly.Unlock()
	v := shelly.v
	if time.Since(shelly.at) > idleEvery+30*time.Second {
		v.OK = false
	}
	return &v
}
