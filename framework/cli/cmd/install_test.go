package cmd

import (
	"testing"

	"github.com/izo/ulk/internal/installer"
)

func newTestState() *installer.State {
	return installer.NewState("5.0.0", "/tmp/.claude")
}

func TestApplyFlagsEnablesModules(t *testing.T) {
	state := newTestState()
	flags := installFlags{withVPS: true, withMemoryLoop: true, withXavier: true}
	applyFlags(flags, state)

	for _, key := range []string{"vps", "memory-loop", "xavier-hook"} {
		if !state.IsEnabled(key) {
			t.Errorf("%s should be enabled after applyFlags", key)
		}
	}
}

func TestApplyFlagsIsAdditive(t *testing.T) {
	state := newTestState()
	// figma-skills is enabled by default — applyFlags should not disable it
	state.SetEnabled("figma-skills", true)
	applyFlags(installFlags{}, state) // no flags set
	if !state.IsEnabled("figma-skills") {
		t.Error("applyFlags should not disable already-enabled modules")
	}
}

func TestApplyProfileWeb(t *testing.T) {
	state := newTestState()
	applyProfile("web", state)
	if state.IsEnabled("swift-skills") {
		t.Error("swift-skills should be disabled for profile=web")
	}
	if state.IsEnabled("flutter-skills") {
		t.Error("flutter-skills should be disabled for profile=web")
	}
}

func TestApplyProfileFull(t *testing.T) {
	state := newTestState()
	applyProfile("full", state)
	for _, key := range []string{"figma-skills", "swift-skills", "flutter-skills"} {
		if !state.IsEnabled(key) {
			t.Errorf("%s should be enabled for profile=full", key)
		}
	}
}

func TestApplyProfileIOS(t *testing.T) {
	state := newTestState()
	applyProfile("ios", state)
	if !state.IsEnabled("swift-skills") {
		t.Error("swift-skills should be enabled for profile=ios")
	}
	if state.IsEnabled("flutter-skills") {
		t.Error("flutter-skills should be disabled for profile=ios")
	}
}

func TestApplyProfileMobile(t *testing.T) {
	state := newTestState()
	applyProfile("mobile", state)
	if !state.IsEnabled("swift-skills") {
		t.Error("swift-skills should be enabled for profile=mobile")
	}
	if !state.IsEnabled("flutter-skills") {
		t.Error("flutter-skills should be enabled for profile=mobile")
	}
}

func TestIsSourceDir(t *testing.T) {
	// The test binary is built inside framework/cli — its parent is the repo root
	// We can't reliably test the real repo path in unit tests, so we test the negative case.
	if isSourceDir("/tmp/nonexistent-ulk-dir") {
		t.Error("nonexistent dir should not be a valid source dir")
	}
}

func TestResolveSourceDirEnv(t *testing.T) {
	t.Setenv("ULK_SOURCE", "/tmp/nonexistent")
	_, err := resolveSourceDir("")
	if err == nil {
		t.Error("expected error for non-existent ULK_SOURCE dir")
	}
}
