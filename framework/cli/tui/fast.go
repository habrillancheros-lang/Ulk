package tui

import (
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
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

// RunInstallProgress runs fn with a Bubbletea animated progress bar.
// fn receives a step callback to call for each installation step.
// Used for both default (post-wizard) and --fast modes.
func RunInstallProgress(total int, fn func(step func(name, detail string)) error) error {
	m := NewProgressModel(total)
	p := tea.NewProgram(m, tea.WithOutput(os.Stdout))

	var runErr error
	go func() {
		runErr = fn(func(name, detail string) {
			p.Send(StepMsg{Step: name, Detail: detail})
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
