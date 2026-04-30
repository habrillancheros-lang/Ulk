# install/skills.sh — Community skills + optional features installation
# Sourced by install.sh — requires: SCRIPT_DIR, SKILLS_DIR, OPT_DRY, run(), _step_ok(), _step_warn(), _gum_ok()
# shellcheck shell=bash

_install_context_audit_skill() {
  local src="$SCRIPT_DIR/framework/community-skills/context-audit"
  if [ ! -f "${src}/SKILL.md" ]; then
    printf "  ${WARN}  %-14s ${D}community-skills/context-audit/SKILL.md not found${NC}\n" "context-audit"
    return
  fi
  run rm -rf "$SKILLS_DIR/context-audit"
  run cp -r "$src" "$SKILLS_DIR/context-audit"
  _step_ok "context-audit" "/context-audit — token waste + health score"
}

_install_symbols_skill() {
  local src="$SCRIPT_DIR/framework/community-skills/symbols"
  if [ ! -f "${src}/SKILL.md" ]; then
    printf "  ${WARN}  %-14s ${D}community-skills/symbols/SKILL.md not found${NC}\n" "symbols"
    return
  fi
  run rm -rf "$SKILLS_DIR/symbols"
  run cp -r "$src" "$SKILLS_DIR/symbols"
  _step_ok "symbols" "/symbols list|view|refs — LSP navigation, -40 to -74% tokens"
}

_install_figma_skills() {
  local n=0
  local figma_src="$SCRIPT_DIR/framework/community-skills/figma"
  if [ ! -d "$figma_src" ]; then
    printf "  ${WARN}  %-14s ${D}community-skills/figma/ not found${NC}\n" "Figma skills"
    return
  fi
  for skill_dir in "$figma_src"/*/; do
    [ -f "${skill_dir}SKILL.md" ] || continue
    local name
    name="$(basename "$skill_dir")"
    run rm -rf "$SKILLS_DIR/$name"
    run cp -r "$skill_dir" "$SKILLS_DIR/$name"
    n=$((n + 1))
  done
  _step_ok "Figma skills" "${n} skills  figma-use · implement · code-connect · generate-library…"
}

_configure_stitch_mcp() {
  if ! command -v claude >/dev/null 2>&1; then
    _step_warn "Stitch MCP" "claude CLI absent — configurez manuellement"
    return
  fi
  if claude mcp list 2>/dev/null | grep -q "stitch"; then
    _step_ok "Stitch MCP" "déjà configuré"
    return
  fi
  local stitch_key=""
  if _gum_ok; then
    stitch_key="$(gum input --placeholder "Clé API Stitch (Settings → API Keys)" --prompt "  Stitch API Key › " 2>/dev/null || true)"
  else
    printf "  Stitch API Key (Settings → API Keys) : "
    read -r stitch_key
  fi
  if [ -z "$stitch_key" ]; then
    _step_warn "Stitch MCP" "ignoré (optionnel) — relancez avec --with-stitch-mcp pour configurer"
    return
  fi
  if [ "$OPT_DRY" = true ]; then
    printf "  ${D}[dry-run] claude mcp add stitch --transport http https://stitch.googleapis.com/mcp --header X-Goog-Api-Key:*** -s user${NC}\n" >&2
  else
    claude mcp add stitch --transport http https://stitch.googleapis.com/mcp \
      --header "X-Goog-Api-Key: ${stitch_key}" -s user 2>/dev/null \
      && _step_ok "Stitch MCP" "configuré" \
      || _step_warn "Stitch MCP" "échec — claude mcp add stitch --transport http https://stitch.googleapis.com/mcp --header \"X-Goog-Api-Key: VOTRE_CLE\" -s user"
  fi
}

_configure_figma_mcp() {
  if ! command -v claude >/dev/null 2>&1; then
    _step_warn "Figma MCP" "claude CLI absent — configurez manuellement"
    return
  fi
  if claude mcp list 2>/dev/null | grep -q "figma"; then
    _step_ok "Figma MCP" "déjà configuré"
    return
  fi
  if [ "$OPT_DRY" = true ]; then
    printf "  ${D}[dry-run] claude mcp add --transport http figma https://mcp.figma.com/mcp${NC}\n" >&2
  else
    claude mcp add --transport http figma https://mcp.figma.com/mcp 2>/dev/null \
      && _step_ok "Figma MCP" "configuré" \
      || _step_warn "Figma MCP" "échec — claude mcp add --transport http figma https://mcp.figma.com/mcp"
  fi
}

_install_swift_skills() {
  local n=0
  local swift_src="$SCRIPT_DIR/framework/community-skills/swift"
  if [ ! -d "$swift_src" ]; then _step_warn "Swift skills" "community-skills/swift/ not found"; return; fi
  for skill_dir in "$swift_src"/*/; do
    [ -f "${skill_dir}SKILL.md" ] || continue
    local name; name="$(basename "$skill_dir")"
    run rm -rf "$SKILLS_DIR/swift-$name"
    run cp -r "$skill_dir" "$SKILLS_DIR/swift-$name"
    n=$((n + 1))
  done
  _step_ok "Swift skills" "${n} skills  SwiftUI · SwiftData · Concurrency · Testing · A11y…"
}

