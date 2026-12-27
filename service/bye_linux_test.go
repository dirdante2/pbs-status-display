package main

import (
	"syscall"
	"testing"
	"time"
)

// Nach der Abmeldung darf kein Paket mehr folgen, sonst höbe es den Aus-Zustand des Displays auf.
func TestSayBye(t *testing.T) {
	var fd [2]int
	if e := syscall.Pipe2(fd[:], syscall.O_NONBLOCK); e != nil {
		t.Fatal(e)
	}
	usbFD.Store(int64(fd[1]))
	defer usbFD.Store(-1)
	tty(fd[1]).Write([]byte("[[halb"))
	sayBye()
	done := make(chan bool)
	go func() {
		tty(fd[1]).Write([]byte("paket\n"))
		close(done)
	}()
	time.Sleep(50 * time.Millisecond)
	b := make([]byte, 100)
	n, _ := syscall.Read(fd[0], b)
	if got := string(b[:n]); got != "[[halb\n\"bye\"\n\"off\"\n" {
		t.Fatalf("%q", got)
	}
	ttyMu.Unlock()
	<-done
	syscall.Close(fd[0])
	syscall.Close(fd[1])
}
