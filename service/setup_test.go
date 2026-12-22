package main

import (
	"bytes"
	"io"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pbsdisplay/firmware"
)

// Nachbildung des MicroPython-Raw-REPL: führt die Befehle mit python3 in einem Ordner als Board-Dateisystem aus.
const boardSim = `
import sys,io,os,types,contextlib,traceback
m=types.ModuleType('machine')
class WDT:
    def __init__(s,timeout):pass
    def feed(s):pass
class Pin:
    OUT=1
    def __init__(s,n,mode,value=0):pass
def reset():
    open('.reset','w').close()
    os._exit(0)
m.WDT,m.Pin,m.reset=WDT,Pin,reset
sys.modules['machine']=m
os.uname=lambda:types.SimpleNamespace(machine=sys.argv[1])
ls=os.listdir
os.listdir=lambda:[f for f in ls() if f[0]!='.']
i,o=sys.stdin.buffer,sys.stdout.buffer
def put(b):
    o.write(b);o.flush()
g={}
raw=False
code=b''
while True:
    c=i.read(1)
    if not c:break
    if c==b'\x03':
        code=b'';put(b'\r\nTraceback\r\nKeyboardInterrupt: \r\n>>> ')
    elif c==b'\x01':
        raw=True;code=b'';put(b'raw REPL; CTRL-B to exit\r\n>')
    elif c==b'\x04' and raw:
        put(b'OK');out=io.StringIO();err=b''
        try:
            with contextlib.redirect_stdout(out):exec(compile(code,'<stdin>','exec'),g)
        except Exception:err=traceback.format_exc().encode()
        put(out.getvalue().replace('\n','\r\n').encode()+b'\x04'+err+b'\x04>');code=b''
    else:code+=c
`

type simPort struct {
	in   io.WriteCloser
	data chan byte
	cmd  *exec.Cmd
}

func (p *simPort) Write(b []byte) (int, error) { return p.in.Write(b) }
func (p *simPort) Close() error                { p.in.Close(); return p.cmd.Wait() }
func (p *simPort) Read(b []byte) (int, error) {
	n := 0
	for n < len(b) {
		select {
		case c := <-p.data:
			b[n] = c
			n++
		default:
			return n, nil
		}
	}
	return n, nil
}

func simBoard(t *testing.T, dir, machine string) *simPort {
	t.Helper()
	c := exec.Command("python3", "-c", boardSim, machine)
	c.Dir = dir
	c.Stderr = os.Stderr
	in, _ := c.StdinPipe()
	out, _ := c.StdoutPipe()
	if e := c.Start(); e != nil {
		t.Skip("python3 fehlt")
	}
	p := &simPort{in: in, data: make(chan byte, 1<<16), cmd: c}
	go func() {
		var b [1]byte
		for {
			if _, e := out.Read(b[:]); e != nil {
				return
			}
			p.data <- b[0]
		}
	}()
	return p
}

func TestInstall(t *testing.T) {
	old := []byte("# MicroPython, RP2040 Zero\nprint('alt')\n")
	foreign := []byte("print('anderes Projekt')\n")
	const rp = "Raspberry Pi Pico with RP2040"
	for _, c := range []struct {
		name, action, machine string
		before, after         map[string][]byte // after nil = Fehler, Dateien unverändert
	}{
		{"leer: Test", "test", rp, nil, map[string][]byte{"main.py": firmware.Test}},
		{"Firmware: Test sichert", "test", rp, map[string][]byte{"main.py": old}, map[string][]byte{"main.py": firmware.Test, "pbs_main.bak": old}},
		{"Test erneut behält Sicherung", "test", rp, map[string][]byte{"main.py": firmware.Test, "pbs_main.bak": old}, map[string][]byte{"main.py": firmware.Test, "pbs_main.bak": old}},
		{"Test zu Firmware", "firmware", rp, map[string][]byte{"main.py": firmware.Test, "pbs_main.bak": old, "pbs_test.tmp": {1}}, map[string][]byte{"main.py": firmware.Main, "ui.py": firmware.UI}},
		{"fremdes Programm", "firmware", rp, map[string][]byte{"main.py": foreign}, nil},
		{"fremde Sicherung", "firmware", rp, map[string][]byte{"main.py": firmware.Test, "pbs_main.bak": foreign}, nil},
		{"anderes Board", "test", "ESP32", nil, nil},
	} {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			for n, b := range c.before {
				os.WriteFile(filepath.Join(dir, n), b, 0600)
			}
			p := simBoard(t, dir, c.machine)
			e := install(p, c.action)
			p.Close()
			want := c.after
			if (e != nil) != (want == nil) {
				t.Fatal(e)
			}
			if want == nil {
				want = c.before
			}
			_, reset := os.Stat(filepath.Join(dir, ".reset"))
			if (reset == nil) != (c.after != nil) {
				t.Fatal("Neustart", reset)
			}
			os.Remove(filepath.Join(dir, ".reset"))
			files, _ := os.ReadDir(dir)
			if len(files) != len(want) {
				t.Fatal(files)
			}
			for n, b := range want {
				if got, _ := os.ReadFile(filepath.Join(dir, n)); !bytes.Equal(got, b) {
					t.Fatal(n)
				}
			}
		})
	}
}

// Zeilen dürfen über mehrere Lesevorgänge verteilt ankommen.
func TestLineReader(t *testing.T) {
	p := &simPort{data: make(chan byte, 100)}
	r := &lineReader{p: p}
	var got string
	f := func(l string) bool { got = l; return true }
	for _, c := range []byte("5 Taster GP2 PWM ") {
		p.data <- c
	}
	if ok, _ := r.next(30*time.Millisecond, f); ok {
		t.Fatal("zu früh")
	}
	for _, c := range []byte("0 GP2 1 GP1 0\r\n") {
		p.data <- c
	}
	if ok, _ := r.next(time.Second, f); !ok || reTestLine.FindStringSubmatch(got) == nil {
		t.Fatal(got)
	}
}

func TestSetupWeb(t *testing.T) {
	old := serialGlob
	defer func() { serialGlob = old }()
	serialGlob = filepath.Join(t.TempDir(), "keiner*")
	for _, c := range []struct {
		typ, body string
		code      int
	}{
		{"text/plain", `{"Device":"x","Action":"test"}`, 415},
		{"application/json", `{"Device":"x","Action":"rm"}`, 400},
		{"application/json", `{"Device":"/etc/passwd","Action":"test"}`, 404},
	} {
		r := httptest.NewRequest("POST", "/controller", strings.NewReader(c.body))
		r.Header.Set("Content-Type", c.typ)
		w := httptest.NewRecorder()
		serve(w, r)
		if w.Code != c.code {
			t.Fatal(c, w.Code)
		}
	}
	w := httptest.NewRecorder()
	serve(w, httptest.NewRequest("GET", "/controller", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"Bundled":"`+firmware.Version+`"`) {
		t.Fatal(w.Body)
	}
}
