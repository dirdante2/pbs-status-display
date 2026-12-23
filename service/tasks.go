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
// omitted = Fehler, die nicht mehr aufs Display passten; der Sammeleintrag „Weitere Alarme“ quittiert sie mit.
var taskAck = struct {
	sync.Mutex
	shown, done map[string]bool
	omitted     []Alarm
	more        bool
}{shown: map[string]bool{}, done: map[string]bool{}}

func taskAlarm(a string) bool {
	return strings.HasPrefix(a, "Backup ") || strings.HasPrefix(a, "Verify ")
}

func noteOmitted(a []Alarm) {
	taskAck.Lock()
	taskAck.omitted = a
	taskAck.Unlock()
}

// notePanel wertet die Antwort des Displays aus (virtuell und USB).
func notePanel(p Panel) {
	pending, more := map[string]bool{}, false
	for _, a := range p.Pending {
		pending[a] = true
		if x, ok := parseAlarm(a); ok && x.Code == moreCode {
			more = true
		}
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
	if taskAck.more && !more {
		for _, a := range taskAck.omitted {
			if a.task() {
				taskAck.done[ascii(a.text(german))] = true
			}
		}
	}
	taskAck.more = more
}

func taskAcked(a string) bool {
	taskAck.Lock()
	defer taskAck.Unlock()
	return taskAck.done[ascii(a)]
}

func tasks(s *Snapshot, b []byte, cut int64) {
	var rows []map[string]interface{}
	if json.Unmarshal(b, &rows) != nil {
		s.note("tasks_format")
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
		end, _ := row["endtime"].(float64)
		if end == 0 {
			if a, ok := taskActivity(kind, get("worker-id")); ok {
				start, _ := row["starttime"].(float64)
				a.Start = int64(start)
				s.f.Active = append(s.f.Active, a)
			}
		}
		backup := kind == "backup"
		if !backup && !strings.HasPrefix(kind, "verif") {
			continue
		}
		if end == 0 {
			if backup {
				running++
			}
			continue
		}
		if a, ok := taskActivity(kind, get("worker-id")); ok && get("status") == "OK" && get("upid") != "" {
			start, _ := row["starttime"].(float64)
			s.f.Jobs = append(s.f.Jobs, FinishedJob{get("upid"), a.Kind, a.Name, int64(start), int64(end)})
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
		a := Alarm{"verify", get("worker-id") + " " + time.Unix(int64(end), 0).Format("02.01 15:04:05")}
		if backup {
			a.Code = "backup"
		}
		if !taskAcked(a.text(german)) {
			s.alarm(a.Code, a.Arg)
		}
		failed = append(failed, a.text(german))
	}
	s.f.Tasks = &TaskSum{running, done, fail, failed}
}
