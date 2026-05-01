package module

import "testing"

// stub implements Module for testing.
type stub struct {
	key, flag, label, desc string
	isDefault, isExp       bool
	deps, globs            []string
}

func (s stub) Key() string            { return s.key }
func (s stub) Flag() string           { return s.flag }
func (s stub) Label() string          { return s.label }
func (s stub) Description() string    { return s.desc }
func (s stub) IsDefault() bool        { return s.isDefault }
func (s stub) IsExperimental() bool   { return s.isExp }
func (s stub) Dependencies() []string { return s.deps }
func (s stub) RemoveGlobs() []string  { return s.globs }

func newStub(key, flag string, isDefault bool) stub {
	return stub{key: key, flag: flag, label: key, desc: key, isDefault: isDefault}
}

func TestRegistryRegisterAndAll(t *testing.T) {
	r := NewRegistry()
	r.Register(newStub("a", "--with-a", true))
	r.Register(newStub("b", "--with-b", false))

	if got := len(r.All()); got != 2 {
		t.Errorf("All(): got %d, want 2", got)
	}
}

func TestRegistryByKey(t *testing.T) {
	r := NewRegistry()
	r.Register(newStub("figma", "--with-figma", true))

	m, ok := r.ByKey("figma")
	if !ok || m.Key() != "figma" {
		t.Error("ByKey: expected to find figma")
	}
	_, ok = r.ByKey("nonexistent")
	if ok {
		t.Error("ByKey: expected false for nonexistent key")
	}
}

func TestRegistryByFlag(t *testing.T) {
	r := NewRegistry()
	r.Register(newStub("vps", "--with-vps", false))

	m, ok := r.ByFlag("--with-vps")
	if !ok || m.Key() != "vps" {
		t.Error("ByFlag: expected to find vps")
	}
	_, ok = r.ByFlag("--unknown")
	if ok {
		t.Error("ByFlag: expected false for unknown flag")
	}
}

func TestRegistryDefaults(t *testing.T) {
	r := NewRegistry()
	r.Register(newStub("a", "--with-a", true))
	r.Register(newStub("b", "--with-b", false))
	r.Register(newStub("c", "--with-c", true))

	defs := r.Defaults()
	if len(defs) != 2 {
		t.Errorf("Defaults(): got %d, want 2", len(defs))
	}
	for _, m := range defs {
		if !m.IsDefault() {
			t.Errorf("Defaults() returned non-default module %q", m.Key())
		}
	}
}

func TestRegistryDefaultStateMap(t *testing.T) {
	r := NewRegistry()
	r.Register(newStub("a", "--with-a", true))
	r.Register(newStub("b", "--with-b", false))

	sm := r.DefaultStateMap()
	if !sm["a"] {
		t.Error("DefaultStateMap: a should be true")
	}
	if sm["b"] {
		t.Error("DefaultStateMap: b should be false")
	}
}

func TestRegistryDuplicatePanics(t *testing.T) {
	r := NewRegistry()
	r.Register(newStub("dup", "--with-dup", false))
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic on duplicate Register")
		}
	}()
	r.Register(newStub("dup", "--with-dup", false))
}

func TestInsertionOrder(t *testing.T) {
	r := NewRegistry()
	keys := []string{"z", "a", "m"}
	for _, k := range keys {
		r.Register(newStub(k, "--with-"+k, false))
	}
	all := r.All()
	for i, k := range keys {
		if all[i].Key() != k {
			t.Errorf("insertion order: got %q at %d, want %q", all[i].Key(), i, k)
		}
	}
}
