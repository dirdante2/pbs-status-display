package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// Karte im Bond, der Bond in einer Bridge: Es zählt die nächste Adresse nach oben.
func TestNicIPs(t *testing.T) {
	root := t.TempDir()
	for name, master := range map[string]string{"nic0": "bond0", "bond0": "vmbr0", "vmbr0": "", "nic1": "bond0", "nic2": "", "loop": "loop"} {
		if os.Mkdir(filepath.Join(root, name), 0755) != nil || master != "" && os.Symlink("../"+master, filepath.Join(root, name, "master")) != nil {
			t.Fatal(name)
		}
	}
	addrs := func(n string) ([]string, error) {
		if r := map[string][]string{"vmbr0": {"192.0.2.1", "192.0.2.2"}, "nic1": {"192.0.2.9"}}[n]; r != nil {
			return r, nil
		}
		return nil, errors.New("keine")
	}
	for name, want := range map[string][]string{"nic0": {"192.0.2.1", "192.0.2.2"}, "nic1": {"192.0.2.9"}, "nic2": nil, "loop": nil} {
		if g := nicIPs(root, name, addrs); !reflect.DeepEqual(g, want) {
			t.Error(name, g)
		}
	}
}
