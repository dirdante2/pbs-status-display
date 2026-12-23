package main

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Activity ist ein gerade laufender Vorgang: PBS-Aufgabe, ZFS-Scan oder Arbeit am Software-RAID.
type Activity struct {
	Kind, Name string  // Kind siehe activityText; "other": Name ist die Aufgabenart von PBS
	Pct        float64 // <0 = unbekannt
	Rest       int64   // Restzeit in Sekunden, <0 = unbekannt
	Start      int64   // Beginn (Unixzeit), nur bei PBS-Aufgaben, sonst 0
}

// Arten in Reihenfolge der Wichtigkeit, der Text ist der fürs Display.
var activityText = []struct{ Kind, Text string }{
	{"rebuild", "Rebuild"}, {"resilver", "Resilver"}, {"backup", "Backup"}, {"restore", "Restore"}, {"sync", "Sync"}, {"verify", "Verify"},
	{"gc", "Aufraeumen"}, {"prune", "Prune"}, {"tape", "Band"}, {"scrub", "Scrub"}, {"raidcheck", "RAID-Check"}, {"other", ""},
}

func (a Activity) label(lang string) string {
	text := ""
	if i := activityRank(a.Kind); i >= 0 {
		text = tr(lang, activityText[i].Text)
	}
	return strings.TrimSpace(text + " " + a.Name)
}

// runtime ist die bisherige Laufzeit, kurz fürs Display.
func (a Activity) runtime(now time.Time) string {
	s := max(0, now.Unix()-a.Start)
	switch {
	case s < 3600:
		return fmt.Sprintf("%dm%02ds", s/60, s%60)
	case s < 86400:
		return fmt.Sprintf("%dh%02dm", s/3600, s/60%60)
	}
	return fmt.Sprintf("%dd%02dh", s/86400, s/3600%24)
}

// jobs sind die laufenden PBS-Aufgaben; ZFS-Scans und RAID-Arbeiten gehören nicht dazu.
func jobs(list []Activity) (r []Activity) {
	for _, a := range list {
		if a.Start > 0 {
			r = append(r, a)
		}
	}
	return r
}

// jobLine nennt den ersten Job mit Laufzeit und die Zahl der übrigen; gekürzt wird nur der Name.
func jobLine(list []Activity, now time.Time, lang string) string {
	if len(list) == 0 {
		return ""
	}
	end := " " + list[0].runtime(now)
	if len(list) > 1 {
		end += fmt.Sprintf(" +%d", len(list)-1)
	}
	name := ascii(list[0].label(lang))
	return name[:min(len(name), 32-len(end))] + end
}

func activityRank(kind string) int {
	return slices.IndexFunc(activityText, func(a struct{ Kind, Text string }) bool { return a.Kind == kind })
}

func sortActivity(a []Activity) {
	slices.SortStableFunc(a, func(x, y Activity) int { return activityRank(x.Kind) - activityRank(y.Kind) })
}

// taskActivity deutet eine laufende PBS-Aufgabe. Offene Konsolen sind keine Arbeit des Servers.
func taskActivity(kind, id string) (Activity, bool) {
	a := Activity{Kind: "other", Name: kind, Pct: -1, Rest: -1}
	part := strings.Split(id, ":")
	first := part[0]
	if (first == "" || first == "-") && len(part) > 1 {
		first = part[1] // lokaler Sync: keine Gegenstelle, dafür der Datastore
	}
	switch {
	case kind == "termproxy" || kind == "vncshell" || kind == "":
		return a, false
	case kind == "backup":
		a.Kind, a.Name = "backup", part[len(part)-1] // "store:vm/101"
	case kind == "reader":
		a.Kind, a.Name = "restore", part[len(part)-1]
	case strings.HasPrefix(kind, "verif"):
		a.Kind, a.Name = "verify", first
	case strings.HasPrefix(kind, "sync"):
		a.Kind, a.Name = "sync", first
	case kind == "garbage_collection":
		a.Kind, a.Name = "gc", first
	case strings.HasPrefix(kind, "prune"):
		a.Kind, a.Name = "prune", first
	case strings.HasPrefix(kind, "tape"):
		a.Kind, a.Name = "tape", first
	}
	return a, true
}

func poolActivity(pools []Pool) (r []Activity) {
	for _, p := range pools {
		if p.Scan == nil {
			continue
		}
		kind := "scrub"
		if p.Scan.Name == "RESILVER" {
			kind = "resilver"
		}
		r = append(r, Activity{Kind: kind, Name: p.Name, Pct: p.Scan.Pct, Rest: p.Scan.Rest})
	}
	return r
}

var reRaid = regexp.MustCompile(`(recovery|resync|reshape|check|repair)\s*=\s*([\d.]+)%(?:.*finish=([\d.]+)min)?`)

// raidActivity liest /proc/mdstat: laufender Wiederaufbau oder Prüflauf je Array. Wartende zählen nicht.
func raidActivity(mdstat string) (r []Activity) {
	name := ""
	for _, l := range strings.Split(mdstat, "\n") {
		if n, _, ok := strings.Cut(l, " : "); ok && strings.HasPrefix(n, "md") {
			name = n
		}
		m := reRaid.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		a := Activity{Kind: "rebuild", Name: name, Rest: -1}
		if m[1] == "check" || m[1] == "repair" {
			a.Kind = "raidcheck"
		}
		a.Pct, _ = strconv.ParseFloat(m[2], 64)
		if min, e := strconv.ParseFloat(m[3], 64); e == nil {
			a.Rest = int64(min * 60)
		}
		r = append(r, a)
	}
	return r
}

// activityLines fasst die Vorgänge für höchstens max Displayzeilen zusammen, gleiche Arten ohne Fortschritt in einer.
func activityLines(list []Activity, max int, lang string) []string {
	type line struct {
		text  string
		count int
	}
	var all []line
	for _, k := range activityText {
		var names []string
		for _, a := range list {
			if a.Kind != k.Kind {
				continue
			}
			if a.Pct < 0 {
				names = append(names, a.Name)
				continue
			}
			s := strings.TrimSpace(tr(lang, k.Text)+" "+a.Name) + fmt.Sprintf(" %.0f%%", a.Pct)
			if a.Rest >= 0 {
				if long := trf(lang, "%s noch %dh%02dm", s, a.Rest/3600, a.Rest/60%60); len(long) <= 32 {
					s = long
				}
			}
			all = append(all, line{s, 1})
		}
		if len(names) == 0 {
			continue
		}
		s := strings.TrimSpace(tr(lang, k.Text) + " " + strings.Join(names, ", "))
		if len(s) > 32 && len(names) > 1 {
			s = strings.TrimSpace(tr(lang, k.Text) + " " + fmt.Sprintf("%s +%d", names[0], len(names)-1))
		}
		all = append(all, line{s, len(names)})
	}
	var r []string
	for i, l := range all {
		if i == max-1 && len(all) > max {
			rest := 0
			for _, x := range all[i:] {
				rest += x.count
			}
			return append(r, trf(lang, "+%d weitere aktiv", rest))
		}
		r = append(r, l.text)
	}
	return r
}
