package cmd

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/izo/ulk/internal/registry"
	"github.com/spf13/cobra"
)

// depHTTPClient fetches install scripts for checksum-verified installs. A bound
// timeout keeps a hung mirror from stalling the whole install-deps run.
var depHTTPClient = &http.Client{Timeout: 30 * time.Second}

func init() {
	f := installDepsCmd.Flags()
	f.Bool("required", false, "Install only required CLIs")
	f.Bool("recommended", false, "Install required + recommended CLIs")
	f.Bool("all", false, "Install all CLIs in the registry")
	f.Bool("yes", false, "Non-interactive: install without prompting")
	f.String("source", "", "Override source directory (default: auto-detect)")
	rootCmd.AddCommand(installDepsCmd)
}

var installDepsCmd = &cobra.Command{
	Use:   "install-deps",
	Short: "Install missing CLI tools from the ulk registry",
	Long: `Checks which CLI tools from cli-registry.json are missing and offers to install them.
Use --required to install only essential tools, --recommended for important ones,
or --all for the complete registry. Add --yes for non-interactive installation.`,
	RunE: runInstallDeps,
}

func runInstallDeps(cmd *cobra.Command, _ []string) error {
	f := cmd.Flags()
	onlyRequired, _ := f.GetBool("required")
	withRecommended, _ := f.GetBool("recommended")
	installAll, _ := f.GetBool("all")
	yes, _ := f.GetBool("yes")
	sourceOverride, _ := f.GetString("source")

	sourceDir, err := resolveSourceDir(sourceOverride)
	if err != nil {
		return fmt.Errorf("cannot locate ulk source: %w\nSet ULK_SOURCE or use --source", err)
	}

	regPath := filepath.Join(sourceDir, "framework", "tools", "cli-registry.json")
	reg, err := registry.LoadCLIRegistry(regPath)
	if err != nil {
		return fmt.Errorf("cannot load cli-registry.json: %w", err)
	}

	// Priority filter
	tools := filterByPriority(reg, onlyRequired, withRecommended, installAll)
	if len(tools) == 0 {
		fmt.Println("No tools match the requested priority filter.")
		return nil
	}

	// Split into missing vs present
	var missing []registry.CLITool
	for _, t := range tools {
		if _, err := exec.LookPath(t.Command); err != nil {
			missing = append(missing, t)
		}
	}

	if len(missing) == 0 {
		fmt.Printf("All %d tools already installed.\n", len(tools))
		return nil
	}

	// Display missing tools
	fmt.Printf("Missing tools (%d/%d):\n\n", len(missing), len(tools))
	for _, t := range missing {
		installNote := installCmdFor(t)
		fmt.Printf("  ○  %-20s  [%s]  %s\n", t.Command, t.Priority, installNote)
	}
	fmt.Println()

	if !yes {
		fmt.Printf("Install all %d missing tools? [y/N] ", len(missing))
		scanner := bufio.NewScanner(os.Stdin)
		if !scanner.Scan() {
			return nil
		}
		answer := strings.TrimSpace(strings.ToLower(scanner.Text()))
		if answer != "y" && answer != "yes" {
			fmt.Println("Aborted.")
			return nil
		}
	}

	installed, failed := 0, 0
	for _, t := range missing {
		installCmd := installCmdFor(t)
		if installCmd == "" {
			fmt.Printf("  ○  %-20s  no install command for this platform\n", t.Command)
			continue
		}
		// Verified path: when the registry declares a SHA256 for this platform,
		// fetch the piped script ourselves, check its hash, and only then run it.
		if expectedHash := installSHA256For(t); expectedHash != "" {
			fmt.Printf("  installing %-16s … (verifying checksum)\n", t.Command)
			if err := verifiedInstall(installCmd, expectedHash); err != nil {
				fmt.Printf("  ✗  %-20s  %v\n", t.Command, err)
				failed++
			} else {
				fmt.Printf("  ✓  %-20s  checksum verified\n", t.Command)
				installed++
			}
			continue
		}
		if !installCmdAllowed(installCmd) {
			lead := "?"
			if fields := strings.Fields(installCmd); len(fields) > 0 {
				lead = fields[0]
			}
			fmt.Printf("  ✗  %-20s  refused: %q is not an allowed installer\n", t.Command, lead)
			failed++
			continue
		}
		fmt.Printf("  installing %-16s …\n", t.Command)
		if err := exec.Command("sh", "-c", installCmd).Run(); err != nil {
			fmt.Printf("  ✗  %-20s  %v\n", t.Command, err)
			failed++
		} else {
			fmt.Printf("  ✓  %-20s\n", t.Command)
			installed++
		}
	}

	fmt.Printf("\n%d installed · %d failed\n", installed, failed)
	if failed > 0 {
		return fmt.Errorf("%d installation(s) failed", failed)
	}
	return nil
}