_install_flutter_skills() {
  local n=0
  local flutter_src="$SCRIPT_DIR/framework/community-skills/flutter"
  if [ ! -d "$flutter_src" ]; then _step_warn "Flutter skills" "community-skills/flutter/ not found"; return; fi
  for skill_dir in "$flutter_src"/*/; do
    [ -f "${skill_dir}SKILL.md" ] || continue
    local name; name="$(basename "$skill_dir")"
    run rm -rf "$SKILLS_DIR/flutter-$name"
    run cp -r "$skill_dir" "$SKILLS_DIR/flutter-$name"
    n=$((n + 1))
  done
  _step_ok "Flutter skills" "${n} skills  Flutter Tester · OWASP Security"
}

_install_caveman_skill() {
  local src="$SCRIPT_DIR/framework/community-skills/caveman/caveman-compress"
  if [ ! -f "${src}/SKILL.md" ]; then
    _step_warn "caveman-compress" "community-skills/caveman/caveman-compress/SKILL.md not found"
    return
  fi
  run rm -rf "$SKILLS_DIR/caveman-compress"
  run cp -r "$src" "$SKILLS_DIR/caveman-compress"
  _step_ok "caveman-compress" "/caveman-compress — compression CLAUDE.md (-46% tokens attendus)"
}

_install_caveman_output_skill() {
  local src="$SCRIPT_DIR/framework/community-skills/caveman/caveman-output"
  if [ ! -f "${src}/SKILL.md" ]; then
    _step_warn "caveman-output" "community-skills/caveman/caveman-output/SKILL.md not found"
    return
  fi
  run rm -rf "$SKILLS_DIR/caveman-output"
  run cp -r "$src" "$SKILLS_DIR/caveman-output"
  _step_ok "caveman-output" "/caveman — terse output mode (-79% tokens agent reports, ADOPT-CONDITIONAL)"
}

_install_architecture_diagram_skill() {
  local src="$SCRIPT_DIR/framework/community-skills/architecture-diagram"
  if [ ! -f "${src}/SKILL.md" ]; then
    printf "  ${WARN}  %-22s ${D}community-skills/architecture-diagram/SKILL.md not found${NC}\n" "architecture-diagram"
    return
  fi
  run rm -rf "$SKILLS_DIR/architecture-diagram"
  run cp -r "$src" "$SKILLS_DIR/architecture-diagram"
  _step_ok "architecture-diagram" "/architecture-diagram — HTML+SVG diagrams, $0, no API (Cocoon-AI)"
}

_install_logo_generator_skill() {
  local src="$SCRIPT_DIR/framework/community-skills/logo-generator"
  if [ ! -f "${src}/SKILL.md" ]; then
    _step_warn "logo-generator" "community-skills/logo-generator/SKILL.md not found"
    return
  fi
  run rm -rf "$SKILLS_DIR/logo-generator"
  run cp -r "$src" "$SKILLS_DIR/logo-generator"
  _step_ok "logo-generator" "/logo-generator — SVG+PNG logos via Gemini API (~\$0.01-0.05/run, clé GEMINI_API_KEY requise)"
}

_install_hue_skill() {
  local hue_src="$SCRIPT_DIR/framework/community-skills/hue"
  if [ ! -f "${hue_src}/SKILL.md" ]; then
    _step_warn "Hue" "community-skills/hue/SKILL.md not found"
    return
  fi
  run rm -rf "$SKILLS_DIR/hue"
  run mkdir -p "$SKILLS_DIR/hue"
  run cp "$hue_src/SKILL.md" "$SKILLS_DIR/hue/SKILL.md"
  _step_ok "Hue" "design language generator (/hue — dominikmartn)"
}

_install_kami_skill() {
  if ! command -v npx >/dev/null 2>&1; then
    _step_warn "kami skill" "npx requis — installer Node.js puis relancer avec --with-kami-skill"
    return
  fi
  if [ "$OPT_DRY" = true ]; then
    printf "  ${D}[dry-run] npx skills add tw93/kami -a claude-code -g -y${NC}\n" >&2
    _step_ok "kami skill" "One-Pager, Long Doc, Letter, Portfolio, Resume, Slides (dry-run)"
    return
  fi
  if npx skills add tw93/kami -a claude-code -g -y 2>/dev/null; then
    _step_ok "kami skill" "kami (tw93) — documents pro (One-Pager, Long Doc, Letter, Portfolio, Resume, Slides)"
  else
    _step_warn "kami skill" "échec — réessayez manuellement : npx skills add tw93/kami -a claude-code -g -y"
  fi
}

_install_nothing_skills() {
  local n=0
  local nothing_src="$SCRIPT_DIR/framework/community-skills/nothing"
  if [ ! -d "$nothing_src" ]; then _step_warn "Nothing design" "community-skills/nothing/ not found"; return
  fi
  for skill_dir in "$nothing_src"/*/; do
    [ -f "${skill_dir}SKILL.md" ] || continue
    local name
    name="$(basename "$skill_dir")"
    run rm -rf "$SKILLS_DIR/nothing-$name"
    run cp -r "$skill_dir" "$SKILLS_DIR/nothing-$name"
    n=$((n + 1))
  done
  _step_ok "Nothing design" "${n} skills"
}

