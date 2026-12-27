package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"slices"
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

// pickCounters wählt den Vergleichsstand: live den letzten, für den Durchschnitt den, der 20 Sekunden am nächsten kommt.
func pickCounters(hist []counters, now time.Time, average bool) counters {
	if len(hist) == 0 {
		return counters{}
	}
	best := hist[len(hist)-1]
	if average {
		off := func(c counters) time.Duration { return (now.Sub(c.at) - averageSpan).Abs() }
		for _, c := range hist {
			if off(c) < off(best) {
				best = c
			}
		}
	}
	return best
}

// trimCounters behält, was für den nächsten Durchschnitt noch in Frage kommt.
func trimCounters(hist []counters, now time.Time) []counters {
	return slices.DeleteFunc(hist, func(c counters) bool { return now.Sub(c.at) > averageSpan+3*activeEvery })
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

// ipv4 liefert die IPv4-Adressen einer Schnittstelle.
func ipv4(iface string) (r []string, e error) {
	it, e := net.InterfaceByName(iface)
	if e != nil {
		return nil, e
	}
	addrs, e := it.Addrs()
	for _, a := range addrs {
		if v, _, e := net.ParseCIDR(a.String()); e == nil && v.To4() != nil {
			r = append(r, v.String())
		}
	}
	return r, e
}

// nicIPs: eigene Adressen der Karte, sonst die des Verbunds oder der Bridge darüber (bond0, vmbr0).
func nicIPs(root, name string, addrs func(string) ([]string, error)) []string {
	for i := 0; i < 5; i++ { // Karte → Bond → Bridge
		if r, _ := addrs(name); len(r) > 0 {
			return r
		}
		m, e := os.Readlink(filepath.Join(root, name, "master"))
		if e != nil {
			break
		}
		name = filepath.Base(m)
	}
	return nil
}

const linkDelay = 30 * time.Second // so lange muss eine Karte ohne Verbindung sein, bis es ein Alarm ist

// linkWatch merkt sich je Karte den Beginn der Unterbrechung.
type linkWatch map[string]time.Time

var links = linkWatch{} // nur fast() greift zu

// lost: Die Karte ist lange genug ohne Verbindung; kurze Unterbrechungen zählen nicht.
func (w linkWatch) lost(name string, up bool, now time.Time) bool {
	if up {
		delete(w, name)
		return false
	}
	if _, seen := w[name]; !seen {
		w[name] = now
	}
	return now.Sub(w[name]) >= linkDelay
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
			s.alarm("cpu_temp")
		}
	} else {
		s.note("cpu_temp_missing")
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
			s.alarm("ram_full")
		}
	}
	s.f.CPU, s.f.Temp, s.f.Power, s.f.RAM = cpu, temp, power, ram
	s.f.RAMTemp, s.f.NICTemp = hwmonTemps()
	for _, t := range s.f.RAMTemp {
		if t.C >= float64(c.RAMTempC) {
			s.alarm("ram_hot", t.Name)
		}
	}
	for _, t := range s.f.NICTemp {
		if t.C >= float64(c.NICTempC) {
			s.alarm("nic_hot", t.Name)
		}
	}
	s.f.Shelly = currentShelly()
	if s.f.Shelly != nil && !s.f.Shelly.OK {
		s.note("shelly_offline")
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
	if own, e := ipv4(iface); e == nil {
		if len(own) > 0 {
			ip = own[0]
		}
	} else {
		s.note("iface_missing")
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
			x.Half = read(p+"/duplex") == "half"
		}
		if m, e := os.Readlink(p + "/master"); e == nil {
			x.Master = filepath.Base(m)
		}
		x.Bond = read(p + "/bonding_slave/state")
		x.IPs = nicIPs("/sys/class/net", name, ipv4)
		if t, ok := temps[name]; ok {
			x.Temp = fmt.Sprintf("%.0fC", t)
		}
		ok := false
		if r, t := read(p+"/statistics/rx_bytes"), read(p+"/statistics/tx_bytes"); r != "" && t != "" {
			x.RX, x.TX = num(r), num(t)
			n.nic[name] = [2]float64{x.RX, x.TX}
			if o, seen := old.nic[name]; seen && !old.at.IsZero() && x.RX >= o[0] && x.TX >= o[1] {
				in, out := (x.RX-o[0])/dt/1e6, (x.TX-o[1])/dt/1e6
				x.In, x.Out = fmt.Sprintf("%.1f", in), fmt.Sprintf("%.1f", out)
				sumIn, sumOut, ok = sumIn+in, sumOut+out, true
			}
		}
		all = all && ok
		s.f.NICs = append(s.f.NICs, x)
	}
	if all && len(s.f.NICs) > 0 {
		s.f.In, s.f.Out = fmt.Sprintf("%.1f MB/s", sumIn), fmt.Sprintf("%.1f MB/s", sumOut)
	}
	present := map[string]NIC{}
	for _, x := range s.f.NICs {
		present[x.Name] = x
	}
	for _, name := range c.NICs {
		if x, ok := present[name]; !ok {
			s.alarm("nic_missing", name)
		} else if links.lost(name, x.Up, time.Now()) {
			s.alarm("nic_link", name)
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
			select {
			case <-recheck:
			case <-time.After(time.Minute):
			}
		}
	}()
	var hist []counters
	gauges := smoother{}
	aux := Snapshot{Notes: []Msg{msg("checking")}}
	for {
		select {
		case aux = <-ch:
		default:
		}
		c, now := cfg(), time.Now()
		stand := pickCounters(hist, now, c.Average)
		f := fast(c, &stand)
		gauges.apply(&f.f, c.Average, now)
		hist = append(trimCounters(hist, now), stand)
		s := combine(f, aux)
		settle(&s, time.Since(started))
		mu.Lock()
		state.Snapshot = s
		mu.Unlock()
		if aux.f.SlowDone && !s.f.Starting {
			pause(activeEvery)
		} else {
			time.Sleep(activeEvery) // auch im Sparbetrieb: Das Display wartet auf die erste gültige Messung
		}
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
		s.f.Root = &Store{Name: "/", Pct: pct, Free: float64(root.Bavail) * float64(root.Bsize)}
		if pct >= float64(c.RootFullPercent) {
			s.alarm("root_full")
		}
	} else {
		s.note("root_unreadable")
	}
	z, zfsErr := run("zpool", "list", "-H", "-o", "name,health,cap")
	poolHealth := map[string]string{}
	for _, line := range strings.Split(string(z), "\n") {
		if f := strings.Fields(line); len(f) >= 3 {
			poolHealth[f[0]] = f[1]
		}
	}
	var stores []datastore
	b, e := run("proxmox-backup-manager", "datastore", "list", "--output-format", "json")
	if e != nil || json.Unmarshal(b, &stores) != nil {
		s.note("stores_unreadable")
	} else {
		mounts := read("/proc/self/mountinfo")
		for _, d := range stores {
			x := checkStore(d, mounts, poolHealth, func(path string) usage { return storeProbe.measure(path, probeLimit, diskUsage) })
			if x.Missing {
				s.alarm("store_missing", d.Name)
			} else if !x.Offline && x.Pct >= float64(c.FullPercent) {
				s.alarm("store_full", d.Name)
			}
			s.f.Stores = append(s.f.Stores, x)
		}
	}
	b, e = run("proxmox-backup-manager", "task", "list", "--all", "true", "--limit", "1000", "--output-format", "json")
	if e != nil {
		s.note("tasks_unreadable")
	} else {
		tasks(&s, b, time.Now().Unix()-int64(c.TaskHours)*3600)
	}
	seen := map[string]bool{}
	if zfsErr == nil {
		for _, line := range strings.Split(string(z), "\n") {
			f := strings.Fields(line)
			if len(f) < 3 {
				continue
			}
			seen[f[0]] = true
			cp := num(strings.TrimSuffix(f[2], "%"))
			s.f.Pools = append(s.f.Pools, Pool{Name: f[0], Health: f[1], Cap: f[2]})
			if f[1] != "ONLINE" {
				s.alarm("pool_state", f[0]+" "+f[1])
			}
			if cp >= float64(c.PoolFullPercent) {
				s.alarm("pool_full", f[0])
			}
		}
	} else {
		s.note("zfs_missing")
	}
	if scans, e := poolScans(); e == nil {
		for i := range s.f.Pools {
			st := scans[s.f.Pools[i].Name]
			s.f.Pools[i].Scan, s.f.Pools[i].Errors = st.Scan, st.Errors
			if st.Bad {
				s.alarm("pool_error", s.f.Pools[i].Name)
			}
		}
	} else if len(seen) > 0 {
		s.note("scan_unreadable")
	}
	s.f.Active = append(s.f.Active, poolActivity(s.f.Pools)...)
	if b, e := os.ReadFile("/proc/mdstat"); e == nil { // fehlt ohne Software-RAID
		s.f.Active = append(s.f.Active, raidActivity(string(b))...)
	}
	sortActivity(s.f.Active)
	for _, name := range c.Pools {
		if !seen[name] {
			s.alarm("pool_missing", name)
			s.f.Pools = append(s.f.Pools, Pool{Name: name, Health: missing})
		}
	}
	if len(c.Disks) == 0 {
		s.note("no_disks")
	}
	for _, dev := range c.Disks {
		id := filepath.Base(dev)
		if _, err := os.Stat(dev); err != nil {
			s.alarm("disk_missing", id)
			s.f.Disks = append(s.f.Disks, Disk{id, missing, "--"})
			continue
		}
		b, _ := run("smartctl", "-n", "standby", "-j", "-H", "-A", dev)
		var d struct {
			Smart       struct{ Passed *bool } `json:"smart_status"`
			Temperature struct{ Current *int }
			Power       struct{ Name string } `json:"power_mode"`
		}
		if json.Unmarshal(b, &d) != nil {
			s.note("smart_unreadable", id)
			s.f.Disks = append(s.f.Disks, Disk{id, "--", "--"})
			continue
		}
		health, t := "--", "--"
		if d.Smart.Passed != nil {
			health = "OK"
			if !*d.Smart.Passed {
				health = diskFailed
				s.alarm("smart", id)
			}
		} else if d.Power.Name != "" {
			health = d.Power.Name
		} else {
			s.note("smart_unknown", id)
		}
		if v := d.Temperature.Current; v != nil {
			t = fmt.Sprintf("%dC", *v)
			if *v >= c.DiskAlarmC {
				s.alarm("disk_hot", id)
			}
		}
		s.f.Disks = append(s.f.Disks, Disk{id, health, t})
	}
	return s
}
