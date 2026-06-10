package dashboard

import (
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// GenerateHTML builds a self-contained HTML report and optionally opens it.
func GenerateHTML(outputPath string, openBrowser bool) error {
	snap, err := collectSnapshot()
	if err != nil {
		return fmt.Errorf("collecting snapshot: %w", err)
	}
	written, err := writeHTMLReport(snap, outputPath)
	if err != nil {
		return err
	}
	fmt.Printf("Report generated: %s\n", written)
	if openBrowser {
		openFile(written)
	}
	return nil
}

// writeHTMLReport renders snap and writes the report to outputPath (default:
// ~/.ulk-reports/dashboard-<ts>.html). Split from GenerateHTML so tests can
// exercise the full render+write path with a mocked snapshot.
func writeHTMLReport(snap *Snapshot, outputPath string) (string, error) {
	html, err := renderHTML(snap)
	if err != nil {
		return "", fmt.Errorf("rendering HTML: %w", err)
	}

	if outputPath == "" {
		home, _ := os.UserHomeDir()
		dir := filepath.Join(home, ".ulk-reports")
		_ = os.MkdirAll(dir, 0o755)
		outputPath = filepath.Join(dir, fmt.Sprintf("dashboard-%s.html", time.Now().Format("20060102-150405")))
	}

	if err := os.WriteFile(outputPath, []byte(html), 0o644); err != nil {
		return "", err
	}
	return outputPath, nil
}

func collectSnapshot() (*Snapshot, error) {
	claudeDir := claudeDirPath()
	snap := &Snapshot{LoadedAt: time.Now()}

	out, _ := exec.Command("ulk", "status", "--json").Output()
	_ = json.Unmarshal(out, &snap.Status)

	if dout, err := exec.Command("ulk", "doctor", "--json").Output(); err == nil {
		var dr doctorJSON
		if json.Unmarshal(dout, &dr) == nil {
			snap.Doctor = &dr
		}
	}

	snap.MCPs = loadMCPs(claudeDir)
	snap.CLIs = probeCLIs()
	snap.Skills = listSkills(claudeDir)
	snap.Agents = loadAgents()
	snap.Backlog = loadBacklog()
	c := loadCache()
	snap.Cache = &c
	return snap, nil
}

func renderHTML(snap *Snapshot) (string, error) {
	snapJSON, err := json.Marshal(snap)
	if err != nil {
		return "", err
	}

	data := struct {
		Snap     *Snapshot
		SnapJSON template.JS
		Now      string
		Cache    *updateCache
	}{
		Snap:     snap,
		SnapJSON: template.JS(snapJSON),
		Now:      snap.LoadedAt.Format("2006-01-02 15:04:05"),
		Cache:    snap.Cache,
	}

	tmpl, err := template.New("dashboard").Funcs(template.FuncMap{
		"enabled":  func(m map[string]bool) []string { return sortedKeys(m, true) },
		"disabled": func(m map[string]bool) []string { return sortedKeys(m, false) },
		"join":     strings.Join,
	}).Parse(htmlTemplate)
	if err != nil {
		return "", err
	}

	var buf strings.Builder
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func openFile(path string) {
	var cmd string
	switch runtime.GOOS {
	case "darwin":
		cmd = "open"
	case "windows":
		cmd = "start"
	default:
		cmd = "xdg-open"
	}
	_ = exec.Command(cmd, path).Start()
}

// htmlTemplate is the self-contained HTML report template.
// No external CDN dependencies — all CSS is inline.
const htmlTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ulk dashboard — {{.Now}}</title>
<style>
:root {
  --base:    #1e1e2e;
  --surface: #313244;
  --overlay: #6c7086;
  --text:    #cdd6f4;
  --mauve:   #cba6f7;
  --green:   #a6e3a1;
  --red:     #f38ba8;
  --peach:   #fab387;
  --teal:    #94e2d5;
  --blue:    #89b4fa;
  --yellow:  #f9e2af;
}
* { box-sizing: border-box; margin: 0; padding: 0; }
body { background: var(--base); color: var(--text); font-family: 'JetBrains Mono', 'Fira Code', monospace; font-size: 14px; padding: 24px; }
h1 { color: var(--mauve); font-size: 1.4rem; margin-bottom: 4px; }
.meta { color: var(--overlay); font-size: 0.8rem; margin-bottom: 24px; }
.stats { display: flex; gap: 12px; flex-wrap: wrap; margin-bottom: 24px; }
.stat-card { border: 1px solid var(--surface); border-radius: 8px; padding: 12px 20px; min-width: 120px; }
.stat-value { font-size: 1.6rem; font-weight: bold; }
.stat-label { color: var(--overlay); font-size: 0.75rem; margin-top: 2px; }
.section { margin-bottom: 28px; }
.section h2 { color: var(--mauve); font-size: 0.9rem; text-transform: uppercase; letter-spacing: 0.08em; margin-bottom: 12px; padding-bottom: 6px; border-bottom: 1px solid var(--surface); }
.row { display: flex; align-items: center; gap: 12px; padding: 5px 0; border-bottom: 1px solid var(--surface); }
.row:last-child { border-bottom: none; }
.icon-ok  { color: var(--green); }
.icon-fail { color: var(--red); }
.icon-off { color: var(--overlay); }
.name { width: 200px; flex-shrink: 0; }
.hint { color: var(--overlay); font-size: 0.8rem; }
.badge { font-size: 0.7rem; padding: 2px 8px; border-radius: 999px; }
.badge-required    { background: color-mix(in srgb, var(--red) 20%, transparent); color: var(--red); }
.badge-recommended { background: color-mix(in srgb, var(--peach) 20%, transparent); color: var(--peach); }
.badge-optional    { background: color-mix(in srgb, var(--overlay) 20%, transparent); color: var(--overlay); }
.badge-update { font-size: 0.7rem; padding: 2px 8px; border-radius: 999px; background: color-mix(in srgb, var(--yellow) 20%, transparent); color: var(--yellow); }
.health { display: flex; gap: 20px; margin-bottom: 12px; }
.health span { font-weight: bold; }
.footer { color: var(--overlay); font-size: 0.75rem; margin-top: 32px; padding-top: 12px; border-top: 1px solid var(--surface); }
.agents-table { width: 100%; border-collapse: collapse; font-size: 0.85rem; }
.agents-table th { color: var(--overlay); font-weight: normal; text-align: left; padding: 4px 8px 8px; }
.agents-table td { padding: 4px 8px; border-bottom: 1px solid var(--surface); }
.agents-table tr:last-child td { border-bottom: none; }
.agents-table .col-num  { color: var(--overlay); width: 40px; }
.agents-table .col-name { font-weight: bold; }
.agents-table .col-cat  { color: var(--overlay); width: 120px; }
.agents-table .col-model.opus   { color: var(--mauve); width: 70px; }
.agents-table .col-model.haiku  { color: var(--green);  width: 70px; }
.agents-table .col-model.sonnet { color: var(--blue);   width: 70px; }
.agents-table .col-inv  { color: var(--overlay); font-size: 0.8rem; }
.skills-grid { display: flex; flex-wrap: wrap; gap: 6px; }
.skill-chip { font-size: 0.78rem; padding: 3px 10px; border-radius: 999px; background: color-mix(in srgb, var(--teal) 15%, transparent); color: var(--teal); }
</style>
</head>
<body>
<h1>ulk dashboard</h1>
<p class="meta">Generated {{.Now}} · v{{.Snap.Status.Version}}{{if .Cache}}{{if .Cache.Ulk}}{{if .Cache.Ulk.HasUpdate}} <span class="badge-update">↑ {{.Cache.Ulk.Latest}}</span>{{end}}{{end}}{{end}}</p>

<div class="stats">
  <div class="stat-card">
    <div class="stat-value" style="color:var(--blue)">{{.Snap.Status.Agents}}</div>
    <div class="stat-label">Agents</div>
  </div>
  <div class="stat-card">
    <div class="stat-value" style="color:var(--mauve)">{{.Snap.Status.Skills}}</div>
    <div class="stat-label">Skills</div>
  </div>
  <div class="stat-card">
    <div class="stat-value" style="color:var(--teal)">{{.Snap.Status.Commands}}</div>
    <div class="stat-label">Commands</div>
  </div>
  <div class="stat-card">
    <div class="stat-value" style="color:var(--green)">{{len (enabled .Snap.Status.Modules)}}</div>
    <div class="stat-label">Modules on</div>
  </div>
</div>

{{if .Snap.Doctor}}
<div class="section">
  <h2>System Health</h2>
  <div class="health">
    <span class="icon-ok">✓ {{.Snap.Doctor.Pass}} pass</span>
    <span class="icon-fail">✗ {{.Snap.Doctor.Fail}} fail</span>
    {{if .Snap.Doctor.Fixed}}<span style="color:var(--peach)">~ {{.Snap.Doctor.Fixed}} fixed</span>{{end}}
  </div>
  {{range .Snap.Doctor.Issues}}
  <div class="row">
    {{if .WasFixed}}<span class="icon-ok">✓</span>{{else}}<span class="icon-fail">!</span>{{end}}
    <span class="name">{{.Label}}</span>
    <span class="hint">{{.Hint}}</span>
  </div>
  {{end}}
</div>
{{end}}

<div class="section">
  <h2>Modules ({{len (enabled .Snap.Status.Modules)}} enabled / {{len (disabled .Snap.Status.Modules)}} disabled)</h2>
  {{range (enabled .Snap.Status.Modules)}}
  <div class="row">
    <span class="icon-ok">✓</span>
    <span class="name">{{.}}</span>
    <span class="hint">./install.sh --with-{{.}}</span>
  </div>
  {{end}}
  {{range (disabled .Snap.Status.Modules)}}
  <div class="row">
    <span class="icon-off">○</span>
    <span class="name" style="color:var(--overlay)">{{.}}</span>
    <span class="hint">./install.sh --with-{{.}}</span>
  </div>
  {{end}}
</div>

<div class="section">
  <h2>CLIs</h2>
  {{range .Snap.CLIs}}
  <div class="row">
    {{if .Installed}}<span class="icon-ok">✓</span>{{else}}<span class="icon-fail">✗</span>{{end}}
    <span class="name">{{.Cmd}}</span>
    <span class="badge badge-{{.Priority}}">{{.Priority}}</span>
    <span class="hint">{{if .Installed}}{{.Version}}{{else}}not found{{end}}</span>
    {{$cmd := .Cmd}}{{if $.Cache}}{{if index $.Cache.CLIs $cmd}}{{if (index $.Cache.CLIs $cmd).HasUpdate}}<span class="badge-update">↑ {{(index $.Cache.CLIs $cmd).Latest}}</span>{{end}}{{end}}{{end}}
  </div>
  {{end}}
</div>

<div class="section">
  <h2>MCPs ({{len .Snap.MCPs}})</h2>
  {{if .Snap.MCPs}}
  {{range .Snap.MCPs}}
  <div class="row">
    <span class="icon-ok">●</span>
    <span class="name">{{.Name}}</span>
    <span class="hint">{{.Transport}}</span>
  </div>
  {{end}}
  {{else}}
  <p style="color:var(--overlay)">No MCPs configured.</p>
  {{end}}
</div>

<div class="section">
  <h2>Skills ({{len .Snap.Skills}})</h2>
  {{if .Snap.Skills}}
  <div class="skills-grid">
    {{range .Snap.Skills}}<span class="skill-chip">{{.}}</span>{{end}}
  </div>
  {{else}}
  <p style="color:var(--overlay)">No skills installed. Run <code>./install.sh</code> to install bundled skills.</p>
  {{end}}
</div>

{{if .Snap.Backlog}}
<div class="section">
  <h2>Backlog{{if .Snap.Backlog.Total}} ({{.Snap.Backlog.Total}} cartes — {{.Snap.Backlog.DocMode}}){{end}}</h2>
  {{if eq .Snap.Backlog.DocMode "obsidian"}}
  <p style="color:var(--overlay)">mode obsidian — voir docs/todo.md</p>
  {{else if not .Snap.Backlog.Total}}
  <p style="color:var(--overlay)">docs/backlog/ vide.</p>
  {{else}}
  <div class="health">
    {{range $st, $n := .Snap.Backlog.Counts}}<span class="badge badge-optional">{{$st}} {{$n}}</span>{{end}}
  </div>
  {{if .Snap.Backlog.Open}}
  <table class="agents-table">
    <thead>
      <tr>
        <th>Statut</th>
        <th>Priorité</th>
        <th>Type</th>
        <th class="col-name">Titre</th>
      </tr>
    </thead>
    <tbody>
    {{range .Snap.Backlog.Open}}
    <tr>
      <td class="col-cat">{{.Status}}</td>
      <td class="col-cat">{{.Priority}}</td>
      <td class="col-cat">{{.Type}}</td>
      <td class="col-name">{{.Title}}</td>
    </tr>
    {{end}}
    </tbody>
  </table>
  {{else}}
  <p style="color:var(--overlay)">Aucune carte ouverte — backlog à jour.</p>
  {{end}}
  {{end}}
</div>
{{end}}

{{if .Snap.Agents}}
<div class="section">
  <h2>Agents ({{len .Snap.Agents}})</h2>
  <table class="agents-table">
    <thead>
      <tr>
        <th class="col-num">#</th>
        <th class="col-name">Name</th>
        <th class="col-cat">Category</th>
        <th class="col-model">Model</th>
        <th class="col-inv">Invocation</th>
      </tr>
    </thead>
    <tbody>
    {{range .Snap.Agents}}
    <tr>
      <td class="col-num">{{.Number}}</td>
      <td class="col-name">{{.Name}}</td>
      <td class="col-cat">{{.Category}}</td>
      <td class="col-model {{.Model}}">{{.Model}}</td>
      <td class="col-inv">{{.Invocation}}</td>
    </tr>
    {{end}}
    </tbody>
  </table>
</div>
{{end}}

<div class="footer">
  Generated by <strong>ulk dashboard --html</strong> · Self-contained, no external dependencies.
</div>
</body>
</html>`
