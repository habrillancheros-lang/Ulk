//go:build unix

package installer

import (
	"os/exec"
	"syscall"
)

// detachFromTTY puts the install subprocess in a fresh session so any nested
// sudo invocation cannot reach the user's terminal. Without this, brew/apt
// recipes that shell out to sudo end up reading /dev/tty directly, hiding the
// password prompt behind the live TUI repaint.
func detachFromTTY(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}
