// Package firmware bettet die Controller-Programme in den Dienst ein (Einrichtung über die Webseite).
package firmware

import (
	_ "embed"
	"regexp"
)

//go:embed main.py
var Main []byte

//go:embed ui.py
var UI []byte

//go:embed hardware-test/geraetetest.py
var Test []byte

// Version ist die Firmware-Version aus main.py, unabhängig von der Version des Dienstes.
var Version = func() string {
	m := regexp.MustCompile(`(?m)^VERSION = "([0-9.]+)"`).FindSubmatch(Main)
	if m == nil {
		panic("VERSION fehlt in main.py")
	}
	return string(m[1])
}()