_backup_config() {
  local file="$1"
  [ -f "$file" ] || return 0
  local bak
  bak="${file}.bak.$(date +%Y%m%d-%H%M%S)"
  cp "$file" "$bak"
  printf "  ${D}backup → %s${NC}\n" "$bak" >&2
}

_enable_teams() {
  local settings="$CLAUDE_DIR/settings.local.json"
  local key="CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS"
  if [ -f "$settings" ] && grep -q "$key" "$settings" 2>/dev/null; then
    _step_ok "Agent Teams" "déjà actif"
    return
  fi
  if command -v python3 >/dev/null 2>&1; then
    [ "$OPT_DRY" = false ] && _backup_config "$settings"
    run python3 - "$settings" "$key" <<'PY'
import json, sys, os
path, key = sys.argv[1], sys.argv[2]
data = json.load(open(path)) if os.path.exists(path) else {}
data.setdefault("env", {})[key] = "1"
json.dump(data, open(path, "w"), indent=2)
PY
    _step_ok "Agent Teams" "activé"
  else
    _step_warn "Agent Teams" "python3 requis"
  fi
}

_enable_cli_telemetry() {
  local hook_src="$SCRIPT_DIR/framework/tools/hooks/log-cli-usage.sh"
  local hook_dst="$CLAUDE_DIR/hooks/log-cli-usage.sh"
  local hooks_json="$SCRIPT_DIR/.claude/hooks-examples/cli-telemetry.json"
  local settings="$CLAUDE_DIR/settings.json"

  if [ ! -f "$hook_src" ]; then
    _step_warn "CLI telemetry" "tools/hooks/log-cli-usage.sh introuvable"
    return
  fi
  if ! command -v python3 >/dev/null 2>&1; then
    _step_warn "CLI telemetry" "python3 requis — non installé"
    return
  fi

  run mkdir -p "$CLAUDE_DIR/hooks"
  run cp "$hook_src" "$hook_dst"
  run chmod +x "$hook_dst"

  if [ "$OPT_DRY" = true ]; then
    printf "  ${D}[dry-run] merge cli-telemetry hooks into settings.json${NC}\n" >&2
    _step_ok "CLI telemetry" "hook script → ~/.claude/hooks/log-cli-usage.sh"
    return
  fi

  _backup_config "$settings"
  python3 - "$hooks_json" "$settings" <<'PY'
import json, sys, os

hooks_path, settings_path = sys.argv[1], sys.argv[2]
hooks_data = json.load(open(hooks_path))["hooks"]
settings = json.load(open(settings_path)) if os.path.exists(settings_path) else {}

existing_hooks = settings.get("hooks", {})
for event, handlers in hooks_data.items():
    if event not in existing_hooks:
        existing_hooks[event] = []
    for h in handlers:
        merged = []
        for hook in h.get("hooks", []):
            cmd = hook.get("command", "")
            exists = any(
                cmd == hk.get("command", "")
                for existing_h in existing_hooks[event]
                for hk in existing_h.get("hooks", [])
            )
            if not exists:
                merged.append(hook)
        if merged:
            existing_entry = next(
                (e for e in existing_hooks[event] if e.get("matcher") == h.get("matcher")),
                None
            )
            if existing_entry:
                existing_entry.setdefault("hooks", []).extend(merged)
            else:
                existing_hooks[event].append({"matcher": h.get("matcher", "*"), "hooks": merged})

settings["hooks"] = existing_hooks
json.dump(settings, open(settings_path, "w"), indent=2)
PY
  _step_ok "CLI telemetry" "hook installé → rapport : ./tools/cli-report.sh"
}

