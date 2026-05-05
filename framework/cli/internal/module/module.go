// Package module defines the Module interface and Registry for ulk installable modules.
// Each module knows how to install, uninstall and verify itself.
package module

// InstallOptions carries context for an Install call.
type InstallOptions struct {
	SourceDir string
	ClaudeDir string
	DryRun    bool
	Progress  func(step, detail string)
}

// UninstallOptions carries context for an Uninstall call.
type UninstallOptions struct {
	ClaudeDir string
	DryRun    bool
}

// VerifyOptions carries context for a Verify call.
type VerifyOptions struct {
	ClaudeDir string
}

// VerifyResult reports the outcome of a Verify call.
type VerifyResult struct {
	OK      bool
	Missing []string
	Extra   []string
}

// Module is the interface all ulk installable modules must satisfy.
type Module interface {
	// Key is the state.json identifier (e.g. "figma-skills").
	Key() string
	// Flag is the CLI flag that enables this module (e.g. "--with-figma-skills").
	Flag() string
	// Label is the human-readable display name shown in the TUI.
	Label() string
	// Description is a one-line description shown in the TUI on hover.
	Description() string
	// IsDefault reports whether this module is enabled on a fresh install.
	IsDefault() bool
	// IsExperimental reports whether this module is marked experimental.
	IsExperimental() bool
	// Dependencies returns the keys of modules that must be enabled first.
	Dependencies() []string
	// RemoveGlobs lists paths relative to ~/.claude/ to delete on uninstall.
	RemoveGlobs() []string
}

// Registry is an ordered, keyed collection of Modules.
type Registry struct {
	byKey map[string]Module
	all   []Module
}

// NewRegistry creates an empty Registry.
func NewRegistry() *Registry {
	return &Registry{byKey: make(map[string]Module)}
}

// Register adds a module to the registry. Panics on duplicate key.
func (r *Registry) Register(m Module) {
	if _, exists := r.byKey[m.Key()]; exists {
		panic("module: duplicate key " + m.Key())
	}
	r.byKey[m.Key()] = m
	r.all = append(r.all, m)
}

// All returns all registered modules in insertion order.
func (r *Registry) All() []Module { return r.all }

// ByKey returns the module with the given key, or (nil, false) if not found.
func (r *Registry) ByKey(key string) (Module, bool) {
	m, ok := r.byKey[key]
	return m, ok
}

// ByFlag returns the module with the given CLI flag, or (nil, false).
func (r *Registry) ByFlag(flag string) (Module, bool) {
	for _, m := range r.all {
		if m.Flag() == flag {
			return m, true
		}
	}
	return nil, false
}

// Defaults returns all modules that are enabled by default.
func (r *Registry) Defaults() []Module {
	var out []Module
	for _, m := range r.all {
		if m.IsDefault() {
			out = append(out, m)
		}
	}
	return out
}

// DefaultStateMap returns a key→enabled map initialized to each module's default.
// Compatible with installer.DefaultModuleStates shape.
func (r *Registry) DefaultStateMap() map[string]bool {
	m := make(map[string]bool, len(r.all))
	for _, mod := range r.all {
		m[mod.Key()] = mod.IsDefault()
	}
	return m
}
