// Package assets provides the embedded ulk source tree bundled into the binary.
// In development builds, the source is read from disk (faster iteration).
// In release builds, goreleaser copies framework/{agents,community-skills,hooks,commands}
// into this package before compiling, making the binary fully self-contained.
package assets

import (
	"embed"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

//go:embed agents skills community-skills hooks commands
var Embedded embed.FS

// IsPopulated reports whether the embedded tree contains real content
// (as opposed to the placeholder .keep files inserted for dev builds).
func IsPopulated() bool {
	entries, err := fs.ReadDir(Embedded, "agents")
	if err != nil {
		return false
	}
	// Populated if there is at least one .md file
	for _, e := range entries {
		if filepath.Ext(e.Name()) == ".md" {
			return true
		}
	}
	return false
}

// ExtractTo copies the embedded tree into dir, creating the directory structure
// mirror. Returns the path of the extracted root (dir itself).
func ExtractTo(dir string) error {
	return fs.WalkDir(Embedded, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(dir, path)
		if d.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		// Skip release-build placeholders
		if filepath.Base(path) == "PLACEHOLDER" {
			return nil
		}
		return copyEmbedFile(Embedded, path, target)
	})
}

func copyEmbedFile(fsys embed.FS, src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	r, err := fsys.Open(src)
	if err != nil {
		return err
	}
	defer r.Close()

	w, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("create %s: %w", dst, err)
	}
	defer w.Close()

	_, err = io.Copy(w, r)
	return err
}
