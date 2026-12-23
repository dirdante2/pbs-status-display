package main

import "testing"

func TestRAMLine(t *testing.T) {
	const g = 1 << 30
	for _, c := range []struct {
		f          Facts
		temp, want string
	}{
		{Facts{RAM: "5%", RAMTotal: 15.2 * g, ARCSize: 22 << 20}, "--", "RAM 5% von 15G  ARC 22M"},
		{Facts{RAM: "38%", RAMTotal: 125.8 * g, ARCSize: 11.6 * g}, "35C", "RAM 38% von 126G  35C  ARC 11.6G"},
		{Facts{}, "--", "RAM -- von --  ARC --"},
	} {
		if s := ramLine(c.f, c.temp, german); s != c.want || len(s) > 32 {
			t.Errorf("%q (%d)", s, len(s))
		}
	}
}