_enable_accountability() {
  local hook_src="$SCRIPT_DIR/framework/tools/hooks/log-accountability.sh"
  local hook_dst="$CLAUDE_DIR/hooks/log-accountability.sh"
  local hooks_json="$SCRIPT_DIR/.claude/hooks-examples/accountability.json"
  local settings="$CLAUDE_DIR/settings.json"

  if [ ! -f "$hook_src" ]; then
    _step_warn "Accountability" "tools/hooks/log-accountability.sh introuvable"
    return
  fi
  if ! command -v python3 >/dev/null 2>&1; then
    _step_warn "Accountability" "python3 requis — non installé"
    return
  fi

  run mkdir -p "$CLAUDE_DIR/hooks"
  run cp "$hook_src" "$hook_dst"
  run chmod +x "$hook_dst"

  if [ "$OPT_DRY" = true ]; then
    printf "  ${D}[dry-run] merge accountability hooks into settings.json${NC}\n" >&2
    _step_ok "Accountability" "hook script → ~/.claude/hooks/log-accountability.sh"
    return
  fi

  _backup_config "$settings"
  python3 - "$hooks_json" "$settings" <<'PY'
import json, sys, os

hooks_path, settings_path = sys.argv[1], sys.argv[2]
hooks_data = json.load(open(hooks_path))["hooks"]
settings = json.load(open(settings_path)) if os.path.exists(settings_path) else {}

existing_hooks = settings.get("hooks", {})
for event, handlers in hooks_data.items():
    if event not in existing_hooks:
        existing_hooks[event] = []
    for h in handlers:
        merged = []
        for hook in h.get("hooks", []):
            cmd = hook.get("command", "")
            exists = any(
                cmd == hk.get("command", "")
                for existing_h in existing_hooks[event]
                for hk in existing_h.get("hooks", [])
            )
            if not exists:
                merged.append(hook)
        if merged:
            existing_entry = next(
                (e for e in existing_hooks[event] if e.get("matcher") == h.get("matcher")),
                None
            )
            if existing_entry:
                existing_entry.setdefault("hooks", []).extend(merged)
            else:
                existing_hooks[event].append({"matcher": h.get("matcher", "*"), "hooks": merged})

settings["hooks"] = existing_hooks
json.dump(settings, open(settings_path, "w"), indent=2)
PY
  _step_ok "Accountability" "hook installé → rapport : ./framework/tools/accountability-report.sh"
}

