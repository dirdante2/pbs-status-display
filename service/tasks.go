package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"
)

// taskAck merkt sich quittierte Backup-/Verify-Fehler, nur im Speicher (nach Neustart wieder sichtbar).
// shown = Task-Alarme, die das Display als offen gemeldet hat; verschwinden sie aus Pending, gelten sie als quittiert.
var taskAck = struct {
	sync.Mutex
	shown, done map[string]bool
}{shown: map[string]bool{}, done: map[string]bool{}}

func taskAlarm(a string) bool {
	return strings.HasPrefix(a, "Backup ") || strings.HasPrefix(a, "Verify ")
}

// notePanel wertet die Antwort des Displays aus (virtuell und USB).
func notePanel(p Panel) {
	pending := map[string]bool{}
	for _, a := range p.Pending {
		pending[a] = true
	}
	taskAck.Lock()
	defer taskAck.Unlock()
	for a := range taskAck.shown {
		if !pending[a] {
			taskAck.done[a] = true
			delete(taskAck.shown, a)
		}
	}
	for a := range pending {
		if taskAlarm(a) {
			taskAck.shown[a] = true
		}
	}
}

func taskAcked(a string) bool {
	taskAck.Lock()
	defer taskAck.Unlock()
	return taskAck.done[ascii(a)]
}

func tasks(s *Snapshot, b []byte, cut int64) {
	var rows []map[string]interface{}
	if json.Unmarshal(b, &rows) != nil {
		s.note("Task-Format unbekannt")
		return
	}
	running, done, fail := 0, 0, 0
	failed := []string{}
	for _, row := range rows {
		get := func(k string) string {
			v := row[k]
			if v == nil {
				v = row[strings.ReplaceAll(k, "-", "_")]
			}
			if v == nil {
				return ""
			}
			return fmt.Sprint(v)
		}
		kind := get("worker-type")
		backup := kind == "backup"
		if !backup && !strings.HasPrefix(kind, "verif") {
			continue
		}
		end, _ := row["endtime"].(float64)
		if end == 0 {
			if backup {
				running++
			}
			continue
		}
		if int64(end) < cut {
			continue
		}
		if get("status") == "OK" {
			if backup {
				done++
			}
			continue
		}
		fail++
		label := "Verify "
		if backup {
			label = "Backup "
		}
		msg := label + get("worker-id") + " " + time.Unix(int64(end), 0).Format("02.01 15:04:05")
		if !taskAcked(msg) {
			s.alarm(msg)
		}
		failed = append(failed, msg)
	}
	s.f.Tasks = &TaskSum{running, done, fail, failed}
}
