package installer

// base holds common metadata fields shared by all module types.
// Embed it in concrete module structs to satisfy the Installable interface
// for the accessor methods; Install and Uninstall must still be implemented.
type base struct {
	key              string
	flag             string
	label            string
	description      string
	enabledByDefault bool
	experimental     bool
	dependsOn        []string
	removeGlobs      []string
	category         string // TUI grouping: skills|infra|skills-opt|hooks|tools|clis
}

func (b base) Key() string            { return b.key }
func (b base) Flag() string           { return b.flag }
func (b base) Label() string          { return b.label }
func (b base) Description() string    { return b.description }
func (b base) EnabledByDefault() bool { return b.enabledByDefault }
func (b base) Experimental() bool     { return b.experimental }
func (b base) DependsOn() []string    { return b.dependsOn }
func (b base) RemoveGlobs() []string  { return b.removeGlobs }
func (b base) Category() string       { return b.category }
