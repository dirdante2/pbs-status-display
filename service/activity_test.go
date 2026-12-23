package main

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestActivity(t *testing.T) {
	s := Snapshot{}
	tasks(&s, []byte(`[{"worker_type":"syncjob","worker_id":"pbs-mini:zfs-ssd:zfs-nvme:m:s-1"},{"worker_type":"syncjob","worker_id":"-:local:x::s-2"},{"worker_type":"termproxy","worker_id":null},
		{"worker_type":"backup","worker_id":"zfs-nvme:vm/139"},{"worker_type":"garbage_collection","worker_id":"zfs"},{"worker_type":"aptupdate","worker_id":null},{"worker_type":"backup","worker_id":"a:ct/1","endtime":99,"status":"OK"}]`), 50)
	got := append(s.f.Active, raidActivity("md127 : active raid1 sdc2[1] sda2[0]\n      62880768 blocks [2/1] [U_]\n      [=>....]  recovery = 12.6% (7/62) finish=61.5min speed=1K/sec\nmd1 : active raid1 a\n      resync=DELAYED\nmd2 : active raid1 a\n  [>...]  check =  0.4% (1/2) finish=2.0min speed=3K/sec\n")...)
	got = append(got, poolActivity([]Pool{{Name: "tank", Scan: &Scan{"SCRUB", 42.7, 11880}}, {Name: "ruhig"}})...)
	sortActivity(got)
	want := []Activity{{"rebuild", "md127", 12.6, 3690, 0}, {"backup", "vm/139", -1, -1, 0}, {"sync", "pbs-mini", -1, -1, 0}, {"sync", "local", -1, -1, 0}, {"gc", "zfs", -1, -1, 0},
		{"scrub", "tank", 42.7, 11880, 0}, {"raidcheck", "md2", 0.4, 120, 0}, {"other", "aptupdate", -1, -1, 0}}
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

func TestJobs(t *testing.T) {
	now := time.Now()
	s := Snapshot{}
	tasks(&s, []byte(fmt.Sprintf(`[{"worker_type":"verificationjob","worker_id":"zfs-hdd:v-1","starttime":%d},{"worker_type":"syncjob","worker_id":"mini:a","starttime":%d}]`, now.Unix()-215, now.Unix()-9000)), 0)
	sortActivity(s.f.Active)
	if g := jobLine(jobs(append(s.f.Active, Activity{Kind: "scrub", Name: "tank"})), now, german); g != "Sync mini 2h30m +1" {
		t.Error(g)
	}
	s.f.SlowDone = true
	m := buildMenu(s.f, nil, german)[3]
	if m.ID != "backups" || m.Lines[0] != "Jobs aktiv 2  Backups OK 0" || len(m.Sub) != 2 || m.Sub[1].Lines[0] != "Verify zfs-hdd" || !strings.HasPrefix(m.Sub[1].Lines[1], "Laeuft seit 3m3") {
		t.Error(m)
	}
	long := jobLine([]Activity{{Kind: "sync", Name: strings.Repeat("x", 50), Start: now.Unix() - 90000}, {Start: 1}}, now, english)
	if len(long) != 32 || !strings.HasSuffix(long, " 1d01h +1") {
		t.Error(long)
	}
	if g := (Activity{Start: now.Unix() + 5}).runtime(now); g != "0m00s" {
		t.Error(g)
	}
}
