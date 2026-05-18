package installer

// Pedagogy carries the didactic content shown by `ulk install` so a user
// understands what a module does and why it matters — not just its name.
// Empty fields degrade gracefully: a surface simply renders nothing.
type Pedagogy struct {
	Why     string // what it is for — one short sentence
	Unlocks string // which agent/workflow it enables
	Without string // the cost of not having it
}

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
	pedagogy         Pedagogy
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
func (b base) Pedagogy() Pedagogy     { return b.pedagogy }