// filterByPriority returns tools matching the requested priority level.
// Default (no flags): required + recommended.
func filterByPriority(reg *registry.CLIRegistry, onlyRequired, withRecommended, all bool) []registry.CLITool {
	if all {
		return reg.Tools
	}
	var out []registry.CLITool
	for _, t := range reg.Tools {
		switch {
		case onlyRequired && t.Priority == "required":
			out = append(out, t)
		case withRecommended && (t.Priority == "required" || t.Priority == "recommended"):
			out = append(out, t)
		case !onlyRequired && !withRecommended &&
			(t.Priority == "required" || t.Priority == "recommended"):
			out = append(out, t)
		}
	}
	return out
}

func installCmdFor(t registry.CLITool) string {
	if runtime.GOOS == "darwin" {
		return t.Install.MacOS
	}
	return t.Install.Linux
}

// allowedInstallers is the set of leading binaries an install recipe may start
// with. Install recipes are genuine shell one-liners (pipes, &&, sudo), so they
// must run through `sh -c`; we cannot drop the shell. This allowlist is
// defense-in-depth: it rejects a wholesale-tampered registry entry (e.g.
// "rm -rf /") while still permitting the legitimate package-manager recipes.
// It is not a complete injection guard — a recipe like "brew install x; evil"
// still passes the leading-token check, which is why the interactive
// confirmation in installMissingTools remains the second barrier.
var allowedInstallers = map[string]bool{
	"brew": true, "tap": true, "npm": true, "npx": true, "pnpm": true,
	"yarn": true, "pip": true, "pip3": true, "pipx": true, "uv": true,
	"cargo": true, "go": true, "gem": true, "bundle": true, "dotnet": true,
	"curl": true, "wget": true, "sh": true, "bash": true, "sudo": true,
	"apt": true, "apt-get": true, "snap": true, "port": true, "mas": true,
	"gh": true, "ollama": true,
}

// installCmdAllowed reports whether the recipe's leading token is a known
// installer. Empty recipes are rejected.
func installCmdAllowed(installCmd string) bool {
	fields := strings.Fields(installCmd)
	if len(fields) == 0 {
		return false
	}
	return allowedInstallers[fields[0]]
}

// installSHA256For returns the declared script checksum for the current
// platform, or "" when none is set.
func installSHA256For(t registry.CLITool) string {
	if runtime.GOOS == "darwin" {
		return t.Install.MacOSSHA256
	}
	return t.Install.LinuxSHA256
}

// parseCurlPipe matches a simple `curl [flags] <url> | sh|bash` recipe and
// returns the script URL and the interpreter. ok is false for anything more
// elaborate (extra args after the interpreter, && chains, sudo, non-curl
// fetchers) — those recipes cannot be safely verified by re-fetching a single
// URL, so the caller must reject them rather than fall back to blind exec.
func parseCurlPipe(recipe string) (scriptURL, interp string, ok bool) {
	left, right, found := strings.Cut(recipe, "|")
	if !found {
		return "", "", false
	}
	leftFields := strings.Fields(left)
	if len(leftFields) == 0 || leftFields[0] != "curl" {
		return "", "", false
	}
	for _, f := range leftFields[1:] {
		if strings.HasPrefix(f, "http://") || strings.HasPrefix(f, "https://") {
			scriptURL = f
		}
	}
	if scriptURL == "" {
		return "", "", false
	}
	rightFields := strings.Fields(right)
	if len(rightFields) != 1 {
		return "", "", false // trailing args (e.g. `sh -s -- ...`) → not verifiable
	}
	if rightFields[0] != "sh" && rightFields[0] != "bash" {
		return "", "", false
	}
	return scriptURL, rightFields[0], true
}

// verifiedInstall downloads the script piped by a `curl <url> | sh` recipe,
// checks its SHA256 against expectedHash, and only on a match feeds the
// verified bytes to the interpreter via stdin. A tampered or truncated script
// is rejected before a single line runs.
func verifiedInstall(recipe, expectedHash string) error {
	scriptURL, interp, ok := parseCurlPipe(recipe)
	if !ok {
		return fmt.Errorf("recipe not a verifiable `curl <url> | sh` pipe: %q", recipe)
	}

	resp, err := depHTTPClient.Get(scriptURL)
	if err != nil {
		return fmt.Errorf("fetch script: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("fetch script: HTTP %d from %s", resp.StatusCode, scriptURL)
	}
	script, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read script: %w", err)
	}

	sum := sha256.Sum256(script)
	actual := hex.EncodeToString(sum[:])
	if !strings.EqualFold(actual, expectedHash) {
		return fmt.Errorf("SHA256 mismatch — expected %s, got %s (refusing to run %s)",
			expectedHash, actual, scriptURL)
	}

	cmd := exec.Command(interp)
	cmd.Stdin = bytes.NewReader(script)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
