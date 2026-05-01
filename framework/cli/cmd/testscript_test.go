package cmd_test

import (
	"os"
	"testing"

	ulkcmd "github.com/izo/ulk/cmd"
	"github.com/rogpeppe/go-internal/testscript"
)

// TestMain registers the ulk binary for testscript E2E tests.
// When the test binary is invoked with argv[0]=="ulk" by testscript,
// Execute() runs instead of the test suite.
func TestMain(m *testing.M) {
	os.Exit(testscript.RunMain(m, map[string]func() int{
		"ulk": func() int {
			ulkcmd.Execute()
			return 0
		},
	}))
}

func TestScript(t *testing.T) {
	testscript.Run(t, testscript.Params{
		Dir: "testdata",
		Setup: func(e *testscript.Env) error {
			e.Setenv("CLAUDE_DIR", e.WorkDir+"/.claude")
			return nil
		},
	})
}
