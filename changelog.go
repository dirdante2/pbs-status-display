// Package pbsdisplay bettet die Änderungsliste ein; die Update-Seite zeigt daraus die Änderungen der laufenden Version.
package pbsdisplay

import _ "embed"

//go:embed CHANGELOG.md
var Changelog string
