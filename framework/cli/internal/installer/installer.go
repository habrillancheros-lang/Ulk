package installer

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/izo/ulk/internal/config"
)

// Options configures an installation run.
type Options struct {
	SourceDir string                   // ulk repo root
	ClaudeDir string                   // ~/.claude (target)
	Modules   map[string]ModuleState   // which modules to install
	DryRun    bool
	Progress  func(step, detail string) // optional UI callback
}

// Result summarises what was installed.
type Result struct {
	Commands int
	Agents   int
	Skills   int
}

// Installer orchestrates the installation.
type Installer struct {
	opts        Options
	commandsDir string
	agentsDir   string
	skillsDir   string
	result      Result
}

// New creates an Installer from opts.
func New(opts Options) *Installer {
	return &Installer{
		opts:        opts,
		commandsDir: filepath.Join(opts.ClaudeDir, "commands"),
		agentsDir:   filepath.Join(opts.ClaudeDir, "agents"),
		skillsDir:   filepath.Join(opts.ClaudeDir, "skills"),
	}
}

// Run executes the full installation and returns a summary.
// state.json is NOT written here — caller is responsible (write last, on success).
func (i *Installer) Run() (*Result, error) {
	if err := i.createDirs(); err != nil {
		return nil, fmt.Errorf("create dirs: %w", err)
	}
	if err := i.copyCommands(); err != nil {
		return nil, fmt.Errorf("commands: %w", err)
	}
	if err := i.copySubagents(); err != nil {
		return nil, fmt.Errorf("subagents: %w", err)
	}
	if err := i.copyUlkSkills(); err != nil {
		return nil, fmt.Errorf("ulk skills: %w", err)
	}
	if err := i.copyCommunitySkills(); err != nil {
		return nil, fmt.Errorf("community skills: %w", err)
	}
	if err := i.copyHookScripts(); err != nil {
		return nil, fmt.Errorf("hook scripts: %w", err)
	}
	if err := i.mergeHooks(); err != nil {
		return nil, fmt.Errorf("hooks: %w", err)
	}
	return &i.result, nil
}

func (i *Installer) progress(step, detail string) {
	if i.opts.Progress != nil {
		i.opts.Progress(step, detail)
	}
}

func (i *Installer) enabled(key string) bool {
	return i.opts.Modules[key].Enabled
}

// createDirs ensures ~/.claude/{commands,agents,skills} exist.
func (i *Installer) createDirs() error {
	for _, dir := range []string{i.commandsDir, i.agentsDir, i.skillsDir} {
		if err := i.mkdir(dir); err != nil {
			return err
		}
	}
	return nil
}

// copyCommands copies framework/commands → ~/.claude/commands/ulk/.
// Removes VPS subdir if the vps module is disabled.
func (i *Installer) copyCommands() error {
	src := filepath.Join(i.opts.SourceDir, "framework", "commands")
	dst := filepath.Join(i.commandsDir, "ulk")

	// Remove legacy dirs (woodman, wm, ulk-old)
	for _, legacy := range []string{"woodman", "wm", "ulk-old"} {
		i.removeAll(filepath.Join(i.commandsDir, legacy))
	}

	if err := i.copyDir(src, dst); err != nil {
		return err
	}
	if !i.enabled("vps") {
		i.removeAll(filepath.Join(dst, "vps"))
	}

	n, _ := countFiles(dst, ".md")
	i.result.Commands = n
	i.progress("Agents", fmt.Sprintf("%d commandes", n))
	return nil
}

// copySubagents copies .claude/agents/*.md → ~/.claude/agents/ulk-*.md.
func (i *Installer) copySubagents() error {
	src := filepath.Join(i.opts.SourceDir, ".claude", "agents")
	entries, err := os.ReadDir(src)
	if os.IsNotExist(err) {
		i.progress("Subagents", "0 memory agents")
		return nil
	}
	if err != nil {
		return err
	}
	n := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		dst := filepath.Join(i.agentsDir, "ulk-"+e.Name())
		i.removeAll(dst)
		if err := i.copyFile(filepath.Join(src, e.Name()), dst); err != nil {
			return err
		}
		n++
	}
	i.result.Agents = n
	i.progress("Subagents", fmt.Sprintf("%d memory agents", n))
	return nil
}

// copyUlkSkills copies framework/skills/*/ → ~/.claude/skills/ulk-*/.
func (i *Installer) copyUlkSkills() error {
	return i.copySkillDir(
		filepath.Join(i.opts.SourceDir, "framework", "skills"),
		"ulk-", "Skills ulk",
	)
}

