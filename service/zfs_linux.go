package main

import (
	"encoding/json"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Lese-/Schreibrate je Pool aus `zpool iostat -Hpy 4 1` (Messfenster 4 s), läuft dauerhaft im Hintergrund.
var poolIO = struct {
	sync.Mutex
	rate map[string][2]float64
	at   time.Time
}{rate: map[string][2]float64{}}

func iostatLoop() {
	for {
		b, e := run("zpool", "iostat", "-Hpy", "4", "1")
		r := map[string][2]float64{}
		if e == nil {
			for _, line := range strings.Split(string(b), "\n") {
				f := strings.Fields(line)
				if len(f) >= 7 {
					rb, _ := strconv.ParseFloat(f[5], 64)
					wb, _ := strconv.ParseFloat(f[6], 64)
					r[f[0]] = [2]float64{rb, wb}
				}
			}
		}
		poolIO.Lock()
		poolIO.rate, poolIO.at = r, time.Now()
		poolIO.Unlock()
		if e != nil {
			time.Sleep(10 * time.Second)
		} else if !active() {
			pause(0)
		}
	}
}

// currentIO liefert die letzte Messung, wenn sie frisch ist.
func currentIO() map[string][2]float64 {
	poolIO.Lock()
	defer poolIO.Unlock()
	if time.Since(poolIO.at) > idleEvery+30*time.Second {
		return nil
	}
	return poolIO.rate
}

type scanStats struct {
	Function, State                        string
	StartTime, EndTime, ToExamine, Skipped int64
	Issued, IssuedBytesPerScan, PassStart  int64
	ScrubSpentPaused, Errors               int64
}

// scan: nur ein laufender Scrub/Resilver mit % und Restzeit, sonst nil.
func scan(s scanStats, now time.Time) *Scan {
	if s.State != "SCANNING" {
		return nil
	}
	r := &Scan{Name: s.Function, Pct: -1, Rest: -1}
	total := s.ToExamine - s.Skipped
	if total <= 0 {
		return r
	}
	r.Pct = 100 * float64(s.Issued) / float64(total)
	if el := now.Unix() - s.PassStart - s.ScrubSpentPaused; el > 0 && s.IssuedBytesPerScan > 0 {
		r.Rest = int64(float64(total-s.Issued) / (float64(s.IssuedBytesPerScan) / float64(el)))
	}
	return r
}

type poolState struct {
	Scan   *Scan
	Errors *PoolErrors
	Bad    bool // Lese-, Schreib-, Prüfsummen- oder Datenfehler > 0
}

// poolScans liest `zpool status -jp --json-int`: laufender Scan und aktuelle Fehlerzähler.
func poolScans() (map[string]poolState, error) {
	b, e := run("zpool", "status", "-jp", "--json-int")
	if e != nil {
		return nil, e
	}
	var d struct {
		Pools map[string]struct {
			Scan *struct {
				Function, State    string
				StartTime          int64 `json:"start_time"`
				EndTime            int64 `json:"end_time"`
				ToExamine          int64 `json:"to_examine"`
				Skipped            int64
				Issued             int64
				IssuedBytesPerScan int64 `json:"issued_bytes_per_scan"`
				PassStart          int64 `json:"pass_start"`
				ScrubSpentPaused   int64 `json:"scrub_spent_paused"`
				Errors             int64
			} `json:"scan_stats"`
			Vdevs map[string]struct {
				Read  int64 `json:"read_errors"`
				Write int64 `json:"write_errors"`
				Sum   int64 `json:"checksum_errors"`
			}
			ErrorCount int64 `json:"error_count"`
		}
	}
	if e = json.Unmarshal(b, &d); e != nil {
		return nil, e
	}
	r := map[string]poolState{}
	for name, p := range d.Pools {
		st := poolState{}
		if x := p.Scan; x != nil {
			st.Scan = scan(scanStats{x.Function, x.State, x.StartTime, x.EndTime, x.ToExamine, x.Skipped, x.Issued, x.IssuedBytesPerScan, x.PassStart, x.ScrubSpentPaused, x.Errors}, time.Now())
		}
		if v, ok := p.Vdevs[name]; ok {
			st.Errors = &PoolErrors{v.Read, v.Write, v.Sum, p.ErrorCount}
			st.Bad = v.Read+v.Write+v.Sum+p.ErrorCount > 0
		}
		r[name] = st
	}
	return r, nil
}
