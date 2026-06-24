package installer

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Options configures an installation run.
type Options struct {
	SourceDir    string          // ulk repo root
	ClaudeDir    string          // ~/.claude (target)
	Modules      map[string]bool // which modules to install
	DryRun       bool
	Progress     func(step, detail string)         // optional UI callback (one line per module)
	ProgressTool func(tool, status, detail string) // optional per-item callback (e.g. each tool in a bundle)
}

// Result summarises what was installed.
type Result struct {
	Commands int
	Agents   int
	Skills   int
	Tools    []ToolOutcome // per-tool outcome from bundle modules; empty if no bundle ran
}

// ToolOutcome records what happened to one CLI tool while running a bundle
// module. Aggregated across all bundles in a single install run so the final
// recap can group them by status without re-traversing per-bundle state.
type ToolOutcome struct {
	Bundle string // bundle key (e.g. "container-clis")
	Tool   string // command name (e.g. "docker")
	Status string // "installed", "skipped", "failed"
	Detail string // reason: "already present" | "no install recipe for this OS" | error msg
	Recipe string // install command to retry (populated for failed tools)
}

// Installer orchestrates the installation.
type Installer struct {
	opts        Options
	commandsDir string
	agentsDir   string
	skillsDir   string
	hooksDir    string
	result      Result
}

// New creates an Installer from opts.
func New(opts Options) *Installer {
	return &Installer{
		opts:        opts,
		commandsDir: filepath.Join(opts.ClaudeDir, "commands"),
		agentsDir:   filepath.Join(opts.ClaudeDir, "agents"),
		skillsDir:   filepath.Join(opts.ClaudeDir, "skills"),
		hooksDir:    filepath.Join(opts.ClaudeDir, "hooks"),
	}
}

// Run executes the full installation and returns a summary.
// state.json is NOT written here — caller is responsible (write last, on success).
func (i *Installer) Run() (*Result, error) {
	i.compileAgents()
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

	ctx := &Context{
		SourceDir:    i.opts.SourceDir,
		ClaudeDir:    i.opts.ClaudeDir,
		SkillsDir:    i.skillsDir,
		HooksDir:     i.hooksDir,
		DryRun:       i.opts.DryRun,
		Progress:     i.opts.Progress,
		ProgressTool: i.opts.ProgressTool,
		Result:       &i.result,
	}
	for _, m := range All {
		if !i.enabled(m.Key()) {
			continue
		}
		if err := m.Install(ctx); err != nil {
			return nil, fmt.Errorf("%s: %w", m.Key(), err)
		}
	}

	return &i.result, nil
}

func (i *Installer) progress(step, detail string) {
	if i.opts.Progress != nil {
		i.opts.Progress(step, detail)
	}
}

func (i *Installer) enabled(key string) bool {
	return i.opts.Modules[key]
}

// createDirs ensures ~/.claude/{commands,agents,skills,hooks} exist.
func (i *Installer) createDirs() error {
	for _, dir := range []string{i.commandsDir, i.agentsDir, i.skillsDir, i.hooksDir} {
		if err := fsMkdir(dir, i.opts.DryRun); err != nil {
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
		_ = fsRemoveAll(filepath.Join(i.commandsDir, legacy), i.opts.DryRun) // best-effort cleanup
	}

	if err := fsCopyDir(src, dst, i.opts.DryRun); err != nil {
		return err
	}
	if !i.enabled("vps") {
		_ = fsRemoveAll(filepath.Join(dst, "vps"), i.opts.DryRun) // best-effort cleanup
	}

	n, _ := fsCountFiles(dst, ".md")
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
		if i.opts.DryRun {
			continue
		}
		dst := filepath.Join(i.agentsDir, "ulk-"+e.Name())
		_ = fsRemoveAll(dst, i.opts.DryRun) // best-effort during (un)install
		if err := fsCopyFile(filepath.Join(src, e.Name()), dst); err != nil {
			return err
		}
		n++
	}
	i.result.Agents = n
	i.progress("Subagents", fmt.Sprintf("%d memory agents", n))
	return nil
}

// compileAgents regenerates ~/.claude/commands/ulk/ from framework/agents/ via
// generate-commands.cjs. Fail-soft: missing node or missing script → warning only.
func (i *Installer) compileAgents() {
	node, err := exec.LookPath("node")
	if err != nil {
		i.progress("Agents", "node introuvable — génération skippée")
		return
	}
	script := filepath.Join(i.opts.SourceDir, "framework", "cheatheet", "generate-commands.cjs")
	if !fileExists(script) {
		return
	}
	cmd := exec.Command(node, script)
	cmd.Dir = i.opts.SourceDir
	if out, err := cmd.CombinedOutput(); err != nil {
		i.progress("Agents", "génération échouée: "+strings.TrimSpace(string(out)))
	} else {
		i.progress("Agents", "commandes régénérées")
	}
}

// copyUlkSkills copies internal skills from framework/skills/ → ~/.claude/skills/ulk-*/.
// Only skills without an external source are kept here (currently: cli-productivity).
// External skills are declared in framework/skills-sources.json and fetched via `ulk skills update`.
func (i *Installer) copyUlkSkills() error {
	src := filepath.Join(i.opts.SourceDir, "framework", "skills")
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
		if !fileExists(filepath.Join(skillSrc, "SKILL.md")) {
			continue
		}
		dst := filepath.Join(i.skillsDir, "ulk-"+e.Name())
		_ = fsRemoveAll(dst, i.opts.DryRun) // best-effort during (un)install
		if err := fsCopyDir(skillSrc, dst, i.opts.DryRun); err != nil {
			return err
		}
		n++
	}
	i.result.Skills += n
	i.progress("Skills ulk", fmt.Sprintf("%d skills", n))
	return nil
}
