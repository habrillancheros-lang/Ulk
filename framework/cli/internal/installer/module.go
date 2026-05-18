package installer

// Installable is the common interface for all ulk modules.
type Installable interface {
	Key() string
	Flag() string
	Label() string
	Description() string
	EnabledByDefault() bool
	Experimental() bool
	DependsOn() []string
	RemoveGlobs() []string
	Category() string   // TUI grouping
	Pedagogy() Pedagogy // didactic content for `ulk install`
	Install(ctx *Context) error
	Uninstall(ctx *Context) error
}

// Context carries runtime parameters to each module's Install/Uninstall.
type Context struct {
	SourceDir    string // ulk repo root
	ClaudeDir    string // ~/.claude
	SkillsDir    string // ~/.claude/skills
	HooksDir     string // ~/.claude/hooks
	DryRun       bool
	Progress     func(step, detail string)
	ProgressTool func(tool, status, detail string) // optional per-item progress (e.g. one tool inside a bundle)
	Result       *Result
}

func (ctx *Context) progress(step, detail string) {
	if ctx.Progress != nil {
		ctx.Progress(step, detail)
	}
}

// progressTool reports a per-item event under the current step. No-op when
// the host UI does not provide a callback (e.g. headless tests).
func (ctx *Context) progressTool(tool, status, detail string) {
	if ctx.ProgressTool != nil {
		ctx.ProgressTool(tool, status, detail)
	}
}