_enable_context_mode() {
  local hook_src="$SCRIPT_DIR/framework/tools/hooks/context-mode.sh"
  local hook_dst="$CLAUDE_DIR/hooks/context-mode.sh"
  local hooks_json="$SCRIPT_DIR/.claude/hooks-examples/context-mode.json"
  local settings="$CLAUDE_DIR/settings.json"

  if [ ! -f "$hook_src" ]; then
    _step_warn "Context Mode" "tools/hooks/context-mode.sh introuvable"
    return
  fi
  if ! command -v python3 >/dev/null 2>&1; then
    _step_warn "Context Mode" "python3 requis — non installé"
    return
  fi
  if ! command -v sqlite3 >/dev/null 2>&1; then
    _step_warn "Context Mode" "sqlite3 requis — non installé"
    return
  fi

  local skill_src="$SCRIPT_DIR/framework/community-skills/context-mode"
  local skill_dst="$CLAUDE_DIR/skills/context-mode"

  run mkdir -p "$CLAUDE_DIR/hooks" "$CLAUDE_DIR/state" "$CLAUDE_DIR/skills"
  run cp "$hook_src" "$hook_dst"
  run chmod +x "$hook_dst"

  if [ -d "$skill_src" ]; then
    run cp -r "$skill_src" "$skill_dst"
  fi

  if [ "$OPT_DRY" = true ]; then
    printf "  ${D}[dry-run] merge context-mode hooks into settings.json${NC}\n" >&2
    _step_ok "Context Mode" "hook + skill /context-mode → ~/.claude/skills/context-mode/"
    return
  fi

  _backup_config "$settings"
  python3 - "$hooks_json" "$settings" <<'PY'
import json, sys, os

hooks_path, settings_path = sys.argv[1], sys.argv[2]
hooks_data = json.load(open(hooks_path))["hooks"]
settings = json.load(open(settings_path)) if os.path.exists(settings_path) else {}

existing_hooks = settings.get("hooks", {})
for event, handlers in hooks_data.items():
    if event not in existing_hooks:
        existing_hooks[event] = []
    for h in handlers:
        merged = []
        for hook in h.get("hooks", []):
            cmd = hook.get("command", "")
            exists = any(
                cmd == hk.get("command", "")
                for existing_h in existing_hooks[event]
                for hk in existing_h.get("hooks", [])
            )
            if not exists:
                merged.append(hook)
        if merged:
            existing_entry = next(
                (e for e in existing_hooks[event] if e.get("matcher") == h.get("matcher")),
                None
            )
            if existing_entry:
                existing_entry.setdefault("hooks", []).extend(merged)
            else:
                existing_hooks[event].append({"matcher": h.get("matcher", "*"), "hooks": merged})

settings["hooks"] = existing_hooks
json.dump(settings, open(settings_path, "w"), indent=2)
PY
  _step_ok "Context Mode" "hook installé → DB : ~/.claude/state/context-mode.sqlite | skill : /context-mode"
}

_enable_refusal_scope() {
  local hook_src="$SCRIPT_DIR/framework/tools/hooks/refusal-scope.sh"
  local hook_dst="$CLAUDE_DIR/hooks/refusal-scope.sh"
  local hooks_json="$SCRIPT_DIR/.claude/hooks-examples/refusal-scope.json"
  local settings="$CLAUDE_DIR/settings.json"
  local config_src="$SCRIPT_DIR/.ulk/config.json"

  if [ ! -f "$hook_src" ]; then
    _step_warn "Refusal Scope" "tools/hooks/refusal-scope.sh introuvable"
    return
  fi
  if ! command -v python3 >/dev/null 2>&1; then
    _step_warn "Refusal Scope" "python3 requis — non installé"
    return
  fi

  run mkdir -p "$CLAUDE_DIR/hooks" ".ulk" ".ulk-reports"
  run cp "$hook_src" "$hook_dst"
  run chmod +x "$hook_dst"

  # Seed .ulk/config.json if absent
  if [ ! -f "$config_src" ]; then
    cat > "$config_src" <<'JSON'
{
  "refusal_scope": {
    "mode": "log",
    "bypass_env": "ULK_REFUSAL_BYPASS",
    "log_file": ".ulk-reports/refusal-log.jsonl",
    "global_refuses": [
      "bash:git push --force*",
      "bash:rm -rf /*",
      "edit:.env",
      "write:.env"
    ]
  }
}
JSON
  fi

  if [ "$OPT_DRY" = true ]; then
    printf "  ${D}[dry-run] merge refusal-scope hook into settings.json${NC}\n" >&2
    _step_ok "Refusal Scope" "hook + .ulk/config.json (mode: log) — ULK-241"
    return
  fi

  _backup_config "$settings"
  python3 - "$hooks_json" "$settings" <<'PY'
import json, sys, os

hooks_path, settings_path = sys.argv[1], sys.argv[2]
hooks_data = json.load(open(hooks_path))["hooks"]
settings = json.load(open(settings_path)) if os.path.exists(settings_path) else {}

existing_hooks = settings.get("hooks", {})
for event, handlers in hooks_data.items():
    if event not in existing_hooks:
        existing_hooks[event] = []
    for h in handlers:
        merged = []
        for hook in h.get("hooks", []):
            cmd = hook.get("command", "")
            exists = any(
                cmd == hk.get("command", "")
                for existing_h in existing_hooks[event]
                for hk in existing_h.get("hooks", [])
            )
            if not exists:
                merged.append(hook)
        if merged:
            existing_hooks[event].append({
                "matcher": h.get("matcher", ""),
                "hooks": merged
            })

settings["hooks"] = existing_hooks
json.dump(settings, open(settings_path, "w"), indent=2)
PY
  _step_ok "Refusal Scope" "hook installé (mode: log) | config: .ulk/config.json | rapport: ./framework/tools/refusal-report.sh"
}

