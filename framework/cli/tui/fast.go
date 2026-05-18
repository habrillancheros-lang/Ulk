package tui

import (
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/izo/ulk/internal/installer"
)

// PrintFastHeader renders a compact splash for --fast mode (no wizard hints).
func PrintFastHeader(version string, moduleCount int) {
	fmt.Println(styleSplashLogo.Render(splashLogo))
	fmt.Println()
	dot := styleSplashDot.Render("  ·  ")
	fmt.Println("  " +
		styleSplashVersion.Render("v"+version) +
		dot +
		styleSplashMeta.Render(fmt.Sprintf("%d modules", moduleCount)) +
		dot +
		styleSplashPath.Render("~/.claude/"))
	fmt.Println()
	fmt.Println(styleDivider.Render("  " + strings.Repeat("─", 54)))
	fmt.Println()
}

// ProgressCallbacks bundles the step + per-item callbacks injected into a
// running install. Modules call the corresponding helper on the installer
// Context; this keeps the TUI program reference local to RunInstallProgress.
type ProgressCallbacks struct {
	Step    func(name, detail string)
	SubStep func(tool, status, detail string)
}

// RunInstallProgress runs fn with a Bubbletea animated progress bar.
// fn receives both a step and a sub-step callback. Used for both default
// (post-wizard) and --fast modes. pedagogy carries the didactic content shown
// for the module currently installing (keyed by module label); pass nil to
// show no didactic line.
func RunInstallProgress(total int, pedagogy map[string]installer.Pedagogy, fn func(cb ProgressCallbacks) error) error {
	m := NewProgressModel(total, pedagogy)
	p := tea.NewProgram(m, tea.WithOutput(os.Stdout))

	var runErr error
	go func() {
		runErr = fn(ProgressCallbacks{
			Step: func(name, detail string) {
				p.Send(StepMsg{Step: name, Detail: detail})
			},
			SubStep: func(tool, status, detail string) {
				p.Send(SubStepMsg{Tool: tool, Status: status, Detail: detail})
			},
		})
		p.Send(DoneMsg{})
		time.Sleep(300 * time.Millisecond)
		p.Quit()
	}()

	if _, err := p.Run(); err != nil {
		return err
	}
	return runErr
}
