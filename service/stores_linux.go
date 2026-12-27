package main

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

// datastore ist ein Eintrag aus "proxmox-backup-manager datastore list".
type datastore struct {
	Name, Path  string
	Maintenance string `json:"maintenance-mode"` // z. B. type=offline,message="…"
}

// disabled: in PBS abgeschaltet, der Pfad darf dann fehlen. read-only bleibt lesbar und wird geprüft.
func (d datastore) disabled() bool {
	for _, part := range strings.Split(d.Maintenance, ",") {
		if kind, ok := strings.CutPrefix(strings.TrimSpace(part), "type="); ok {
			return kind == "offline" || kind == "unmount" || kind == "delete"
		}
	}
	return false
}

var mountEscapes = strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)

// poolAt nennt den ZFS-Pool, auf dem path laut /proc/self/mountinfo liegt, sonst "".
func poolAt(mountinfo, path string) string {
	path = filepath.Clean(path)
	pool, longest := "", -1
	for _, line := range strings.Split(mountinfo, "\n") {
		left, right, ok := strings.Cut(line, " - ")
		l, r := strings.Fields(left), strings.Fields(right)
		if !ok || len(l) < 5 || len(r) < 2 {
			continue
		}
		at := mountEscapes.Replace(l[4])
		if at != "/" && path != at && !strings.HasPrefix(path, at+"/") || len(at) < longest {
			continue
		}
		longest, pool = len(at), ""
		if r[0] == "zfs" {
			pool, _, _ = strings.Cut(mountEscapes.Replace(r[1]), "/")
		}
	}
	return pool
}

type usage struct {
	pct, free float64
	ok        bool
}

// diskUsage misst die Belegung. Ohne .chunks, das PBS in jedem Datastore anlegt, ist der Speicher nicht eingehängt
// und statfs würde das Dateisystem darunter messen.
func diskUsage(path string) usage {
	var v syscall.Statfs_t
	if _, e := os.Stat(filepath.Join(path, ".chunks")); e != nil {
		return usage{}
	}
	if syscall.Statfs(path, &v) != nil || v.Blocks == 0 {
		return usage{}
	}
	used := v.Blocks - v.Bfree
	return usage{100 * float64(used) / float64(used+v.Bavail), float64(v.Bavail) * float64(v.Bsize), true}
}

const probeLimit = 5 * time.Second

// prober misst mit Zeitlimit: Zugriffe auf einen ausgefallenen Pool können endlos hängen. Je Pfad hängt höchstens einer.
type prober struct {
	sync.Mutex
	open map[string]bool
}

var storeProbe = &prober{open: map[string]bool{}}

func (p *prober) measure(path string, limit time.Duration, f func(string) usage) usage {
	p.Lock()
	if p.open[path] {
		p.Unlock()
		return usage{}
	}
	p.open[path] = true
	p.Unlock()
	ch := make(chan usage, 1)
	go func() {
		u := f(path)
		p.Lock()
		delete(p.open, path)
		p.Unlock()
		ch <- u
	}()
	select {
	case u := <-ch:
		return u
	case <-time.After(limit):
		return usage{}
	}
}

// checkStore: health ist der Zustand je Pool. Abgeschaltete und ausgefallene Speicher fasst die Prüfung nicht an.
func checkStore(d datastore, mountinfo string, health map[string]string, measure func(string) usage) Store {
	if d.disabled() {
		return Store{Name: d.Name, Offline: true}
	}
	if poolDead(health[poolAt(mountinfo, d.Path)]) {
		return Store{Name: d.Name, Missing: true}
	}
	u := measure(d.Path)
	return Store{Name: d.Name, Pct: u.pct, Free: u.free, Missing: !u.ok}
}
