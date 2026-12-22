//go:build !linux

package main

import (
	"log"
	"os"
)

func monitor() { log.Fatal("Nur unter Linux, sonst nur -demo möglich") }
func link()    {}
func sayBye()  {}

func openPort(string) (port, error) { return nil, os.ErrNotExist }

func glob(string) []string                  { return nil }
func run(string, ...string) ([]byte, error) { return nil, os.ErrNotExist }
