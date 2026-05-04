package installer

// NoopModule satisfies Installable for modules whose install logic lives
// outside the module system (e.g. vps handled in copyCommands, managed-agents
// handled in cmd/install.go). Install and Uninstall are deliberate no-ops.
type NoopModule struct {
	base
}

func (m *NoopModule) Install(_ *Context) error   { return nil }
func (m *NoopModule) Uninstall(_ *Context) error { return nil }
