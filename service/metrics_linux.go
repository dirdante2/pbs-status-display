package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func read(p string) string   { b, _ := os.ReadFile(p); return strings.TrimSpace(string(b)) }
func num(s string) float64   { v, _ := strconv.ParseFloat(s, 64); return v }
func glob(s string) []string { paths, _ := filepath.Glob(s); return paths }

type counters struct {
	total, idle, energy float64
	nic                 map[string][2]float64
	at                  time.Time
}

// cpuInfo liest physische Kerne, Threads, Höchsttakt und mittleren aktuellen Takt (GHz) aus sysfs.
func cpuInfo(root string) (cores, threads int, max, cur float64) {
	seen := map[string]bool{}
	clocks := 0
	for _, p := range glob(root + "/cpu[0-9]*") {
		if l := read(p + "/topology/core_cpus_list"); l != "" {
			seen[l] = true
			threads++
		}
		if v := num(read(p+"/cpufreq/cpuinfo_max_freq")) / 1e6; v > max {
			max = v
		}
		if v := num(read(p+"/cpufreq/scaling_cur_freq")) / 1e6; v > 0 {
			cur += v
			clocks++
		}
	}
	if clocks > 0 {
		cur /= float64(clocks)
	}
	return len(seen), threads, max, cur
}

func fast(c Config, old *counters) Snapshot {
	s := Snapshot{}
	n := counters{at: time.Now()}
	dt := n.at.Sub(old.at).Seconds()
	cpu, temp, power, ram := "--", "--", "--", "--"
	fields := strings.Fields(read("/proc/stat"))
	if len(fields) > 8 {
		for i, v := range fields[1:9] {
			n.total += num(v)
			if i == 3 || i == 4 {
				n.idle += num(v)
			}
		}
		if !old.at.IsZero() && n.total > old.total {
			cpu = fmt.Sprintf("%.0f%%", 100*(1-(n.idle-old.idle)/(n.total-old.total)))
		}
	}
	s.f.Cores, s.f.Threads, s.f.ClockMax, s.f.Clock = cpuInfo("/sys/devices/system/cpu")
	var hot float64
	for _, p := range glob("/sys/class/hwmon/hwmon*") {
		if read(p+"/name") == "coretemp" {
			for _, f := range glob(p + "/temp*_input") {
				if v := num(read(f)) / 1000; v > hot {
					hot = v
				}
			}
		}
	}
	if hot > 0 {
		temp = fmt.Sprintf("%.0fC", hot)
		if hot >= float64(c.CPUAlarmC) {
			s.alarm("CPU Temperatur")
		}
	} else {
		s.note("CPU-Temperatur fehlt (coretemp)")
	}
	for _, p := range glob("/sys/class/powercap/intel-rapl:*") {
		if !strings.HasPrefix(read(p+"/name"), "package-") {
			continue
		}
		if v := read(p + "/energy_uj"); v != "" {
			n.energy = num(v)
			if old.energy > 0 {
				delta := n.energy - old.energy
				if delta < 0 {
					delta += num(read(p + "/max_energy_range_uj"))
				}
				if delta >= 0 {
					power = fmt.Sprintf("%.1fW", delta/dt/1e6)
				}
			}
		}
		break
	}
	m := map[string]float64{}
	for _, l := range strings.Split(read("/proc/meminfo"), "\n") {
		f := strings.Fields(l)
		if len(f) > 1 {
			m[f[0]] = num(f[1]) * 1024
		}
	}
	arc, min, max := 0., 0., 0.
	for _, l := range strings.Split(read("/proc/spl/kstat/zfs/arcstats"), "\n") {
		f := strings.Fields(l)
		if len(f) >= 3 {
			switch f[0] {
			case "size":
				arc = num(f[2])
			case "c_min":
				min = num(f[2])
			case "c_max":
				max = num(f[2])
			}
		}
	}
	if m["MemTotal:"] > 0 {
		used := m["MemTotal:"] - m["MemAvailable:"]
		if arc > min {
			used -= arc - min
		}
		if used < 0 {
			used = 0
		}
		ram = fmt.Sprintf("%.0f%%", 100*used/m["MemTotal:"])
		s.f.RAMUsed, s.f.RAMTotal = used, m["MemTotal:"]
		if 100*used/m["MemTotal:"] >= float64(c.RAMPercent) {
			s.alarm("RAM voll")
		}
	}
	s.f.CPU, s.f.Temp, s.f.Power, s.f.RAM = cpu, temp, power, ram
	s.f.RAMTemp, s.f.NICTemp = hwmonTemps()
	for _, t := range s.f.RAMTemp {
		if t.C >= float64(c.RAMTempC) {
			s.alarm("RAM heiss " + t.Name)
		}
	}
	for _, t := range s.f.NICTemp {
		if t.C >= float64(c.NICTempC) {
			s.alarm("Netzwerkkarte heiss " + t.Name)
		}
	}
	s.f.Shelly = currentShelly()
	if s.f.Shelly != nil && !s.f.Shelly.OK {
		s.note("Shelly-Steckdose nicht erreichbar")
	}
	s.f.PoolIO = currentIO()
	s.f.ARCSize, s.f.ARCMax = arc, max
	iface := c.Interface
	if iface == "" {
		for _, l := range strings.Split(read("/proc/net/route"), "\n") {
			f := strings.Fields(l)
			if len(f) > 2 && f[1] == "00000000" {
				iface = f[0]
				break
			}
		}
	}
	ip := "--"
	if it, e := net.InterfaceByName(iface); e == nil {
		addrs, _ := it.Addrs()
		for _, addr := range addrs {
			v, _, _ := net.ParseCIDR(addr.String())
			if v.To4() != nil {
				ip = v.String()
				break
			}
		}
	} else {
		s.note("Netzwerkschnittstelle fehlt")
	}
	var up float64
	fmt.Sscan(read("/proc/uptime"), &up)
	s.f.Iface, s.f.IP = iface, ip
	s.f.Up = fmt.Sprintf("%dd %02dh %02dm", int(up)/86400, int(up)/3600%24, int(up)/60%60)
	// Netzwerkkarten einzeln: Link, Geschwindigkeit, Verkehr, Temperatur
	// Hauptseite: Summe aller physischen Karten; fehlt der Wert einer Karte, bleibt auch die Summe offen
	n.nic = map[string][2]float64{}
	sumIn, sumOut, all := 0., 0., true
	temps := map[string]float64{}
	for _, t := range s.f.NICTemp {
		temps[t.Name] = t.C
	}
	for _, p := range glob("/sys/class/net/*") {
		if _, e := os.Stat(p + "/device"); e != nil {
			continue
		}
		name := filepath.Base(p)
		x := NIC{Name: name, Up: read(p+"/carrier") == "1", Temp: "--", In: "--", Out: "--", RX: -1, TX: -1}
		if sp := num(read(p + "/speed")); x.Up && sp > 0 {
			x.Speed = fmt.Sprintf("%g Gbit/s", sp/1000)
			if sp < 1000 {
				x.Speed = fmt.Sprintf("%.0f Mbit/s", sp)
			}
			if read(p+"/duplex") == "half" {
				x.Speed += " halb"
			}
		}
		if m, e := os.Readlink(p + "/master"); e == nil {
			x.Master = filepath.Base(m)
		}
		if t, ok := temps[name]; ok {
			x.Temp = fmt.Sprintf("%.0fC", t)
		}
		ok := false
		if r, t := read(p+"/statistics/rx_bytes"), read(p+"/statistics/tx_bytes"); r != "" && t != "" {
			x.RX, x.TX = num(r), num(t)
			n.nic[name] = [2]float64{x.RX, x.TX}
			if o, seen := old.nic[name]; seen && !old.at.IsZero() && x.RX >= o[0] && x.TX >= o[1] {
				in, out := (x.RX-o[0])*8/dt/1e6, (x.TX-o[1])*8/dt/1e6
				x.In, x.Out = fmt.Sprintf("%.1f", in), fmt.Sprintf("%.1f", out)
				sumIn, sumOut, ok = sumIn+in, sumOut+out, true
			}
		}
		all = all && ok
		s.f.NICs = append(s.f.NICs, x)
	}
	if all && len(s.f.NICs) > 0 {
		s.f.In, s.f.Out = fmt.Sprintf("%.1f Mb/s", sumIn), fmt.Sprintf("%.1f Mb/s", sumOut)
	}
	present := map[string]NIC{}
	for _, x := range s.f.NICs {
		present[x.Name] = x
	}
	for _, name := range c.NICs {
		if x, ok := present[name]; !ok {
			s.alarm("Netzwerkkarte fehlt " + name)
		} else if !x.Up {
			s.alarm("Netzwerkkarte ohne Link " + name)
		}
	}
	*old = n
	return s
}
func monitor() {
	go iostatLoop()
	go shellyLoop()
	ch := make(chan Snapshot, 1)
	go func() {
		for {
			ch <- slow(cfg())
			time.Sleep(time.Minute)
		}
	}()
	var prev counters
	aux := Snapshot{Notes: []string{"PBS und Datenträger werden geprüft"}}
	for {
		select {
		case aux = <-ch:
		default:
		}
		s := combine(fast(cfg(), &prev), aux)
		mu.Lock()
		state.Snapshot = s
		mu.Unlock()
		pause(activeEvery)
	}
}
func slow(c Config) Snapshot {
	autoAddDisks()
	autoAddNICs()
	c = cfg()
	s := Snapshot{}
	s.f.SlowDone = true
	// Systemplatte "/"
	var root syscall.Statfs_t
	if syscall.Statfs("/", &root) == nil && root.Blocks > 0 {
		used := root.Blocks - root.Bfree
		pct := 100 * float64(used) / float64(used+root.Bavail)
		s.f.Root = &Store{Name: "/", Pct: pct, Free: fmt.Sprintf("%.1f GiB frei", float64(root.Bavail)*float64(root.Bsize)/(1<<30))}
		if pct >= float64(c.RootFullPercent) {
			s.alarm("System / voll")
		}
	} else {
		s.note("Systemplatte / nicht lesbar")
	}
	var stores []struct{ Name, Path string }
	b, e := run("proxmox-backup-manager", "datastore", "list", "--output-format", "json")
	if e != nil || json.Unmarshal(b, &stores) != nil {
		s.note("PBS-Datastores nicht lesbar")
	} else {
		for _, d := range stores {
			var v syscall.Statfs_t
			if syscall.Statfs(d.Path, &v) != nil || v.Blocks == 0 {
				s.alarm("Store fehlt " + d.Name)
				s.f.Stores = append(s.f.Stores, Store{Name: d.Name, Missing: true})
				continue
			}
			used := v.Blocks - v.Bfree
			pct := 100 * float64(used) / float64(used+v.Bavail)
			if pct >= float64(c.FullPercent) {
				s.alarm("Store voll " + d.Name)
			}
			s.f.Stores = append(s.f.Stores, Store{Name: d.Name, Pct: pct, Free: fmt.Sprintf("%.2f TiB frei", float64(v.Bavail)*float64(v.Bsize)/(1<<40))})
		}
	}
	b, e = run("proxmox-backup-manager", "task", "list", "--all", "true", "--limit", "1000", "--output-format", "json")
	if e != nil {
		s.note("PBS-Tasks nicht lesbar")
	} else {
		tasks(&s, b, time.Now().Unix()-int64(c.TaskHours)*3600)
	}
	z, e := run("zpool", "list", "-H", "-o", "name,health,cap")
	seen := map[string]bool{}
	if e == nil {
		for _, line := range strings.Split(string(z), "\n") {
			f := strings.Fields(line)
			if len(f) < 3 {
				continue
			}
			seen[f[0]] = true
			cp := num(strings.TrimSuffix(f[2], "%"))
			s.f.Pools = append(s.f.Pools, Pool{Name: f[0], Health: f[1], Cap: f[2]})
			if f[1] != "ONLINE" {
				s.alarm("ZFS Zustand " + f[0] + " " + f[1])
			}
			if cp >= float64(c.PoolFullPercent) {
				s.alarm("ZFS voll " + f[0])
			}
		}
	} else {
		s.note("ZFS nicht verfügbar")
	}
	if scans, e := poolScans(); e == nil {
		for i := range s.f.Pools {
			st := scans[s.f.Pools[i].Name]
			s.f.Pools[i].Scan, s.f.Pools[i].Errors = st.Scan, st.Errors
			if st.Bad {
				s.alarm("ZFS Fehler " + s.f.Pools[i].Name)
			}
		}
	} else if len(seen) > 0 {
		s.note("ZFS-Scan-Status nicht lesbar")
	}
	for _, name := range c.Pools {
		if !seen[name] {
			s.alarm("Pool fehlt " + name)
			s.f.Pools = append(s.f.Pools, Pool{Name: name, Health: "FEHLT"})
		}
	}
	if len(c.Disks) == 0 {
		s.note("SMART inaktiv – Disks in config.json eintragen")
	}
	for _, dev := range c.Disks {
		id := filepath.Base(dev)
		if _, err := os.Stat(dev); err != nil {
			s.alarm("Disk fehlt " + id)
			s.f.Disks = append(s.f.Disks, Disk{id, "FEHLT", "--"})
			continue
		}
		b, _ := run("smartctl", "-n", "standby", "-j", "-H", "-A", dev)
		var d struct {
			Smart       struct{ Passed *bool } `json:"smart_status"`
			Temperature struct{ Current *int }
			Power       struct{ Name string } `json:"power_mode"`
		}
		if json.Unmarshal(b, &d) != nil {
			s.note("SMART nicht lesbar: " + id)
			s.f.Disks = append(s.f.Disks, Disk{id, "--", "--"})
			continue
		}
		health, t := "--", "--"
		if d.Smart.Passed != nil {
			health = "OK"
			if !*d.Smart.Passed {
				health = "FEHLER"
				s.alarm("SMART " + id)
			}
		} else if d.Power.Name != "" {
			health = d.Power.Name
		} else {
			s.note("SMART unbekannt: " + id)
		}
		if v := d.Temperature.Current; v != nil {
			t = fmt.Sprintf("%dC", *v)
			if *v >= c.DiskAlarmC {
				s.alarm("Disk heiss " + id)
			}
		}
		s.f.Disks = append(s.f.Disks, Disk{id, health, t})
	}
	return s
}