// copyCommunitySkills installs optional community skill bundles.
func (i *Installer) copyCommunitySkills() error {
	cs := filepath.Join(i.opts.SourceDir, "framework", "community-skills")

	steps := []struct {
		key    string
		subdir string
		prefix string
		label  string
	}{
		{"context-audit", "context-audit", "context-audit", "context-audit"},
		{"figma-skills", "figma", "figma-", "Figma skills"},
		{"swift-skills", "swift", "swift-", "Swift skills"},
		{"flutter-skills", "flutter", "flutter-", "Flutter skills"},
		{"addy-skills", "addy", "addy-", "Addy skills"},
		{"a11y-skills", "a11y", "a11y-", "A11y skills"},
		{"obsidian-skills", "kepano", "kepano-", "Obsidian skills"},
		{"nothing-design", "nothing", "nothing-", "Nothing design"},
		{"cwb-app-icon", "cwb-app-icon", "cwb-app-icon", "cwb-app-icon"},
		{"hue-skill", "hue", "hue", "Hue skill"},
		{"logo-generator-skill", "logo-generator", "logo-generator", "Logo generator"},
		{"kami-skill", "kami", "kami", "Kami skill"},
		{"caveman-skill", "caveman/caveman-compress", "caveman-compress", "Caveman compress"},
		{"caveman-output-skill", "caveman/caveman-output", "caveman-output", "Caveman output"},
		{"symbols", "symbols", "symbols", "Symbols (LSP)"},
		{"architecture-diagram", "architecture-diagram", "architecture-diagram", "Architecture diagram"},
	}

	for _, s := range steps {
		if !i.enabled(s.key) {
			continue
		}
		src := filepath.Join(cs, s.subdir)
		if _, err := os.Stat(src); os.IsNotExist(err) {
			i.progress(s.label, "source introuvable — ignoré")
			continue
		}
		if err := i.copySkillDir(src, s.prefix, s.label); err != nil {
			return err
		}
		// a11y extras: references/ and scripts/
		if s.key == "a11y-skills" {
			for _, extra := range []string{"references", "scripts"} {
				extraSrc := filepath.Join(src, extra)
				if _, err := os.Stat(extraSrc); err == nil {
					i.copyDir(extraSrc, filepath.Join(i.skillsDir, extra))
				}
			}
		}
	}

	// CLI bundles: check binary availability, report missing (no file copy)
	for _, m := range All {
		if m.IsCLIBundle() {
			i.registerCLIBundle(m)
		}
	}

	return nil
}

// registerCLIBundle checks which CLIs of a bundle are present and reports the result.
func (i *Installer) registerCLIBundle(m Module) {
	if !i.enabled(m.Key) {
		return
	}
	var missing []string
	for _, cli := range m.CLIBundle {
		if _, err := exec.LookPath(cli.Binary); err != nil {
			missing = append(missing, cli.Binary)
		}
	}
	if len(missing) == 0 {
		i.progress(m.Label, fmt.Sprintf("all %d CLIs present", len(m.CLIBundle)))
	} else {
		i.progress(m.Label, fmt.Sprintf("%d/%d missing: %s",
			len(missing), len(m.CLIBundle), strings.Join(missing, ", ")))
	}
}

// copyHookScripts copies shell hook scripts and the statusline script to ~/.claude/hooks/.
func (i *Installer) copyHookScripts() error {
	hooksDir := filepath.Join(i.opts.ClaudeDir, "hooks")
	toolsHooks := filepath.Join(i.opts.SourceDir, "framework", "tools", "hooks")

	type scriptEntry struct {
		key string
		src string // relative to SourceDir
		dst string // relative to ClaudeDir
	}
	scripts := []scriptEntry{
		{"accountability", filepath.Join(toolsHooks, "log-accountability.sh"), filepath.Join(hooksDir, "log-accountability.sh")},
		{"context-mode", filepath.Join(toolsHooks, "context-mode.sh"), filepath.Join(hooksDir, "context-mode.sh")},
		{"refusal-scope", filepath.Join(toolsHooks, "refusal-scope.sh"), filepath.Join(hooksDir, "refusal-scope.sh")},
		{"sentinel", filepath.Join(toolsHooks, "sentinel.sh"), filepath.Join(hooksDir, "sentinel.sh")},
		{"cli-telemetry", filepath.Join(toolsHooks, "log-cli-usage.sh"), filepath.Join(hooksDir, "log-cli-usage.sh")},
		{"statusline", filepath.Join(i.opts.SourceDir, "framework", "tools", "statusline.sh"), filepath.Join(i.opts.ClaudeDir, "statusline-command.sh")},
	}

	for _, s := range scripts {
		if !i.enabled(s.key) {
			continue
		}
		if _, err := os.Stat(s.src); os.IsNotExist(err) {
			i.progress(s.key, "script introuvable — ignoré")
			continue
		}
		if i.opts.DryRun {
			i.progress(s.key, "[dry-run] copy script")
			continue
		}
		if err := i.mkdir(filepath.Dir(s.dst)); err != nil {
			return fmt.Errorf("mkdir hooks: %w", err)
		}
		if err := copyFileExecutable(s.src, s.dst); err != nil {
			return fmt.Errorf("copy %s: %w", filepath.Base(s.src), err)
		}
		i.progress(s.key, "script installé → "+s.dst)
	}
	return nil
}

