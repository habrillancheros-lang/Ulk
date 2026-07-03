package dashboard

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/fsnotify/fsnotify"
)

// ── SSE broadcaster ───────────────────────────────────────────────────────────

type broadcaster struct {
	mu      sync.Mutex
	clients map[chan struct{}]struct{}
}

func (b *broadcaster) subscribe() chan struct{} {
	ch := make(chan struct{}, 1)
	b.mu.Lock()
	b.clients[ch] = struct{}{}
	b.mu.Unlock()
	return ch
}

func (b *broadcaster) unsubscribe(ch chan struct{}) {
	b.mu.Lock()
	delete(b.clients, ch)
	b.mu.Unlock()
}

func (b *broadcaster) broadcast() {
	b.mu.Lock()
	defer b.mu.Unlock()
	for ch := range b.clients {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

// ── Action whitelist ──────────────────────────────────────────────────────────

var allowedActions = map[string]bool{
	"toggle_module": true,
	"install_cli":   true,
	"delete_skill":  true,
	"update_ulk":    true,
}

type actionRequest struct {
	Action string `json:"action"`
	Target string `json:"target,omitempty"`
}

// ── File watcher ──────────────────────────────────────────────────────────────

func startWatcher(claudeDir string, b *broadcaster) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return
	}

	skillsDir := filepath.Join(claudeDir, "skills")
	mcpJSON := filepath.Join(claudeDir, "mcp.json")

	if err := watcher.Add(skillsDir); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "dashboard: watcher inactif sur %s: %v\n", skillsDir, err)
	}
	if err := watcher.Add(mcpJSON); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "dashboard: watcher inactif sur %s: %v\n", mcpJSON, err)
	}

	go func() {
		defer watcher.Close()
		debounce := time.NewTimer(0)
		defer debounce.Stop()
		<-debounce.C // drain initial fire

		for {
			select {
			case _, ok := <-watcher.Events:
				if !ok {
					return
				}
				debounce.Reset(300 * time.Millisecond)
			case <-debounce.C:
				b.broadcast()
			case _, ok := <-watcher.Errors:
				if !ok {
					return
				}
			}
		}
	}()
}

// ── CSRF / DNS-rebinding guard ──────────────────────────────────────────────

// sameOriginGuard rejects cross-origin and cross-host requests to mutating
// endpoints. The dashboard binds to 127.0.0.1, yet a malicious web page open in
// the user's browser can still POST to http://127.0.0.1:PORT (CSRF), and a
// hostname that resolves to 127.0.0.1 bypasses the bind entirely (DNS
// rebinding). Validating Host blocks rebinding (the attacker's hostname never
// matches a loopback host); validating Origin (when present) blocks the classic
// cross-origin POST. A missing Origin means a non-browser client (curl, local
// script) — allowed once Host has passed, since browsers always send Origin on
// cross-origin POSTs. Returns true when the request may proceed.
func sameOriginGuard(r *http.Request, port int) bool {
	loopbackHosts := []string{
		fmt.Sprintf("127.0.0.1:%d", port),
		fmt.Sprintf("localhost:%d", port),
	}
	hostOK := false
	for _, h := range loopbackHosts {
		if r.Host == h {
			hostOK = true
			break
		}
	}
	if !hostOK {
		return false
	}

	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	for _, h := range loopbackHosts {
		if origin == "http://"+h {
			return true
		}
	}
	return false
}

// ── ServeLocal ────────────────────────────────────────────────────────────────

