package main

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// Schedule ist der Zeitplan eines Webhooks, in der Ortszeit des Servers.
type Schedule struct {
	Kind string // week oder month
	Days []int  // week: 1 = Montag bis 7 = Sonntag; month: 1 bis 31, in kürzeren Monaten zählt der letzte Tag
	Time string // 15:04
}

func (p *Schedule) clone() *Schedule {
	if p == nil {
		return nil
	}
	q := *p
	q.Days = slices.Clone(p.Days)
	return &q
}

func (p *Schedule) valid() bool {
	if p == nil || len(p.Days) == 0 {
		return false
	}
	last, ok := map[string]int{"week": 7, "month": 31}[p.Kind]
	t, e := time.Parse("15:04", p.Time)
	return ok && e == nil && t.Format("15:04") == p.Time && !slices.ContainsFunc(p.Days, func(d int) bool { return d < 1 || d > last })
}

func (p *Schedule) key() string { return fmt.Sprint(p.Kind, p.Days, p.Time) }

func (p *Schedule) on(day time.Time) bool {
	if p.Kind == "week" {
		return slices.Contains(p.Days, (int(day.Weekday())+6)%7+1)
	}
	n := day.Day()
	isLast := day.AddDate(0, 0, 1).Day() == 1
	return slices.ContainsFunc(p.Days, func(d int) bool { return d == n || isLast && d > n })
}

// near sucht ab heute in Richtung step den ersten Termin: -1 = letzter bis jetzt, 1 = nächster nach jetzt.
func (p *Schedule) near(now time.Time, step int) time.Time {
	t, _ := time.Parse("15:04", p.Time)
	for i := 0; i <= 62; i++ {
		at := time.Date(now.Year(), now.Month(), now.Day()+i*step, t.Hour(), t.Minute(), 0, 0, now.Location())
		noon := time.Date(now.Year(), now.Month(), now.Day()+i*step, 12, 0, 0, 0, now.Location())
		if p.on(noon) && at.After(now) == (step > 0) {
			return at
		}
	}
	return time.Time{}
}

// due meldet einen fälligen Termin genau einmal. War der Server zu der Zeit aus, wird nach dem Start nachgeholt,
// auch nach mehreren verpassten Terminen nur einmal. Ein neuer oder geänderter Zeitplan beginnt ab jetzt.
func (st *hookState) due(h Webhook, now time.Time) (due, changed bool) {
	if !slices.Contains(h.Events, evSchedule) || !h.Schedule.valid() {
		changed = st.Plan != ""
		st.Plan, st.PlanAt = "", 0
		return false, changed
	}
	if k := h.Schedule.key(); st.Plan != k {
		st.Plan, st.PlanAt = k, now.Unix()
		return false, true
	}
	if last := h.Schedule.near(now, -1); !last.IsZero() && last.Unix() > st.PlanAt {
		st.PlanAt = last.Unix()
		return true, true
	}
	return false, false
}

func scheduleEvent(s Snapshot, lang string, now time.Time) Event {
	ev := Event{Type: evSchedule, Title: say(lang, "hook.schedule"), Message: say(lang, "hook.schedule.ok"), Urgency: "info", Time: now}
	if len(s.Alarms) > 0 {
		list := []string{}
		for _, a := range s.Alarms {
			list = append(list, "- "+a.sentence(lang))
		}
		ev.Urgency = "warning"
		ev.Message = say(lang, "hook.schedule.alarms", "n", fmt.Sprint(len(list))) + "\n" + strings.Join(list, "\n")
	}
	return ev
}
