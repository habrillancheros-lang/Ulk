package cmd

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
)

var selfUpdateCmd = &cobra.Command{
	Use:   "self-update",
	Short: "Update the ulk binary to the latest release",
	Long: `self-update downloads the latest release binary from the self-hosted
mirror (releases.regrets.app, override with ULK_RELEASES_URL) and falls back
to GitHub Releases, verifies the SHA256 checksum, and replaces the running
binary atomically.

The current state.json is preserved.`,
	RunE: runSelfUpdate,
}

func init() {
	f := selfUpdateCmd.Flags()
	f.Bool("check", false, "Check for updates without applying them")
	f.String("version", "", "Install a specific version (e.g. v5.1.0)")
	rootCmd.AddCommand(selfUpdateCmd)
}

const ulkReleasesAPI = "https://api.github.com/repos/izo/ulk/releases/latest"

// defaultReleasesBase is the self-hosted distribution mirror (OPS-SELF-HOST-BINARIES).
// release.sh publishes latest.json / <tag>/release.json there in the ghRelease shape.
const defaultReleasesBase = "https://releases.regrets.app"

func releasesBase() string {
	if v := os.Getenv("ULK_RELEASES_URL"); v != "" {
		return strings.TrimRight(v, "/")
	}
	return defaultReleasesBase
}

type ghRelease struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

func runSelfUpdate(cmd *cobra.Command, _ []string) error {
	checkOnly, _ := cmd.Flags().GetBool("check")
	targetVersion, _ := cmd.Flags().GetString("version")

	release, err := fetchLatestRelease(targetVersion)
	if err != nil {
		return fmt.Errorf("fetch release info: %w", err)
	}

	if strings.TrimPrefix(release.TagName, "v") == strings.TrimPrefix(version, "v") {
		fmt.Printf("Already at %s — up to date.\n", version)
		return nil
	}

	fmt.Printf("Current version : %s\n", version)
	fmt.Printf("Latest version  : %s\n", release.TagName)

	if checkOnly {
		fmt.Println("\nRun `ulk self-update` to apply.")
		return nil
	}

	assetName := binaryAssetName(release.TagName)
	url := assetURL(release, assetName)
	if url == "" {
		return fmt.Errorf("no binary found for %s/%s in release %s", runtime.GOOS, runtime.GOARCH, release.TagName)
	}

	// Download checksums.txt and extract expected hash before fetching binary
	expectedHash, err := fetchExpectedHash(release, assetName)
	if err != nil {
		return fmt.Errorf("fetch checksums: %w", err)
	}

	fmt.Printf("Downloading %s…\n", assetName)
	data, err := httpGet(url)
	if err != nil {
		return fmt.Errorf("download: %w", err)
	}

	// Verify SHA256 before replacing the binary.
	if expectedHash != "" {
		sum := sha256.Sum256(data)
		actualHash := hex.EncodeToString(sum[:])
		if actualHash != expectedHash {
			return fmt.Errorf("SHA256 mismatch — expected %s, got %s", expectedHash, actualHash)
		}
		fmt.Println("✓ Checksum verified")
	} else {
		fmt.Fprintf(os.Stderr, "⚠ Warning: checksums.txt not available for %s — SHA256 verification skipped\n", release.TagName)
	}

	// Extract the binary from the downloaded archive before installing.
	binaryName := "ulk"
	if runtime.GOOS == "windows" {
		binaryName = "ulk.exe"
	}
	installData := data
	if strings.HasSuffix(assetName, ".tar.gz") {
		installData, err = extractBinary(data, binaryName)
		if err != nil {
			return fmt.Errorf("extract binary from archive: %w", err)
		}
	}

	self, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate self: %w", err)
	}
	self, _ = filepath.EvalSymlinks(self)

	tmp := self + ".new"
	if err := os.WriteFile(tmp, installData, 0755); err != nil {
		return fmt.Errorf("write new binary: %w", err)
	}

	old := self + ".old"
	os.Rename(self, old)
	if err := os.Rename(tmp, self); err != nil {
		os.Rename(old, self) // restore on failure
		return fmt.Errorf("replace binary: %w", err)
	}
	os.Remove(old)

	fmt.Printf("✓ Updated to %s\n", release.TagName)
	return nil
}

// extractBinary extracts the named binary from a .tar.gz archive.
// goreleaser archives contain the binary at root or inside a version-named folder.
func extractBinary(archive []byte, name string) ([]byte, error) {
	gr, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, fmt.Errorf("gzip: %w", err)
	}
	defer gr.Close()
	tr := tar.NewReader(gr)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("tar: %w", err)
		}
		if h.Name == name || strings.HasSuffix(h.Name, "/"+name) {
			return io.ReadAll(tr)
		}
	}
	return nil, fmt.Errorf("binary %q not found in archive", name)
}

// fetchExpectedHash downloads checksums.txt from the release and returns
// the expected SHA256 for assetName. Returns "" if not found (non-fatal).
func fetchExpectedHash(release *ghRelease, assetName string) (string, error) {
	url := assetURL(release, "checksums.txt")
	if url == "" {
		return "", nil // checksums.txt not published — skip verification
	}
	data, err := httpGet(url)
	if err != nil {
		return "", err
	}
	// goreleaser format: "<hex>  <filename>"
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Fields(line)
		if len(parts) == 2 && parts[1] == assetName {
			return parts[0], nil
		}
	}
	return "", nil // asset not listed — skip verification
}

// fetchLatestRelease resolves release metadata from the self-hosted mirror
// first, then falls back to the GitHub Releases API. The mirror keeps
// self-update functional without any GitHub dependency.
func fetchLatestRelease(specificVersion string) (*ghRelease, error) {
	if rel, err := fetchMirrorRelease(specificVersion); err == nil {
		return rel, nil
	}
	url := ulkReleasesAPI
	if specificVersion != "" {
		url = fmt.Sprintf("https://api.github.com/repos/izo/ulk/releases/tags/%s", specificVersion)
	}
	data, err := httpGet(url)
	if err != nil {
		return nil, err
	}
	var rel ghRelease
	if err := json.Unmarshal(data, &rel); err != nil {
		return nil, err
	}
	return &rel, nil
}

func fetchMirrorRelease(specificVersion string) (*ghRelease, error) {
	base := releasesBase()
	url := base + "/latest.json"
	if specificVersion != "" {
		url = fmt.Sprintf("%s/%s/release.json", base, specificVersion)
	}
	data, err := httpGet(url)
	if err != nil {
		return nil, err
	}
	var rel ghRelease
	if err := json.Unmarshal(data, &rel); err != nil {
		return nil, err
	}
	if rel.TagName == "" || len(rel.Assets) == 0 {
		return nil, fmt.Errorf("invalid release manifest at %s", url)
	}
	return &rel, nil
}

// binaryAssetName returns the goreleaser archive name for the current platform.
// goreleaser template: {{ .ProjectName }}_{{ .Os }}_{{ .Arch }} → ulk_darwin_arm64.tar.gz
func binaryAssetName(_ string) string {
	ext := ".tar.gz"
	if runtime.GOOS == "windows" {
		ext = ".zip"
	}
	return fmt.Sprintf("ulk_%s_%s%s", runtime.GOOS, runtime.GOARCH, ext)
}

func assetURL(rel *ghRelease, name string) string {
	for _, a := range rel.Assets {
		if a.Name == name {
			return a.BrowserDownloadURL
		}
	}
	return ""
}

func httpGet(url string) ([]byte, error) {
	resp, err := http.Get(url) //nolint:noctx
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d for %s", resp.StatusCode, url)
	}
	return io.ReadAll(resp.Body)
}