// mergeHooks merges hook JSON files for enabled hook modules.
func (i *Installer) mergeHooks() error {
	hookModules := []struct {
		key      string
		filename string
		label    string
	}{
		{"memory-loop", "memory-loop.json", "Memory loop"},
		{"xavier-hook", "xavier-session-check.json", "Xavier hook"},
		{"cli-telemetry", "cli-telemetry.json", "CLI telemetry"},
		{"accountability", "accountability.json", "Accountability"},
		{"context-mode", "context-mode.json", "Context Mode"},
		{"refusal-scope", "refusal-scope.json", "Refusal scope"},
		{"sentinel", "sentinel.json", "Sentinel"},
	}
	settings := filepath.Join(i.opts.ClaudeDir, "settings.json")
	hooksDir := filepath.Join(i.opts.SourceDir, ".claude", "hooks-examples")

	for _, h := range hookModules {
		if !i.enabled(h.key) {
			continue
		}
		src := filepath.Join(hooksDir, h.filename)
		if _, err := os.Stat(src); os.IsNotExist(err) {
			i.progress(h.label, "fixture introuvable — ignoré")
			continue
		}
		if i.opts.DryRun {
			i.progress(h.label, "[dry-run] merge hooks")
			continue
		}
		if err := config.MergeHooks(src, settings); err != nil {
			return fmt.Errorf("merge %s: %w", h.filename, err)
		}
		i.progress(h.label, "hooks fusionnés dans settings.json")
	}
	return nil
}

// copySkillDir copies every SKILL.md-bearing subdir of src into skillsDir with prefix.
// If src itself has a SKILL.md, it is copied as a single skill (not iterated).
func (i *Installer) copySkillDir(src, prefix, label string) error {
	// Single-skill case (e.g. context-audit, cwb-app-icon)
	if _, err := os.Stat(filepath.Join(src, "SKILL.md")); err == nil {
		name := filepath.Base(src)
		dst := filepath.Join(i.skillsDir, prefix+name)
		if prefix == name { // prefix already is the full name (context-audit, cwb-app-icon)
			dst = filepath.Join(i.skillsDir, prefix)
		}
		i.removeAll(dst)
		if err := i.copyDir(src, dst); err != nil {
			return err
		}
		i.result.Skills++
		i.progress(label, "1 skill")
		return nil
	}

	// Multi-skill dir: iterate subdirs
	entries, err := os.ReadDir(src)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	n := 0
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		skillSrc := filepath.Join(src, e.Name())
		if _, err := os.Stat(filepath.Join(skillSrc, "SKILL.md")); os.IsNotExist(err) {
			continue
		}
		dst := filepath.Join(i.skillsDir, prefix+e.Name())
		i.removeAll(dst)
		if err := i.copyDir(skillSrc, dst); err != nil {
			return err
		}
		n++
	}
	i.result.Skills += n
	i.progress(label, fmt.Sprintf("%d skills", n))
	return nil
}

// --- filesystem helpers ---

func (i *Installer) mkdir(path string) error {
	if i.opts.DryRun {
		return nil
	}
	return os.MkdirAll(path, 0755)
}

func (i *Installer) removeAll(path string) {
	if i.opts.DryRun {
		return
	}
	os.RemoveAll(path)
}

func (i *Installer) copyDir(src, dst string) error {
	if i.opts.DryRun {
		return nil
	}
	return copyDirFS(src, dst)
}

func (i *Installer) copyFile(src, dst string) error {
	if i.opts.DryRun {
		return nil
	}
	return copyFileFS(src, dst)
}

func copyDirFS(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, info.Mode())
		}
		return copyFileFS(path, target)
	})
}

func copyFileExecutable(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

func copyFileFS(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

func countFiles(dir, ext string) (int, error) {
	n := 0
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		if strings.HasSuffix(path, ext) {
			n++
		}
		return nil
	})
	return n, err
}