_enable_memory_loop() {
  local src="$SCRIPT_DIR/.claude/hooks-examples/memory-loop.json"
  local settings="$CLAUDE_DIR/settings.json"
  if [ ! -f "$src" ]; then
    _step_warn "Memory loop" "hooks-examples/memory-loop.json introuvable"
    return
  fi
  if command -v python3 >/dev/null 2>&1; then
    if [ "$OPT_DRY" = true ]; then
      printf "  ${D}[dry-run] merge memory-loop hooks into settings.json${NC}\n" >&2
    else
      _backup_config "$settings"
      python3 - "$src" "$settings" <<'PY'
import json, sys, os

hooks_path, settings_path = sys.argv[1], sys.argv[2]
hooks_data = json.load(open(hooks_path)).get("hooks", {})
settings = json.load(open(settings_path)) if os.path.exists(settings_path) else {}

existing_hooks = settings.get("hooks", {})
for event, handlers in hooks_data.items():
    if event not in existing_hooks:
        existing_hooks[event] = []
    # Avoid duplicates by checking matcher + command
    existing_matchers = {(h.get("matcher", ""), h.get("command", "")) for h in existing_hooks[event]}
    for h in handlers:
        key = (h.get("matcher", ""), h.get("command", ""))
        if key not in existing_matchers:
            existing_hooks[event].append(h)

settings["hooks"] = existing_hooks
json.dump(settings, open(settings_path, "w"), indent=2)
PY
      _step_ok "Memory loop" "hooks fusionnés dans settings.json"
    fi
  else
    run mkdir -p "$CLAUDE_DIR/hooks"
    run cp "$src" "$CLAUDE_DIR/hooks/memory-loop.json"
    _step_warn "Memory loop" "python3 absent — merge manuel requis dans ~/.claude/hooks/"
  fi
}

_enable_rtk_hook() {
  local hook_src="$SCRIPT_DIR/framework/tools/hooks/rtk-compress.sh"
  local hook_dst="$CLAUDE_DIR/hooks/rtk-compress.sh"
  local hooks_json="$SCRIPT_DIR/.claude/hooks-examples/rtk.json"
  local settings="$CLAUDE_DIR/settings.json"

  if [ ! -f "$hook_src" ]; then
    _step_warn "RTK hook" "framework/tools/hooks/rtk-compress.sh introuvable"
    return
  fi
  if ! command -v python3 >/dev/null 2>&1; then
    _step_warn "RTK hook" "python3 requis — non installé"
    return
  fi

  run mkdir -p "$CLAUDE_DIR/hooks"
  run cp "$hook_src" "$hook_dst"
  run chmod +x "$hook_dst"

  if [ "$OPT_DRY" = true ]; then
    printf "  ${D}[dry-run] merge rtk-compress hook into settings.json${NC}\n" >&2
    _step_ok "RTK hook" "PreToolUse Bash → rtk proxy hint (whitelist)"
    return
  fi

  _backup_config "$settings"
  python3 - "$hooks_json" "$settings" <<'PY'
import json, sys, os

hooks_path, settings_path = sys.argv[1], sys.argv[2]
hooks_data = json.load(open(hooks_path)).get("hooks", {})
settings = json.load(open(settings_path)) if os.path.exists(settings_path) else {}

existing_hooks = settings.get("hooks", {})
for event, handlers in hooks_data.items():
    if event not in existing_hooks:
        existing_hooks[event] = []
    for h in handlers:
        merged = []
        for hook in h.get("hooks", []):
            cmd = hook.get("command", "")
            exists = any(
                cmd == hk.get("command", "")
                for existing_h in existing_hooks[event]
                for hk in existing_h.get("hooks", [])
            )
            if not exists:
                merged.append(hook)
        if merged:
            existing_entry = next(
                (e for e in existing_hooks[event] if e.get("matcher") == h.get("matcher")),
                None,
            )
            if existing_entry:
                existing_entry.setdefault("hooks", []).extend(merged)
            else:
                existing_hooks[event].append({"matcher": h.get("matcher", "*"), "hooks": merged})

settings["hooks"] = existing_hooks
json.dump(settings, open(settings_path, "w"), indent=2)
PY
  if command -v rtk >/dev/null 2>&1; then
    _step_ok "RTK hook" "PreToolUse Bash actif (whitelist) — rtk binaire détecté"
  else
    _step_ok "RTK hook" "installé — rtk binaire absent, hook no-op (brew install rtk pour activer)"
  fi
}

