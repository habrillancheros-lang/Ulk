package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

// TestExportCopyFile_SelfCopyPreservesContent guards against issue #187:
// when src and dst resolve to the same path (export run from the repo root),
// the copy must be a no-op and MUST NOT truncate the file to 0 bytes.
func TestExportCopyFile_SelfCopyPreservesContent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bruce.md")
	content := "# bruce\n\nProduct Manager orchestrator.\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("setup: %v", err)
	}

	// Same path as src and dst — the self-copy case.
	if err := exportCopyFile(path, path); err != nil {
		t.Fatalf("exportCopyFile self-copy returned error: %v", err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if string(got) != content {
		t.Errorf("self-copy corrupted file: got %q (len %d), want %q", got, len(got), content)
	}
}

// TestExportCopyFile_DistinctPathsCopies verifies the normal copy path still works.
func TestExportCopyFile_DistinctPathsCopies(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src", "bruce.md")
	dst := filepath.Join(dir, "dst", "bruce.md")
	content := "# bruce\n\ncontent\n"
	if err := os.MkdirAll(filepath.Dir(src), 0755); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if err := os.WriteFile(src, []byte(content), 0644); err != nil {
		t.Fatalf("setup: %v", err)
	}

	if err := exportCopyFile(src, dst); err != nil {
		t.Fatalf("exportCopyFile returned error: %v", err)
	}

	got, err := os.ReadFile(dst)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if string(got) != content {
		t.Errorf("copy mismatch: got %q, want %q", got, content)
	}
}
