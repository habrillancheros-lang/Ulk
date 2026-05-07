//go:build windows

package installer

import "os/exec"

// detachFromTTY is a no-op on Windows. Windows installers (winget, choco)
// don't have the /dev/tty hijack problem the unix sudo path has, and there
// is no Setsid equivalent. Leaving SysProcAttr untouched matches the prior
// behaviour.
func detachFromTTY(_ *exec.Cmd) {}
