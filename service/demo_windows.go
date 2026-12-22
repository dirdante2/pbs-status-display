package main

import (
	"log"
	"os"
)

func monitor() { log.Fatal("Unter Windows nur -demo möglich") }
func link()    {}
func sayBye()  {}

func glob(string) []string                  { return nil }
func run(string, ...string) ([]byte, error) { return nil, os.ErrNotExist }
