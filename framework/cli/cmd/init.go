package cmd

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/izo/ulk/internal/installer"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Guided onboarding — 3 questions → recommended install profile",
	Long: `ulk init is the recommended entry point for new users.
It asks up to 3 questions about your intended use, then runs ulk install
with a curated set of modules matching your profile.

Skip the questionnaire with --profile for CI/non-interactive use:
  ulk init --profile web
  ulk init --profile mobile
  ulk init --profile minimal
  ulk init --profile full
  ulk init --profile token-saver`,
	RunE: runInit,
}

func init() {
	f := initCmd.Flags()
	f.String("profile", "", "Skip questions, apply profile directly: web|mobile|minimal|full|token-saver")
	f.Bool("no-tui", false, "Non-interactive mode (CI/CD); requires --profile")
	rootCmd.AddCommand(initCmd)
}

// initAnswers holds the resolved intent from the 3-question flow.
type initAnswers struct {
	intent  string // web|mobile|backend|design|docs
	tokens  bool   // aggressive token optimization
	managed bool   // cloud managed agents
}

func runInit(cmd *cobra.Command, _ []string) error {
	profileFlag, _ := cmd.Flags().GetString("profile")
	noTUI, _ := cmd.Flags().GetBool("no-tui")

	if profileFlag != "" {
		return launchInstall(profileFlag, nil)
	}

	if noTUI {
		return fmt.Errorf("--no-tui requires --profile <name> (web|mobile|minimal|full|token-saver)")
	}

	answers, err := askInitQuestions(os.Stdin, os.Stdout)
	if err != nil {
		return err
	}

	profile, extras := resolveInitProfile(answers)
	return launchInstall(profile, extras)
}

// resolveInitProfile maps intent + options to a profile name and extra module overrides.
// The profile is applied by applyProfile in install.go; extras are additional flags.
func resolveInitProfile(a initAnswers) (profile string, extras map[string]bool) {
	extras = map[string]bool{}

	switch a.intent {
	case "web":
		profile = "web"
	case "mobile":
		profile = "mobile"
	case "design":
		profile = "web"
		extras["figma-skills"] = true
		extras["hue"] = true
	default: // backend, cli, docs, or unknown
		profile = "minimal"
	}

	if a.tokens {
		extras["caveman-output"] = true
		extras["session-defaults"] = true
		extras["context-mode"] = true
	}

	if a.managed {
		extras["managed-agents"] = true
	}

	return profile, extras
}

// askInitQuestions runs the 3-question interactive flow.
func askInitQuestions(in io.Reader, out io.Writer) (initAnswers, error) {
	scanner := bufio.NewScanner(in)
	ask := func(prompt string) string {
		fmt.Fprint(out, prompt)
		if !scanner.Scan() {
			return ""
		}
		return strings.TrimSpace(scanner.Text())
	}

	fmt.Fprintf(out, "\nulk init — 3 questions pour un démarrage adapté\n\n")

	fmt.Fprintln(out, "1. Tu fais quoi principalement ?")
	fmt.Fprintln(out, "   web       — sites, APIs, frontend")
	fmt.Fprintln(out, "   mobile    — iOS/Android/Flutter")
	fmt.Fprintln(out, "   backend   — CLI, serveurs, scripts")
	fmt.Fprintln(out, "   design    — UI/UX, design systems")
	fmt.Fprintln(out, "   docs      — documentation, wikis")
	intent := normalizeIntent(ask("   > "))
	if intent == "" {
		intent = "backend"
	}

	tokensRaw := ask("\n2. Optimisation tokens agressive ? (RTK + caveman + session lock) [o/n] : ")
	tokens := isTruthy(tokensRaw)

	managedRaw := ask("\n3. Agents cloud (Managed Agents beta) ? [o/n] : ")
	managed := isTruthy(managedRaw)

	return initAnswers{intent: intent, tokens: tokens, managed: managed}, nil
}

func normalizeIntent(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "web", "w":
		return "web"
	case "mobile", "m":
		return "mobile"
	case "backend", "back", "b", "cli", "c", "script", "scripts":
		return "backend"
	case "design", "d", "ui", "ux":
		return "design"
	case "docs", "doc", "documentation":
		return "docs"
	default:
		return ""
	}
}

func isTruthy(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "o", "oui", "y", "yes", "1", "true":
		return true
	}
	return false
}

// launchInstall delegates to `ulk install --no-tui --profile <profile> [extra flags]`.
// Extra module keys are converted to their CLI flags via the catalog.
func launchInstall(profile string, extras map[string]bool) error {
	flagByKey := make(map[string]string, len(installer.All))
	for _, m := range installer.All {
		if m.Flag() != "" {
			flagByKey[m.Key()] = m.Flag()
		}
	}

	args := []string{"install", "--no-tui", "--profile", profile}
	for k, enabled := range extras {
		if !enabled {
			continue
		}
		if flag, ok := flagByKey[k]; ok && flag != "" {
			args = append(args, flag)
		}
	}

	exe := os.Args[0]
	cmd := exec.Command(exe, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
