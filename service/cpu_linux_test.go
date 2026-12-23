package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestCPUInfo(t *testing.T) {
	root := t.TempDir()
	put := func(p, v string) {
		p = filepath.Join(root, p)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if e := os.WriteFile(p, []byte(v+"\n"), 0o644); e != nil {
			t.Fatal(e)
		}
	}
	for i, l := range []string{"0,2", "1,3", "0,2", "1,3"} {
		d := fmt.Sprintf("cpu%d/", i)
		put(d+"topology/core_cpus_list", l)
		put(d+"cpufreq/cpuinfo_max_freq", "4000000")
		put(d+"cpufreq/scaling_cur_freq", fmt.Sprint(1000000*(i+1)))
	}
	put("cpufreq/policy0/x", "1")
	if c, n, m, v := cpuInfo(root); c != 2 || n != 4 || m != 4 || v != 2.5 {
		t.Fatal(c, n, m, v)
	}
	f := Facts{CPU: "1%", Temp: "27C", Power: "1.8W", Cores: 2, Threads: 4, ClockMax: 4, Clock: 2.5}
	m := buildMenu(f, nil, german)[1]
	if m.Lines[0] != "CPU 1%  2C/4T 4.0GHz  27C" || m.Sub[0].Lines[0] != "Last 1%  2 Kerne/4 Threads" || m.Sub[0].Lines[1] != "Takt 2.5 von 4.0 GHz" || m.Sub[0].Lines[2] != "Temperatur 27C  Paket 1.8W" {
		t.Fatal(m)
	}
	if l := buildMenu(Facts{CPU: "100%", Temp: "100C", Cores: 64, Threads: 128, ClockMax: 4}, nil, german)[1].Lines[0]; len(l) > 32 {
		t.Fatal(l)
	}
	if l := buildMenu(Facts{}, nil, german)[1].Lines[0]; l != "CPU --  --C/--T --GHz  --" {
		t.Fatal(l)
	}
}
