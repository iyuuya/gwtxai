package main

import (
	"fmt"
	"os"

	"github.com/iyuuya/gwtxai/internal/cli"
)

func main() {
	os.Exit(realMain())
}

const (
	exitOK  = 0
	exitErr = 1
)

func realMain() int {
	c, err := cli.New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return exitErr
	}

	if err := c.Run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return exitErr
	}

	return exitOK
}
