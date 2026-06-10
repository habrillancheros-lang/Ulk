package cmd

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
)

// ── binaryAssetName ─────────────────────────────────────────────────────────

func TestBinaryAssetNameFormat(t *testing.T) {
	// goreleaser template: {{ .ProjectName }}_{{ .Os }}_{{ .Arch }}
	// → ulk_darwin_arm64.tar.gz (no version, lowercase OS, native arch)
	got := binaryAssetName("v6.4.2")
	expected := fmt.Sprintf("ulk_%s_%s", runtime.GOOS, runtime.GOARCH)
	if !strings.HasPrefix(got, expected) {
		t.Errorf("expected prefix %q, got %q", expected, got)
	}
}

func TestBinaryAssetNameExtension(t *testing.T) {
	got := binaryAssetName("v1.0.0")
	switch runtime.GOOS {
	case "windows":
		if !strings.HasSuffix(got, ".zip") {
			t.Errorf("expected .zip on windows, got %q", got)
		}
	default:
		if !strings.HasSuffix(got, ".tar.gz") {
			t.Errorf("expected .tar.gz, got %q", got)
		}
	}
}

// ── assetURL ────────────────────────────────────────────────────────────────

func TestAssetURLFound(t *testing.T) {
	rel := &ghRelease{
		TagName: "v1.0.0",
		Assets: []struct {
			Name               string `json:"name"`
			BrowserDownloadURL string `json:"browser_download_url"`
		}{
			{Name: "a.tar.gz", BrowserDownloadURL: "https://example.com/a.tar.gz"},
			{Name: "b.zip", BrowserDownloadURL: "https://example.com/b.zip"},
		},
	}
	if got := assetURL(rel, "b.zip"); got != "https://example.com/b.zip" {
		t.Errorf("expected b.zip url, got %q", got)
	}
}

func TestAssetURLNotFoundReturnsEmpty(t *testing.T) {
	rel := &ghRelease{TagName: "v1.0.0"}
	if got := assetURL(rel, "missing"); got != "" {
		t.Errorf("expected empty string for missing asset, got %q", got)
	}
}

// ── httpGet ─────────────────────────────────────────────────────────────────

func TestHTTPGet200(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("hello"))
	}))
	defer srv.Close()

	body, err := httpGet(srv.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(body) != "hello" {
		t.Errorf("expected 'hello', got %q", string(body))
	}
}

func TestHTTPGetNon200(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	_, err := httpGet(srv.URL)
	if err == nil {
		t.Fatal("expected error for HTTP 404")
	}
	if !strings.Contains(err.Error(), "404") {
		t.Errorf("error must mention status code, got %v", err)
	}
}

// ── fetchExpectedHash ───────────────────────────────────────────────────────

func TestFetchExpectedHashFromChecksumsFile(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(
			"abc123  ulk_1.0.0_Darwin_x86_64.tar.gz\n" +
				"def456  ulk_1.0.0_Linux_x86_64.tar.gz\n"))
	}))
	defer srv.Close()

	rel := &ghRelease{
		Assets: []struct {
			Name               string `json:"name"`
			BrowserDownloadURL string `json:"browser_download_url"`
		}{
			{Name: "checksums.txt", BrowserDownloadURL: srv.URL},
		},
	}
	hash, err := fetchExpectedHash(rel, "ulk_1.0.0_Darwin_x86_64.tar.gz")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if hash != "abc123" {
		t.Errorf("expected abc123, got %q", hash)
	}
}

func TestFetchExpectedHashNoChecksumsFile(t *testing.T) {
	rel := &ghRelease{} // no assets
	hash, err := fetchExpectedHash(rel, "anything")
	if err != nil {
		t.Fatalf("checksums.txt absent must NOT be an error, got %v", err)
	}
	if hash != "" {
		t.Errorf("expected empty hash when checksums.txt missing, got %q", hash)
	}
}

func TestFetchExpectedHashAssetNotListed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("abc123  some-other-asset.tar.gz\n"))
	}))
	defer srv.Close()

	rel := &ghRelease{
		Assets: []struct {
			Name               string `json:"name"`
			BrowserDownloadURL string `json:"browser_download_url"`
		}{
			{Name: "checksums.txt", BrowserDownloadURL: srv.URL},
		},
	}
	hash, err := fetchExpectedHash(rel, "missing-asset.tar.gz")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if hash != "" {
		t.Errorf("expected empty when asset not listed in checksums.txt, got %q", hash)
	}
}

// ── miroir self-hosted (releases.regrets.app) ───────────────────────────────

func TestReleasesBaseDefaultAndOverride(t *testing.T) {
	t.Setenv("ULK_RELEASES_URL", "")
	if got := releasesBase(); got != defaultReleasesBase {
		t.Fatalf("default base = %q, want %q", got, defaultReleasesBase)
	}
	t.Setenv("ULK_RELEASES_URL", "https://mirror.example.com/releases/")
	if got := releasesBase(); got != "https://mirror.example.com/releases" {
		t.Fatalf("override base = %q, want trailing slash trimmed", got)
	}
}

func TestFetchMirrorRelease(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest.json":
			_, _ = w.Write([]byte(`{"tag_name":"v9.9.9","assets":[{"name":"ulk_linux_amd64.tar.gz","browser_download_url":"https://mirror/v9.9.9/ulk_linux_amd64.tar.gz"}]}`))
		case "/v1.2.3/release.json":
			_, _ = w.Write([]byte(`{"tag_name":"v1.2.3","assets":[{"name":"checksums.txt","browser_download_url":"https://mirror/v1.2.3/checksums.txt"}]}`))
		case "/empty/release.json":
			_, _ = w.Write([]byte(`{"tag_name":"","assets":[]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Setenv("ULK_RELEASES_URL", srv.URL)

	rel, err := fetchMirrorRelease("")
	if err != nil {
		t.Fatalf("latest.json: %v", err)
	}
	if rel.TagName != "v9.9.9" || len(rel.Assets) != 1 {
		t.Fatalf("latest.json parsed wrong: %+v", rel)
	}

	rel, err = fetchMirrorRelease("v1.2.3")
	if err != nil {
		t.Fatalf("release.json: %v", err)
	}
	if rel.TagName != "v1.2.3" {
		t.Fatalf("specific version parsed wrong: %+v", rel)
	}

	if _, err = fetchMirrorRelease("empty"); err == nil {
		t.Fatal("empty manifest should be rejected (triggers GitHub fallback)")
	}
	if _, err = fetchMirrorRelease("missing"); err == nil {
		t.Fatal("404 should error (triggers GitHub fallback)")
	}
}