func ServeLocal(port int, noOpen bool) error {
	home, _ := os.UserHomeDir()
	claudeDir := filepath.Join(home, ".claude")

	b := &broadcaster{clients: make(map[chan struct{}]struct{})}
	startWatcher(claudeDir, b)

	mux := http.NewServeMux()

	// GET / — dashboard HTML with embedded SSE client
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		snap, _ := collectSnapshot(claudeDir)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		html, err := renderServeHTML(snap, port)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		_, _ = w.Write([]byte(html))
	})

	// GET /api/snapshot — JSON snapshot
	mux.HandleFunc("/api/snapshot", func(w http.ResponseWriter, r *http.Request) {
		snap, err := collectSnapshot(claudeDir)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(snap)
	})

	// GET /api/stream — SSE
	mux.HandleFunc("/api/stream", func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming unsupported", 500)
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("X-Accel-Buffering", "no")
		w.Header().Set("Connection", "keep-alive")

		ch := b.subscribe()
		defer b.unsubscribe(ch)

		_, _ = fmt.Fprintf(w, "data: connected\n\n")
		flusher.Flush()

		for {
			select {
			case <-r.Context().Done():
				return
			case <-ch:
				_, _ = fmt.Fprintf(w, "data: updated\n\n")
				flusher.Flush()
			}
		}
	})

	// POST /api/action — whitelisted actions only
	mux.HandleFunc("/api/action", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", 405)
			return
		}

		// CSRF / DNS-rebinding defense: this endpoint runs sh -c, brew, and
		// RemoveAll, so refuse any request that did not originate from the
		// loopback dashboard itself.
		if !sameOriginGuard(r, port) {
			http.Error(w, "forbidden origin", http.StatusForbidden)
			return
		}

		var req actionRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON", 400)
			return
		}

		if !allowedActions[req.Action] {
			http.Error(w, "action not allowed", 403)
			return
		}

		err := executeAction(req.Action, req.Target, claudeDir)
		b.broadcast()

		w.Header().Set("Content-Type", "application/json")
		resp := actionResponse{OK: err == nil}
		if err != nil {
			resp.Error = err.Error()
			w.WriteHeader(http.StatusInternalServerError)
		}
		_ = json.NewEncoder(w).Encode(resp)
	})

	addr := fmt.Sprintf("127.0.0.1:%d", port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 0, // SSE connections are long-lived
		IdleTimeout:  60 * time.Second,
	}

	url := fmt.Sprintf("http://localhost:%d", port)
	fmt.Printf("ulk dashboard · %s · Ctrl+C to stop\n", url)

	if !noOpen {
		go func() {
			time.Sleep(200 * time.Millisecond)
			openURL(url)
		}()
	}

	// Graceful shutdown on Ctrl+C
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
	}()

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

// ── Actions ───────────────────────────────────────────────────────────────────

// actionResponse is the JSON payload returned by POST /api/action so the UI can
// reflect the real execution outcome instead of an unconditional {"ok":true}.
type actionResponse struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

func executeAction(action, target, claudeDir string) error {
	switch action {
	case "delete_skill":
		if target == "" || strings.Contains(target, "..") {
			return fmt.Errorf("invalid skill target")
		}
		skillPath := filepath.Join(claudeDir, "skills", target)
		// Verify path is inside skills dir before removing
		if !strings.HasPrefix(skillPath, filepath.Join(claudeDir, "skills")) {
			return fmt.Errorf("target escapes skills directory")
		}
		return os.RemoveAll(skillPath)

	case "install_cli":
		// target is the CLI name; look up install command from registry
		installCmd := lookupInstallCmd(target)
		if installCmd == "" {
			return fmt.Errorf("no install command known for %q", target)
		}
		cmd := exec.Command("sh", "-c", installCmd)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()

	case "update_ulk":
		cmd := exec.Command("sh", "-c", "brew upgrade ulk 2>/dev/null || ulk update 2>/dev/null")
		return cmd.Run()

	case "toggle_module":
		// target is the module name — delegate to ulk CLI
		if target == "" || strings.Contains(target, "..") || strings.ContainsAny(target, ";|&$`") {
			return fmt.Errorf("invalid module target")
		}
		cmd := exec.Command("ulk", "module", "toggle", target)
		return cmd.Run()
	}
	return fmt.Errorf("unknown action %q", action)
}

func lookupInstallCmd(cliName string) string {
	// Minimal fallback registry — matches cliEntry.InstallCmd from snapshot
	installCmds := map[string]string{
		"gh":           "brew install gh",
		"rtk":          "brew install rtk",
		"pandoc":       "brew install pandoc",
		"shot-scraper": "pip install shot-scraper && shot-scraper install",
		"faru":         "npm install -g github:fluado/faru",
		"notesmd-cli":  "brew tap yakitrak/yakitrak && brew install yakitrak/yakitrak/notesmd-cli",
		"curl.md":      "npm install -g curl.md",
		"mb":           "npm install -g @runablehq/mini-browser",
		"defuddle":     "npm install -g defuddle",
	}
	return installCmds[cliName]
}

func openURL(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	default:
		cmd = exec.Command("cmd", "/c", "start", url)
	}
	_ = cmd.Run()
}

// ── renderServeHTML ───────────────────────────────────────────────────────────

func renderServeHTML(snap *Snapshot, port int) (string, error) {
	// Re-use html.go's static render then inject SSE client script
	static, err := renderHTML(snap)
	if err != nil {
		return "", err
	}

	sseScript := fmt.Sprintf(`
<script>
(function() {
  const port = %d;
  const es = new EventSource('http://127.0.0.1:' + port + '/api/stream');
  es.onmessage = function(e) {
    if (e.data === 'updated') {
      fetch('http://127.0.0.1:' + port + '/api/snapshot')
        .then(r => r.json())
        .then(snap => {
          // Simple reload for now — a full reactive render would parse snap
          window.location.reload();
        });
    }
  };
  es.onerror = function() {
    console.warn('ulk dashboard: SSE connection lost, retrying...');
  };
})();
</script>
`, port)

	// Inject before closing </body>
	return strings.Replace(static, "</body>", sseScript+"</body>", 1), nil
}
