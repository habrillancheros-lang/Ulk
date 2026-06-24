package installer

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// fsSkillDir copies a community-skills source dir into skillsDir.
// If src contains SKILL.md directly it is treated as a single skill;
// otherwise every SKILL.md-bearing subdir is installed individually.
func fsSkillDir(ctx *Context, src, prefix, label string) error {
	// Single-skill case (e.g. context-audit, cwb-app-icon)
	if _, err := os.Stat(filepath.Join(src, "SKILL.md")); err == nil {
		name := filepath.Base(src)
		dst := filepath.Join(ctx.SkillsDir, prefix+name)
		if prefix == name { // prefix already is the full name — avoid doubling
			dst = filepath.Join(ctx.SkillsDir, prefix)
		}
		_ = fsRemoveAll(dst, ctx.DryRun) // best-effort during (un)install
		if err := fsCopyDir(src, dst, ctx.DryRun); err != nil {
			return err
		}
		ctx.Result.Skills++
		ctx.progress(label, "1 skill")
		return nil
	}

	// Multi-skill dir: install each SKILL.md-bearing subdir
	entries, err := os.ReadDir(src)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	n := 0
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		skillSrc := filepath.Join(src, e.Name())
		if _, err := os.Stat(filepath.Join(skillSrc, "SKILL.md")); os.IsNotExist(err) {
			continue
		}
		dst := filepath.Join(ctx.SkillsDir, prefix+e.Name())
		_ = fsRemoveAll(dst, ctx.DryRun) // best-effort during (un)install
		if err := fsCopyDir(skillSrc, dst, ctx.DryRun); err != nil {
			return err
		}
		n++
	}
	ctx.Result.Skills += n
	ctx.progress(label, fmt.Sprintf("%d skills", n))
	return nil
}

func fsCopyDir(src, dst string, dryRun bool) error {
	if dryRun {
		return nil
	}
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, info.Mode())
		}
		return fsCopyFile(path, target)
	})
}

func fsCopyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

func fsMkdir(path string, dryRun bool) error {
	if dryRun {
		return nil
	}
	return os.MkdirAll(path, 0755)
}

func fsRemoveAll(path string, dryRun bool) error {
	if dryRun {
		return nil
	}
	return os.RemoveAll(path)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func fsCountFiles(dir, ext string) (int, error) {
	n := 0
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		if strings.HasSuffix(path, ext) {
			n++
		}
		return nil
	})
	return n, err
}
