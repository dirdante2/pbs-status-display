package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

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
		s.alarm(msg)
		failed = append(failed, msg)
	}
	s.f.Tasks = &TaskSum{running, done, fail, failed}
}
