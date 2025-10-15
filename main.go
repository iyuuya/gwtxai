package main

import (
	"os"
)

func main() {
	os.Exit(realMain())
}

const (
	exitOK  = 0
	exitErr = 1
)

func realMain() int {
	return exitOK
}
