//go:build !unix

package main

import (
	"os"
	"os/exec"
)

func interrupts() []os.Signal { return []os.Signal{os.Interrupt} }

// shortcut: an interrupt ends go test but can leave a test binary running; use
// a job object if this platform needs more.
func ownGroup(*exec.Cmd) {
	// Empty on purpose: this platform has no process group to set.
}
