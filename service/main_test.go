package main

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestTasks(t *testing.T) {
	var s Snapshot
	tasks(&s, []byte(`[{"worker-type":"backup"},{"worker_type":"backup","endtime":90,"status":"OK"},{"worker-type":"backup","endtime":20,"status":"ERR"},{"worker-type":"verificationjob","worker-id":"xyz","endtime":95,"status":"ERR"},{"worker-type":"backup","worker-id":"vm","endtime":88,"status":"ERR"}]`), 50)
	if len(s.Alarms) != 2 || s.f.Tasks.Running != 1 || s.f.Tasks.Done != 1 || len(s.f.Tasks.Failed) != 2 {
		t.Fatal(s)
	}
}
func TestTaskAck(t *testing.T) {
	row := []byte(`[{"worker-type":"backup","worker-id":"ack","endtime":95,"status":"ERR"}]`)
	var s Snapshot
	tasks(&s, row, 50)
	if len(s.Alarms) != 1 {
		t.Fatal(s.Alarms)
	}
	notePanel(Panel{Pending: []string{s.Alarms[0].text(german)}})
	notePanel(Panel{Pending: []string{}})
	s = Snapshot{}
	tasks(&s, row, 50)
	if len(s.Alarms) != 0 || len(s.f.Tasks.Failed) != 1 {
		t.Fatal("quittiert", s.Alarms)
	}
}
func TestWire(t *testing.T) {
	c := Config{IdleSeconds: 60, AlarmSeconds: 60, OfflineSeconds: 20}
	b, e := pack([]Menu{{Page: pg("x", "Äabcdefghijklmnopqrstuvwxyz0123456789", "x"), Sub: []Page{pg("y", "S", "1")}}}, nil, false, "", c)
	if e != nil || string(b) != "[[[\"?abcdefghijklmnopqrstuvwxyz01234\",\"x\",\"\",\"\",[[\"S\",\"1\",\"\",\"\"]]]],[],60,60,20,0,\"de\",\"\"]\n" {
		t.Fatal(string(b), e)
	}
	var pnl Panel
	if json.Unmarshal([]byte(`{"display":true,"blink":true,"pending":["ZFS"],"page":-1,"sub":-1}`), &pnl) != nil || !pnl.Display || !pnl.Blink || pnl.Page != -1 || len(pnl.Pending) != 1 {
		t.Fatal(pnl)
	}
}
func TestCheckConfig(t *testing.T) {
	old := Config{Device: "virtuell", Listen: "0.0.0.0:8787", RootFullPercent: 90, PoolFullPercent: 90, RAMPercent: 95, RAMTempC: 70, NICTempC: 80, IdleSeconds: 60, AlarmSeconds: 60, OfflineSeconds: 20, FullPercent: 90, CPUAlarmC: 90, DiskAlarmC: 55, TaskHours: 24}
	if e := checkConfig(old, old); e != nil {
		t.Fatal(e)
	}
	for _, mod := range []func(*Config){
		func(c *Config) { c.Listen = "0.0.0.0:80" },
		func(c *Config) { c.Device = "/etc/passwd" },
		func(c *Config) { c.Device = "/dev/serial/by-id/../../etc/x" },
		func(c *Config) { c.Pools = []string{"a b"} },
		func(c *Config) { c.Disks = []string{"/tmp/x"} },
		func(c *Config) { c.IdleSeconds = 0 },
		func(c *Config) { c.ShellyChannel = -1 },
		func(c *Config) { c.ShellyChannel = 16 },
	} {
		c := old
		mod(&c)
		if checkConfig(c, old) == nil {
			t.Fatal(c)
		}
	}
	c := old
	c.Device = "/dev/serial/by-id/usb-MicroPython_Board-if00"
	if checkConfig(c, old) != nil {
		t.Fatal("by-id")
	}
}

func TestCatalog(t *testing.T) {
	ct := reflect.TypeOf(Config{})
	used := map[string]bool{moreCode: true}
	for _, d := range catalog {
		if d.Field != "" {
			if f, ok := ct.FieldByName(d.Field); !ok || f.Type.Kind() != reflect.Int {
				t.Fatal(d.Field)
			}
		}
		for _, c := range d.Codes {
			if alarmText[c] == "" {
				t.Fatal(c)
			}
			used[c] = true
		}
	}
	for c := range alarmText {
		if !used[c] {
			t.Fatal("ohne Alarmart:", c)
		}
	}
	pt := reflect.TypeOf(ConfigPatch{})
	for i := 0; i < pt.NumField(); i++ {
		if f, ok := ct.FieldByName(pt.Field(i).Name); !ok || pt.Field(i).Type != reflect.TypeOf((*pick)(nil)) && f.Type != pt.Field(i).Type.Elem() {
			t.Fatal(pt.Field(i).Name)
		}
	}
}
