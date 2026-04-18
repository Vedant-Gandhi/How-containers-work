package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

func main() {
	args := os.Args

	// The current process is for the child.
	if len(args) > 1 && strings.EqualFold(args[1], "child") {
		fmt.Println("Child done")
		err := syscall.Sethostname([]byte("custom-host"))
		if err != nil {
			fmt.Println("Failed to change the host name of child namespace")
			os.Exit(1)
		}
		hname, err := os.Hostname()
		if err != nil {
			fmt.Printf("Failed to get the host name of child namespace: %v", err)

		} else {
			fmt.Printf("Hostname changed. New host name is: %s\n", hname)
		}
		return
	}

	// In linux /proc/self/exe points to current running binary which prevents spoofing via CLI.
	cmd := exec.Command("/proc/self/exe", "child", "/bin/sh")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWUTS,
	}

	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout

	err := cmd.Run()

	if err != nil {
		fmt.Printf("Failed to clone the child process: %v\n", err)
		os.Exit(1)
	}
}
