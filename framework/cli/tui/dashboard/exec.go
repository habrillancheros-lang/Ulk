package dashboard

import "os/exec"

// execLookup is a thin wrapper around exec.Command, kept as a variable
// so tests can swap it out without build tags.
var execLookup = func(name string, args []string) *exec.Cmd {
	return exec.Command(name, args...)
}
