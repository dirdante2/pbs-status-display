package main

import (
	"encoding/json"
	"fmt"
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

// scanText: nur ein laufender Scrub/Resilver mit % und Restzeit, sonst leer.
func scanText(s scanStats, now time.Time) string {
	if s.State != "SCANNING" {
		return ""
	}
	name := map[string]string{"SCRUB": "SCRUB", "RESILVER": "RESILVER", "ERRORSCRUB": "FEHLER-SCRUB"}[s.Function]
	if name == "" {
		name = s.Function
	}
	total := s.ToExamine - s.Skipped
	if total <= 0 {
		return name + " laeuft"
	}
	t := name + fmt.Sprintf(" %.1f%%", 100*float64(s.Issued)/float64(total))
	el := now.Unix() - s.PassStart - s.ScrubSpentPaused
	if el > 0 && s.IssuedBytesPerScan > 0 {
		rest := time.Duration(float64(total-s.Issued)/(float64(s.IssuedBytesPerScan)/float64(el))) * time.Second
		t += fmt.Sprintf(" noch %dh%02dm", int(rest.Hours()), int(rest.Minutes())%60)
	}
	return t
}

type poolState struct {
	Scan, Errors string
	Bad          bool // Lese-, Schreib-, Prüfsummen- oder Datenfehler > 0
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
			st.Scan = scanText(scanStats{x.Function, x.State, x.StartTime, x.EndTime, x.ToExamine, x.Skipped, x.Issued, x.IssuedBytesPerScan, x.PassStart, x.ScrubSpentPaused, x.Errors}, time.Now())
		}
		if v, ok := p.Vdevs[name]; ok {
			st.Errors = fmt.Sprintf("Fehler Lese %d Schr %d Pruef %d", v.Read, v.Write, v.Sum)
			st.Bad = v.Read+v.Write+v.Sum+p.ErrorCount > 0
			if p.ErrorCount > 0 {
				st.Errors = fmt.Sprintf("Fehler L%d S%d P%d Daten %d", v.Read, v.Write, v.Sum, p.ErrorCount)
			}
		}
		r[name] = st
	}
	return r, nil
}
