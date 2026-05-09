package main

import "testing"

// TestMainPackageBuilds is a placeholder test in the root package.
// Without it, `go test -coverpkg=./... -coverprofile=...` invokes the
// `covdata` Go tool to merge counters for the empty package and exits 1
// with `go: no such tool "covdata"` even when all tests pass.
// See coverage gate in .github/workflows/test.yml.
func TestMainPackageBuilds(t *testing.T) {
	// Sanity: this file existing keeps the root package non-empty for the
	// coverage tool. main() is exercised by integration tests in cmd/.
}
