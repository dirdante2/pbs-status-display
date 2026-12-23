package main

import (
	"regexp"
	"slices"
	"sort"
	"strings"
)

// Reihenfolge und Sichtbarkeit der Seiten (Config.Order, Config.Hidden). Beide Listen enthalten Seiten-IDs, z. B.
// "speicher" oder "speicher/store:backup". Die Alarmseite ist immer die erste; Alarm- und Fehler-Unterseiten kommen
// und gehen und sind deshalb nicht einstellbar.

var rePage = regexp.MustCompile(`^(uebersicht|speicher|backups|datentraeger|netz)(/[^\x00-\x1f]{1,200})?$`)

const maxPages = 1000

func dynamicPage(id string) bool {
	return strings.HasPrefix(id, "alarme") || strings.HasPrefix(id, "backups/")
}

// sortMenu ordnet nach order; Seiten, die dort fehlen, folgen in ihrer normalen Reihenfolge am Ende.
func sortMenu(menu []Menu, order []string) []Menu {
	rank := map[string]int{}
	for i, id := range order {
		if _, ok := rank[id]; !ok {
			rank[id] = i
		}
	}
	at := func(id string) int {
		if id == "alarme" {
			return -1
		}
		if r, ok := rank[id]; ok && !dynamicPage(id) {
			return r
		}
		return len(order)
	}
	r := slices.Clone(menu)
	sort.SliceStable(r, func(i, j int) bool { return at(r[i].ID) < at(r[j].ID) })
	for i := range r {
		s := slices.Clone(r[i].Sub)
		sort.SliceStable(s, func(i, j int) bool { return at(s[i].ID) < at(s[j].ID) })
		r[i].Sub = s
	}
	return r
}

// arrange liefert die Seiten so, wie das Display sie zeigt: sortiert und ohne die ausgeblendeten.
func arrange(menu []Menu, c Config) []Menu {
	hide := map[string]bool{}
	for _, id := range c.Hidden {
		hide[id] = !dynamicPage(id)
	}
	r := []Menu{}
	for _, m := range sortMenu(menu, c.Order) {
		if hide[m.ID] {
			continue
		}
		m.Sub = slices.DeleteFunc(m.Sub, func(p Page) bool { return hide[p.ID] })
		r = append(r, m)
	}
	return r
}

// mergeLayout übernimmt die im Web gezeigten Seiten (order = alle gezeigten in neuer Reihenfolge, hidden = davon
// ausgeblendete). Seiten, die gerade fehlen (Laufwerk abgezogen, Prüfung läuft noch), behalten Platz und Zustand.
func mergeLayout(c *Config, order, hidden []string) error {
	if len(order) > maxPages || len(hidden) > maxPages {
		return fail("bad_input")
	}
	seen := map[string]bool{}
	next := []string{}
	for _, id := range order {
		if !rePage.MatchString(id) || dynamicPage(id) {
			return fail("bad_input")
		}
		if !seen[id] {
			seen[id] = true
			next = append(next, id)
		}
	}
	for i, id := range c.Order {
		if seen[id] {
			continue
		}
		at := 0
		if i > 0 {
			at = slices.Index(next, c.Order[i-1]) + 1
		}
		next = slices.Insert(next, at, id)
	}
	hide := []string{}
	for _, id := range hidden {
		if seen[id] && !slices.Contains(hide, id) {
			hide = append(hide, id)
		}
	}
	for _, id := range c.Hidden {
		if !seen[id] {
			hide = append(hide, id)
		}
	}
	if len(next) > maxPages {
		next = next[:maxPages]
	}
	if len(hide) > maxPages {
		hide = hide[:maxPages]
	}
	c.Order, c.Hidden = next, hide
	return nil
}
