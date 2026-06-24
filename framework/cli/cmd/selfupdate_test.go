package cmd

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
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

// ── verifyChecksum (fail-closed, CWE-494) ───────────────────────────────────

func TestVerifyChecksumFailsClosedWithoutHash(t *testing.T) {
	if err := verifyChecksum([]byte("payload"), "", false); err == nil {
		t.Fatal("expected fail-closed error when checksum is unavailable")
	}
}

func TestVerifyChecksumAllowUnverifiedOptOut(t *testing.T) {
	if err := verifyChecksum([]byte("payload"), "", true); err != nil {
		t.Fatalf("--allow-unverified must skip verification, got %v", err)
	}
}

func TestVerifyChecksumMatch(t *testing.T) {
	data := []byte("payload")
	sum := sha256.Sum256(data)
	if err := verifyChecksum(data, hex.EncodeToString(sum[:]), false); err != nil {
		t.Fatalf("expected nil on matching checksum, got %v", err)
	}
}

func TestVerifyChecksumMismatch(t *testing.T) {
	if err := verifyChecksum([]byte("payload"), "deadbeef", false); err == nil {
		t.Fatal("expected error on checksum mismatch")
	}
}

// ── extractBinary (path traversal, CWE-22) ──────────────────────────────────

func TestExtractBinarySkipsPathTraversal(t *testing.T) {
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)
	entries := []struct{ name, body string }{
		{"../../etc/ulk", "evil"},      // traversal entry must be skipped
		{"ulk_darwin_arm64/ulk", "ok"}, // legit nested binary
	}
	for _, e := range entries {
		if err := tw.WriteHeader(&tar.Header{Name: e.name, Mode: 0o755, Size: int64(len(e.body))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(e.body)); err != nil {
			t.Fatal(err)
		}
	}
	tw.Close()
	gw.Close()

	got, err := extractBinary(buf.Bytes(), "ulk")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(got) != "ok" {
		t.Fatalf("traversal entry leaked — expected legit binary 'ok', got %q", got)
	}
}
