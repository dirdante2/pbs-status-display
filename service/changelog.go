package main

import "strings"

// Change ist ein Stichpunkt der Änderungsliste. Kind: new, changed, fixed oder "" (ohne Kennung).
type Change struct{ Kind, Text string }

// Changes sind die Änderungen einer Version. Version "" = seit der letzten Version, noch nicht veröffentlicht.
type Changes struct {
	Version string
	Date    string // YYYY-MM-DD oder Zeitstempel von GitHub, "" = unbekannt
	Items   []Change
}

const unreleased = "Unveröffentlicht"

var changeKinds = []struct{ word, kind string }{{"neu: ", "new"}, {"geändert: ", "changed"}, {"behoben: ", "fixed"}}

// parseChanges liest die Stichpunkte „- neu: …“, nach Art geordnet; alles andere wird übergangen.
func parseChanges(text string) []Change {
	by := map[string][]Change{}
	for _, l := range strings.Split(text, "\n") {
		s, ok := strings.CutPrefix(strings.TrimSpace(l), "- ")
		if !ok {
			continue
		}
		c := Change{Text: s}
		for _, k := range changeKinds {
			if rest, ok := strings.CutPrefix(s, k.word); ok {
				c = Change{k.kind, rest}
			}
		}
		by[c.Kind] = append(by[c.Kind], c)
	}
	r := []Change{}
	for _, k := range changeKinds {
		r = append(r, by[k.kind]...)
	}
	return append(r, by[""]...)
}

// parseChangelog zerlegt CHANGELOG.md („## X.Y.Z – Datum“) in Versionen, neueste zuerst. Leere Abschnitte fallen weg.
func parseChangelog(text string) []Changes {
	r := []Changes{}
	for _, part := range strings.Split("\n"+text, "\n## ")[1:] {
		head, body, _ := strings.Cut(part, "\n")
		c := Changes{Items: parseChanges(body)}
		if head = strings.TrimSpace(head); head != unreleased {
			c.Version, c.Date, _ = strings.Cut(head, " – ")
		}
		if len(c.Items) > 0 {
			r = append(r, c)
		}
	}
	return r
}
