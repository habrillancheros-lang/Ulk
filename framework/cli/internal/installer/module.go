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
	Category() string // TUI grouping
	Install(ctx *Context) error
	Uninstall(ctx *Context) error
}

// Context carries runtime parameters to each module's Install/Uninstall.
type Context struct {
	SourceDir string // ulk repo root
	ClaudeDir string // ~/.claude
	SkillsDir string // ~/.claude/skills
	HooksDir  string // ~/.claude/hooks
	DryRun    bool
	Progress  func(step, detail string)
	Result    *Result
}

func (ctx *Context) progress(step, detail string) {
	if ctx.Progress != nil {
		ctx.Progress(step, detail)
	}
}
