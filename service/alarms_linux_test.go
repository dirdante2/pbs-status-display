package main

import (
	"testing"
	"time"
)

func TestCovered(t *testing.T) {
	names := func(s Snapshot) (r string) {
		for _, a := range s.Alarms {
			r += a.text(german) + "|"
		}
		return r
	}
	slow := func(data int64, alarms ...Alarm) Snapshot {
		s := Snapshot{Alarms: alarms}
		s.f.SlowDone = true
		s.f.Pools = []Pool{{Name: "tank", Health: "DEGRADED", Errors: &PoolErrors{Read: 3, Data: data}}}
		return combine(Snapshot{}, s)
	}
	disk, store, perr := Alarm{"disk_missing", "ata-X"}, Alarm{"store_missing", "main"}, Alarm{"pool_error", "tank"}
	degraded, dead, full := Alarm{"pool_state", "tank DEGRADED"}, Alarm{"pool_state", "tank SUSPENDED"}, Alarm{"pool_full", "tank"}
	job, other := Alarm{"backup", "main:vm/1 01.02 03:04:05"}, Alarm{"backup", "main2:vm/1 01.02 03:04:05"}
	for _, x := range []struct {
		s    Snapshot
		want string
	}{
		{slow(0, disk, store, dead, perr, full, job, Alarm{"verify", "main 01.02 03:04:05"}, other), "Backup main2:vm/1 01.02 03:04:05|Disk fehlt ata-X|Store fehlt main|ZFS Zustand tank SUSPENDED|"},
		{slow(0, disk, degraded, perr, full), "Disk fehlt ata-X|ZFS Zustand tank DEGRADED|ZFS voll tank|"},
		{slow(1, degraded, perr), "ZFS Fehler tank|ZFS Zustand tank DEGRADED|"},
		{slow(0, perr, full, job), "Backup main:vm/1 01.02 03:04:05|ZFS Fehler tank|ZFS voll tank|"},
	} {
		if got := names(x.s); got != x.want {
			t.Fatalf("%s statt %s", got, x.want)
		}
	}
	// verdeckt ist nicht behoben
	st, now := &hookState{started: true}, time.Now()
	st.observe(slow(0, perr), Config{TaskHours: 24}, "", now)
	for i := 1; i < 5; i++ {
		evs, _ := st.observe(slow(0, degraded, perr), Config{TaskHours: 24}, "", now.Add(time.Duration(i)*time.Hour))
		if i > 1 && len(evs) != 0 {
			t.Fatal(kinds(evs))
		}
	}
}
