package main

import (
	"os"
	"strings"
)

func main() {
	args := os.Args
	if len(args) > 1 && strings.EqualFold("full", args[1]) {
		// Run the cgroup version

		return
	}

	// Runs the emulated namespace only. This only isolated PID, UTS, Mountspace only
	RunNameSpace()
}