_enable_xavier_hook() {
  local src="$SCRIPT_DIR/.claude/hooks-examples/xavier-session-check.json"
  local settings="$CLAUDE_DIR/settings.json"
  if [ ! -f "$src" ]; then
    _step_warn "Xavier hook" "hooks-examples/xavier-session-check.json introuvable"
    return
  fi
  if command -v python3 >/dev/null 2>&1; then
    if [ "$OPT_DRY" = true ]; then
      printf "  ${D}[dry-run] merge xavier-session-check hook into settings.json${NC}\n" >&2
    else
      _backup_config "$settings"
      python3 - "$src" "$settings" <<'PY'
import json, sys, os

hooks_path, settings_path = sys.argv[1], sys.argv[2]
hooks_data = json.load(open(hooks_path)).get("hooks", {})
settings = json.load(open(settings_path)) if os.path.exists(settings_path) else {}

existing_hooks = settings.get("hooks", {})
for event, handlers in hooks_data.items():
    if event not in existing_hooks:
        existing_hooks[event] = []
    existing_matchers = {(h.get("matcher", ""), json.dumps(h.get("hooks", []), sort_keys=True)) for h in existing_hooks[event]}
    for h in handlers:
        key = (h.get("matcher", ""), json.dumps(h.get("hooks", []), sort_keys=True))
        if key not in existing_matchers:
            existing_hooks[event].append(h)

settings["hooks"] = existing_hooks
json.dump(settings, open(settings_path, "w"), indent=2)
PY
      _step_ok "Xavier hook" "SessionStart context check fusionné dans settings.json"
    fi
  else
    run mkdir -p "$CLAUDE_DIR/hooks"
    run cp "$src" "$CLAUDE_DIR/hooks/xavier-session-check.json"
    _step_warn "Xavier hook" "python3 absent — merge manuel requis dans ~/.claude/hooks/"
  fi
}

_enable_statusline() {
  local src="$SCRIPT_DIR/framework/tools/statusline.sh"
  local dst="$CLAUDE_DIR/statusline-command.sh"
  local settings="$CLAUDE_DIR/settings.json"

  if [ ! -f "$src" ]; then
    _step_warn "Statusline" "framework/tools/statusline.sh introuvable"
    return
  fi

  if [ "$OPT_DRY" = true ]; then
    printf "  ${D}[dry-run] cp statusline.sh → %s${NC}\n" "$dst" >&2
    return
  fi

  # Backup existing script if present
  [ -f "$dst" ] && run cp "$dst" "${dst}.bak.$(date +%Y%m%d-%H%M%S)"

  run cp "$src" "$dst"
  run chmod +x "$dst"

  # Add statusLine to settings.json if missing
  if command -v python3 >/dev/null 2>&1 && [ -f "$settings" ]; then
    _backup_config "$settings"
    python3 - "$settings" "$dst" <<'PY'
import json, sys, os
settings_path, dst = sys.argv[1], sys.argv[2]
settings = json.load(open(settings_path)) if os.path.exists(settings_path) else {}
if "statusLine" not in settings:
    settings["statusLine"] = {"type": "command", "command": f"bash {dst}"}
    json.dump(settings, open(settings_path, "w"), indent=2)
PY
  fi

  _step_ok "Statusline" "ulk statusline → ~/.claude/statusline-command.sh (cwd · modèle · ctx% · P0 · git)"
}

