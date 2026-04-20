package main

import (
	"container-emulation/container"
	"flag"
	"strings"
)

func main() {
	mode := flag.String("mode", "", "Set the default execution mode.")
	name := flag.String("name", "", "Name of the container")
	flag.Parse()

	if strings.EqualFold(*mode, "container") {
		container.Run(*name)
		return
	}

	// Runs the emulated namespace only. This only isolated PID, UTS, Mountspace only
	RunNameSpace()
}
