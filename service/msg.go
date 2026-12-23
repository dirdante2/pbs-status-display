package main

import "errors"

// Msg ist eine Meldung für die Webseite: Der Dienst liefert nur den Code, den Satz dazu bildet der Browser in der
// gewählten Sprache (web/i18n/*.json, Schlüssel "msg.<Code>"). Arg ist sprachneutral (Name, Pfad, Systemmeldung).
type Msg struct {
	Code string
	Arg  string `json:",omitempty"`
}

func (m Msg) Error() string {
	if m.Arg == "" {
		return m.Code
	}
	return m.Code + ": " + m.Arg
}

func msg(code string, arg ...string) Msg {
	m := Msg{Code: code}
	if len(arg) > 0 {
		m.Arg = arg[0]
	}
	return m
}

// fail ist msg als Fehler.
func fail(code string, arg ...string) error { return msg(code, arg...) }

// asMsg macht aus jedem Fehler eine Meldung; Unerwartetes zeigt die Webseite als technische Einzelheit.
func asMsg(e error) Msg {
	var m Msg
	if errors.As(e, &m) {
		return m
	}
	return msg("internal", e.Error())
}
