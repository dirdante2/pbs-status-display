package main

import (
	"reflect"
	"testing"
)

func TestActivity(t *testing.T) {
	s := Snapshot{}
	tasks(&s, []byte(`[{"worker_type":"syncjob","worker_id":"pbs-mini:zfs-ssd:zfs-nvme:m:s-1"},{"worker_type":"syncjob","worker_id":"-:local:x::s-2"},{"worker_type":"termproxy","worker_id":null},
		{"worker_type":"backup","worker_id":"zfs-nvme:vm/139"},{"worker_type":"garbage_collection","worker_id":"zfs"},{"worker_type":"aptupdate","worker_id":null},{"worker_type":"backup","worker_id":"a:ct/1","endtime":99,"status":"OK"}]`), 50)
	got := append(s.f.Active, raidActivity("md127 : active raid1 sdc2[1] sda2[0]\n      62880768 blocks [2/1] [U_]\n      [=>....]  recovery = 12.6% (7/62) finish=61.5min speed=1K/sec\nmd1 : active raid1 a\n      resync=DELAYED\nmd2 : active raid1 a\n  [>...]  check =  0.4% (1/2) finish=2.0min speed=3K/sec\n")...)
	got = append(got, poolActivity([]Pool{{Name: "tank", Scan: &Scan{"SCRUB", 42.7, 11880}}, {Name: "ruhig"}})...)
	sortActivity(got)
	want := []Activity{{"rebuild", "md127", 12.6, 3690}, {"backup", "vm/139", -1, -1}, {"sync", "pbs-mini", -1, -1}, {"sync", "local", -1, -1}, {"gc", "zfs", -1, -1},
		{"scrub", "tank", 42.7, 11880}, {"raidcheck", "md2", 0.4, 120}, {"other", "aptupdate", -1, -1}}
	if !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
	for _, c := range []struct {
		n, max int
		want   []string
	}{{8, 2, []string{"Rebuild md127 13% noch 1h01m", "+7 weitere aktiv"}}, {8, 1, []string{"+8 weitere aktiv"}}, {4, 3, []string{"Rebuild md127 13% noch 1h01m", "Backup vm/139", "Sync pbs-mini, local"}}} {
		if g := activityLines(got[:c.n], c.max, german); !reflect.DeepEqual(g, c.want) {
			t.Error(c, g)
		}
	}
	if m := buildMenu(Facts{SlowDone: true, Active: got[1:2]}, nil, german)[0]; !reflect.DeepEqual(m.Lines, []string{"OK, gerade aktiv:", "Backup vm/139", ""}) {
		t.Error(m)
	}
	if m := buildMenu(Facts{SlowDone: true, Active: got[1:2]}, []Alarm{{Code: "ram_full"}}, english)[0]; m.Lines[2] != "Backup vm/139" {
		t.Error(m)
	}
}
