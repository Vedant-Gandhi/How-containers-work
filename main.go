package main

import (
	"container-emulation/container"
	"flag"
	"strings"
)

func main() {
	mode := flag.String("mode", "", "Set the default execution mode. container runs full container while empty will run only namespace")
	flag.Parse()
	if strings.EqualFold(*mode, "container") {
		container.Run()

		return
	}

	// Runs the emulated namespace only. This only isolated PID, UTS, Mountspace only
	RunNameSpace()
}