_install_managed_agents() {
  local ma_dir="$SCRIPT_DIR/.ulk/managed-agents"
  local ids_file="$ma_dir/ids.json"

  # Create directory structure (gitignored)
  run mkdir -p "$ma_dir"

  if [ "$OPT_DRY" = true ]; then
    printf "  ${D}[dry-run] would create .ulk/managed-agents/ + check ant CLI${NC}\n" >&2
    _step_ok "Managed Agents" "structure .ulk/managed-agents/ créée (dry-run)"
    return
  fi

  # Initialize ids.json if absent
  if [ ! -f "$ids_file" ]; then
    printf '{"agents":{},"environments":{},"generated_at":null}\n' > "$ids_file"
  fi

  # Check for ant CLI (Anthropic Managed Agents CLI, beta)
  if command -v ant >/dev/null 2>&1; then
    local _ant_v
    _ant_v=$(ant --version 2>/dev/null | head -1 || echo "?")
    _step_ok "Managed Agents" "ant CLI détecté (${_ant_v}) · IDs → .ulk/managed-agents/ids.json"
  elif command -v npm >/dev/null 2>&1; then
    # Try to install @anthropic-ai/ant if available on registry
    if npm info @anthropic-ai/ant version >/dev/null 2>&1; then
      run npm install -g @anthropic-ai/ant
      _step_ok "Managed Agents" "@anthropic-ai/ant installé · IDs → .ulk/managed-agents/ids.json"
    else
      _step_warn "Managed Agents" "ant CLI beta non disponible publiquement — structure créée, SDK requis séparément"
      printf "  ${D}  Accès beta : https://docs.anthropic.com/managed-agents${NC}\n" >&2
      printf "  ${D}  SDK : npm install @anthropic-ai/sdk  (beta header: managed-agents-2026-04-01)${NC}\n" >&2
    fi
  else
    _step_warn "Managed Agents" "npm non détecté — installer Node.js puis relancer avec --with-managed-agents"
  fi

  _step_ok "Managed Agents" "structure → .ulk/managed-agents/ | run: node framework/cheatheet/generate-managed-agents.cjs"
}

_enable_sentinel() {
  local hook_src="$SCRIPT_DIR/framework/tools/hooks/sentinel.sh"
  local hook_dst="$CLAUDE_DIR/hooks/sentinel.sh"
  local hooks_json="$SCRIPT_DIR/.claude/hooks-examples/sentinel.json"
  local settings="$CLAUDE_DIR/settings.json"
  local config_src="$SCRIPT_DIR/.ulk/config.json"

  if [ ! -f "$hook_src" ]; then
    _step_warn "Sentinel" "tools/hooks/sentinel.sh introuvable"
    return
  fi
  if ! command -v python3 >/dev/null 2>&1; then
    _step_warn "Sentinel" "python3 requis — non installé"
    return
  fi

  run mkdir -p "$CLAUDE_DIR/hooks" ".ulk" ".ulk-reports"
  run cp "$hook_src" "$hook_dst"
  run chmod +x "$hook_dst"

  # Add sentinel key to .ulk/config.json (create or merge)
  python3 - "$config_src" <<'PY'
import json, sys, os
path = sys.argv[1]
cfg = json.load(open(path)) if os.path.exists(path) else {}
if "sentinel" not in cfg:
    cfg["sentinel"] = {
        "mode": "remind",
        "cleared_ttl_seconds": 1800,
        "log_file": ".ulk-reports/sentinel-log.jsonl"
    }
    with open(path, "w") as f:
        json.dump(cfg, f, indent=2)
PY

  if [ "$OPT_DRY" = true ]; then
    printf "  ${D}[dry-run] merge sentinel hook into settings.json${NC}\n" >&2
    _step_ok "Sentinel" "hook + .ulk/config.json (mode: remind) — ULK-243"
    return
  fi

  _backup_config "$settings"
  python3 - "$hooks_json" "$settings" <<'PY'
import json, sys, os

hooks_path, settings_path = sys.argv[1], sys.argv[2]
hooks_data = json.load(open(hooks_path))["hooks"]
settings = json.load(open(settings_path)) if os.path.exists(settings_path) else {}

existing_hooks = settings.get("hooks", {})
for event, handlers in hooks_data.items():
    if event not in existing_hooks:
        existing_hooks[event] = []
    for h in handlers:
        merged = []
        for hook in h.get("hooks", []):
            cmd = hook.get("command", "")
            exists = any(
                cmd == hk.get("command", "")
                for existing_h in existing_hooks[event]
                for hk in existing_h.get("hooks", [])
            )
            if not exists:
                merged.append(hook)
        if merged:
            existing_hooks[event].append({
                "matcher": h.get("matcher", ""),
                "hooks": merged
            })

settings["hooks"] = existing_hooks
json.dump(settings, open(settings_path, "w"), indent=2)
PY
  _step_ok "Sentinel" "hook installé (mode: remind) | config: .ulk/config.json | rapport: .ulk-reports/sentinel-log.jsonl — ULK-243"
}
