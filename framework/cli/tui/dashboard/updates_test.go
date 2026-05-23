package dashboard

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestUpdateCacheTTL(t *testing.T) {
	fresh := &updateStatus{CheckedAt: time.Now()}
	if fresh.stale() {
		t.Fatal("fresh entry should not be stale")
	}
	old := &updateStatus{CheckedAt: time.Now().Add(-2 * time.Hour)}
	if !old.stale() {
		t.Fatal("2h-old entry should be stale")
	}
}

func TestCacheRoundTrip(t *testing.T) {
	dir := t.TempDir()
	orig := cachePath
	cachePath = filepath.Join(dir, "update-cache.json")
	defer func() { cachePath = orig }()

	c := updateCache{
		Ulk: &updateStatus{
			HasUpdate: true, Current: "5.1.0", Latest: "5.2.0",
			CheckedAt: time.Now().Truncate(time.Second),
		},
		CLIs: map[string]*updateStatus{
			"gh": {HasUpdate: false, Current: "2.49.0", Latest: "2.49.0",
				CheckedAt: time.Now().Truncate(time.Second)},
		},
	}
	saveCache(c)

	loaded := loadCache()
	if loaded.Ulk == nil {
		t.Fatal("ulk entry missing after reload")
	}
	if !loaded.Ulk.HasUpdate {
		t.Error("HasUpdate should be true")
	}
	if loaded.Ulk.Latest != "5.2.0" {
		t.Errorf("expected latest 5.2.0, got %s", loaded.Ulk.Latest)
	}
	if loaded.CLIs["gh"] == nil {
		t.Fatal("gh CLI entry missing after reload")
	}
}

func TestUpdateStatusNoUpdate(t *testing.T) {
	s := &updateStatus{Current: "5.2.0", Latest: "5.2.0", CheckedAt: time.Now()}
	s.HasUpdate = s.Latest != "" && s.Latest != s.Current
	if s.HasUpdate {
		t.Error("same version should not flag update")
	}
}

func TestUpdateStatusHasUpdate(t *testing.T) {
	s := &updateStatus{Current: "5.1.0", Latest: "5.2.0", CheckedAt: time.Now()}
	s.HasUpdate = s.Latest != "" && s.Latest != s.Current
	if !s.HasUpdate {
		t.Error("different versions should flag update")
	}
}

func TestLoadCacheMissing(t *testing.T) {
	dir := t.TempDir()
	orig := cachePath
	cachePath = filepath.Join(dir, "nonexistent.json")
	defer func() { cachePath = orig }()

	c := loadCache()
	if c.CLIs == nil {
		t.Error("CLIs map should be initialized even on cache miss")
	}
}

func TestLoadCacheCorrupted(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "update-cache.json")
	_ = os.WriteFile(p, []byte("not json {{"), 0o644)

	orig := cachePath
	cachePath = p
	defer func() { cachePath = orig }()

	c := loadCache()
	if c.CLIs == nil {
		t.Error("CLIs map should be initialized on corrupted cache")
	}
}
