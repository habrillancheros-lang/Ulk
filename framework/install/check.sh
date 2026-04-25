# shellcheck shell=bash
# install/check.sh — Check, verify, install-deps, status commands
# Sourced by install.sh — requires: SCRIPT_DIR, CLAUDE_DIR, ULK_DIR, AGENTS_DIR, SKILLS_DIR, OPT_DRY, header(), _gum_ok(), _step_ok()

cmd_check() {
  header
  printf "  ${C}${B}CLI Tools & Skills${NC}\n\n"

  local registry="$SCRIPT_DIR/framework/tools/cli-registry.json"
  local check_script="$SCRIPT_DIR/framework/tools/check-tools.py"

  if [ -f "$registry" ] && command -v python3 >/dev/null 2>&1 && [ -f "$check_script" ]; then
    # Mode --impact : rapport d'impact sur les agents
    if [ "${OPT_IMPACT:-false}" = true ]; then
      python3 "$check_script" --impact "$registry" ${NO_COLOR+--no-color}
      return
    fi
    python3 "$check_script" "$registry" ${NO_COLOR+--no-color}
  else
    # Minimal fallback without python3 or registry
    printf "  ${B}Key tools:${NC}\n"
    local ok=0 total=0
    for cmd in gh node python3 vercel docker go; do
      total=$((total + 1))
      if command -v "$cmd" >/dev/null 2>&1; then
        printf "  ${OK}  %s\n" "$cmd"
        ok=$((ok + 1))
      else
        printf "  ${WARN}  %s  ${D}not found${NC}\n" "$cmd"
      fi
    done
    echo
    printf "  %s/%s tools found\n" "$ok" "$total"
    [ ! -f "$registry" ] && printf "  ${D}(tools/cli-registry.json not found for full check)${NC}\n"
  fi

  # Skills
  echo
  printf "  ${C}${B}Installed skills:${NC}\n\n"
  local n=0
  for d in "$SKILLS_DIR"/ulk-*/ "$SKILLS_DIR"/addy-*/ "$SKILLS_DIR"/a11y-*/ "$SKILLS_DIR"/figma-*/ "$SKILLS_DIR"/kepano-*/ "$SKILLS_DIR"/nothing-*/ "$SKILLS_DIR"/swift-*/ "$SKILLS_DIR"/flutter-*/; do
    [ -d "$d" ] || continue
    printf "  ${OK}  %s\n" "$(basename "$d")"
    n=$((n + 1))
  done
  [ $n -eq 0 ] && printf "  ${WARN}  No ulk skills  ${D}(./install.sh to install)${NC}\n"
  echo
}

# ── Install Dependencies ───────────────────────────────────────────────────────

cmd_install_deps() {
  header
  local target_dir="${DEPS_DIR:-$PWD}"
  printf "  ${C}${B}Smart detection — CLIs recommandés pour ce projet${NC}\n"
  printf "  ${D}%s${NC}\n\n" "$target_dir"

  local registry="$SCRIPT_DIR/framework/tools/cli-registry.json"
  local check_script="$SCRIPT_DIR/framework/tools/check-tools.py"

  if [ ! -f "$registry" ]; then
    printf "  ${ERR}  registry introuvable : %s\n" "$registry" >&2; exit 1
  fi
  if ! command -v python3 >/dev/null 2>&1; then
    printf "  ${ERR}  python3 requis pour --install-deps\n" >&2; exit 1
  fi

  # ── Phase 1 : Analyse des fichiers projet ─────────────────────────────────────
  python3 "$check_script" --analyze-deps "$target_dir" "$registry"

  # ── Phase 2 : Installer les CLIs manquants ? ──────────────────────────────────
  local missing_json
  missing_json="$(python3 "$check_script" --analyze-deps "$target_dir" "$registry" --json 2>/dev/null)"

  # Filter to missing only
  local missing_count
  missing_count="$(echo "$missing_json" | python3 -c "
import sys, json
data = json.load(sys.stdin)
print(len([t for t in data if not t['available']]))
" 2>/dev/null || echo "0")"

  if [ "$missing_count" = "0" ]; then
    printf "  ${G}${B}Tous les CLIs détectés sont déjà installés.${NC}\n\n"
    return
  fi

  # Ask confirmation (unless dry-run)
  local do_install=false
  if [ "$OPT_DRY" = true ]; then
    do_install=false
  elif _gum_ok; then
    gum confirm "  Installer les ${missing_count} CLI(s) manquants ?" --default=yes \
      && do_install=true || do_install=false
  else
    printf "  Installer les %s CLI(s) manquants ? [O/n] " "$missing_count"
    local ans; read -r ans
    [ "${ans:-O}" != "n" ] && [ "${ans:-O}" != "N" ] && do_install=true
  fi

  if [ "$do_install" = false ] && [ "$OPT_DRY" = false ]; then
    printf "\n  ${D}Annulé. Installez manuellement les CLIs listés ci-dessus.${NC}\n\n"
    return
  fi

  echo
  printf "  ${D}────────────────────────────────────────────────${NC}\n\n"

  # Detect OS
  local os_type="linux"
  [[ "$OSTYPE" == darwin* ]] && os_type="macos"

  local installed=0 skipped=0

  while IFS= read -r line; do
    local t_id t_name t_check t_inst_global t_inst_macos t_inst_note
    # shellcheck disable=SC2034
    t_id="$(echo "$line" | python3 -c "import sys,json;d=json.loads(sys.stdin.read());print(d.get('id',''))")"
    t_name="$(echo "$line" | python3 -c "import sys,json;d=json.loads(sys.stdin.read());print(d.get('name',d.get('id','')))")"
    t_check="$(echo "$line" | python3 -c "import sys,json;d=json.loads(sys.stdin.read());print(d.get('check',''))")"
    t_inst_global="$(echo "$line" | python3 -c "import sys,json;d=json.loads(sys.stdin.read());print(d.get('install',{}).get('global',''))")"
    t_inst_macos="$(echo "$line" | python3 -c "import sys,json;d=json.loads(sys.stdin.read());print(d.get('install',{}).get('macos',''))")"
    t_inst_note="$(echo "$line" | python3 -c "import sys,json;d=json.loads(sys.stdin.read());print(d.get('install',{}).get('note',''))")"

    # Skip already available (sh -c : subshell isolation, fail-closed on commandes vides)
    [ -n "$t_check" ] && sh -c "$t_check" >/dev/null 2>&1 && continue

    # Pick install command
    local install_cmd=""
    [ "$os_type" = "macos" ] && install_cmd="$t_inst_macos"
    [ -z "$install_cmd" ] && install_cmd="$t_inst_global"

    if [ -z "$install_cmd" ]; then
      printf "  ${WARN}  %-28s ${D}install manuelle${NC}\n" "$t_name"
      [ -n "$t_inst_note" ] && printf "  ${D}       %s${NC}\n" "$t_inst_note"
      skipped=$((skipped + 1))
      continue
    fi

    if [ "$OPT_DRY" = true ]; then
      printf "  ${D}[dry-run]${NC}  %-24s  ${D}%s${NC}\n" "$t_name" "$install_cmd"
    else
      printf "  ${ARR}  %-28s ${D}%s${NC}\n" "$t_name" "$install_cmd"
      if sh -c "$install_cmd" >/dev/null 2>&1; then
        printf "  ${OK}  %-28s ${D}installé${NC}\n" "$t_name"
        installed=$((installed + 1))
      else
        printf "  ${ERR}  %-28s ${D}échec — lancez manuellement : %s${NC}\n" "$t_name" "$install_cmd"
      fi
    fi
  done < <(echo "$missing_json" | python3 -c "
import sys, json
data = json.load(sys.stdin)
for t in data:
    if not t['available']:
        print(json.dumps(t))
")

  echo
  printf "  ${D}────────────────────────────────────────────────${NC}\n\n"
  if [ "$OPT_DRY" = true ]; then
    printf "  ${Y}${B}Dry-run — rien n'a été modifié.${NC}\n"
  else
    printf "  ${G}${B}%s outil(s) installé(s)${NC}" "$installed"
    [ "$skipped" -gt 0 ] && printf "   ${Y}%s install(s) manuelle(s) requise(s)${NC}" "$skipped"
    echo
    printf "\n  ${D}→ ./install.sh --check  pour vérifier${NC}\n"
  fi
  echo
}

# ── Verify ─────────────────────────────────────────────────────────────────────

cmd_verify() {
  header
  printf "  ${C}${B}Verifying installation${NC}\n\n"

  local pass=0 fail=0

  _check() {
    local label="$1" ok="$2" detail="${3:-}"
    if [ "$ok" = true ]; then
      printf "  ${OK}  %-24s ${D}%s${NC}\n" "$label" "$detail"
      pass=$((pass + 1))
    else
      printf "  ${ERR}  %-24s ${D}%s${NC}\n" "$label" "${detail:-not found}"
      fail=$((fail + 1))
    fi
  }

  local n_agents n_skills installed_ver

  [ -d "$ULK_DIR" ] \
    && _check "Commands dir" true "$ULK_DIR" \
    || _check "Commands dir" false "$ULK_DIR"

  [ -f "$ULK_DIR/agents/bruce.md" ] \
    && _check "bruce.md" true \
    || _check "bruce.md" false

  [ -f "$ULK_DIR/agents/00-godspeed.md" ] \
    && _check "godspeed.md" true \
    || _check "godspeed.md" false

  n_agents=$(find "$AGENTS_DIR" -maxdepth 1 -name 'ulk-*.md' -type f 2>/dev/null | wc -l | tr -d ' ')
  [ "$n_agents" -gt 0 ] \
    && _check "Subagents" true "$n_agents memory agents" \
    || _check "Subagents" false "none found"

  n_skills=$(find "$SKILLS_DIR" -maxdepth 1 -name 'ulk-*' -type d 2>/dev/null | wc -l | tr -d ' ')
  [ "$n_skills" -gt 0 ] \
    && _check "Skills (ulk)" true "$n_skills skills" \
    || _check "Skills (ulk)" false "none found"

  # Community skills — count all families
  local n_community=0
  for d in "$SKILLS_DIR"/figma-*/ "$SKILLS_DIR"/swift-*/ "$SKILLS_DIR"/flutter-*/ "$SKILLS_DIR"/addy-*/ "$SKILLS_DIR"/a11y-*/ "$SKILLS_DIR"/kepano-*/ "$SKILLS_DIR"/nothing-*/; do
    [ -d "$d" ] && n_community=$((n_community + 1))
  done
  [ -d "$SKILLS_DIR/context-audit" ] && n_community=$((n_community + 1))
  [ "$n_community" -gt 0 ] \
    && _check "Skills (community)" true "$n_community skills" \
    || _check "Skills (community)" false "none found"

  installed_ver="unknown"
  [ -f "$ULK_DIR/.version" ] && installed_ver="$(cat "$ULK_DIR/.version")"
  [ "$installed_ver" != "unknown" ] \
    && _check "Version" true "v$installed_ver" \
    || _check "Version" false

  # Prerequisites
  command -v node >/dev/null 2>&1 \
    && _check "Node.js" true "$(node --version 2>/dev/null)" \
    || _check "Node.js" false "required for agent compilation"

  command -v claude >/dev/null 2>&1 \
    && _check "Claude CLI" true "$(claude --version 2>/dev/null | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -1)" \
    || _check "Claude CLI" false "required for ulk"

  # LLM local — optionnel, n'affecte pas pass/fail
  echo
  printf "  ${D}LLM local (optionnel — 0 tokens Claude) :${NC}\n"
  if apfel -q "ok" >/dev/null 2>&1; then
    printf "  ${OK}  %-24s ${D}Apple Intelligence — micro-tâches courtes${NC}\n" "apfel"
  else
    printf "  ${D}○   %-24s ${D}brew install Arthur-Ficial/tap/apfel${NC}\n" "apfel"
  fi
  if ollama list 2>/dev/null | grep -q "gemma3:1b"; then
    printf "  ${OK}  %-24s ${D}Gemma 3 1B — commit messages, diffs longs (128K ctx)${NC}\n" "ollama gemma3:1b"
  else
    printf "  ${D}○   %-24s ${D}brew install ollama && ollama pull gemma3:1b${NC}\n" "ollama gemma3:1b"
  fi

  echo
  if _gum_ok; then
    if [ $fail -eq 0 ]; then
      gum style \
        --border double \
        --border-foreground "#A9DC76" \
        --padding "1 5" \
        --margin "1 2" \
        --align center \
        "$(gum style --bold --foreground "#A9DC76" "✓  Tout est en ordre")" \
        "$(gum style --foreground "#626880" "${pass} vérifications passées")"
    else
      gum style \
        --border double \
        --border-foreground "#FF5F87" \
        --padding "1 5" \
        --margin "1 2" \
        --align center \
        "$(gum style --bold --foreground "#FF5F87" "✗  ${fail} problème(s) détecté(s)")" \
        "$(gum style --foreground "#626880" "${pass} passés  ·  ./install.sh pour corriger")"
    fi
  else
    printf "  ${D}────────────────────────────────────────────────${NC}\n"
    echo
    [ $fail -eq 0 ] \
      && printf "  ${G}${B}✓  Installation OK${NC}  ${D}(%s checks)${NC}\n" "$pass" \
      || { printf "  ${R}${B}✗  %s check(s) failed${NC}  ${D}(%s passed)${NC}\n" "$fail" "$pass"
           printf "  ${D}  Run ./install.sh to fix.${NC}\n"; }
  fi
  echo

  [ $fail -eq 0 ]
}

# ── Status ─────────────────────────────────────────────────────────────────────

cmd_status() {
  header

  # ── Gather data ───────────────────────────────────────────────────────────────
  local n_cmds=0 n_agents=0 n_skills_ulk=0 n_community=0 installed_ver="—"
  [ -d "$ULK_DIR" ] && n_cmds=$(find "$ULK_DIR" -name "*.md" 2>/dev/null | wc -l | tr -d ' ')
  n_agents=$(find "$AGENTS_DIR" -maxdepth 1 -name 'ulk-*.md' -type f 2>/dev/null | wc -l | tr -d ' ')
  n_skills_ulk=$(find "$SKILLS_DIR" -maxdepth 1 -name 'ulk-*' -type d 2>/dev/null | wc -l | tr -d ' ')
  for d in "$SKILLS_DIR"/figma-*/ "$SKILLS_DIR"/swift-*/ "$SKILLS_DIR"/flutter-*/ \
            "$SKILLS_DIR"/addy-*/ "$SKILLS_DIR"/a11y-*/ "$SKILLS_DIR"/kepano-*/ \
            "$SKILLS_DIR"/nothing-*/; do
    [ -d "$d" ] && n_community=$((n_community + 1))
  done
  [ -d "$SKILLS_DIR/context-audit" ] && n_community=$((n_community + 1))
  [ -f "$ULK_DIR/.version" ] && installed_ver="$(cat "$ULK_DIR/.version")"

  local n_total_skills=$((n_skills_ulk + n_community))

  # ── Installation table ────────────────────────────────────────────────────────
  if _gum_ok; then
    local tbl
    tbl="Composant|État|Détail"
    [ "$n_cmds" -gt 0 ] \
      && tbl="$tbl"$'\n'"✓|Agents|${n_cmds} commandes  ·  ${n_agents} subagents" \
      || tbl="$tbl"$'\n'"✗|Agents|non installé  →  ./install.sh"
    [ "$n_total_skills" -gt 0 ] \
      && tbl="$tbl"$'\n'"✓|Skills|${n_skills_ulk} ulk  ·  ${n_community} community" \
      || tbl="$tbl"$'\n'"✗|Skills|non installé  →  ./install.sh"
    [ "$installed_ver" != "—" ] \
      && tbl="$tbl"$'\n'"✓|Version|v${installed_ver}" \
      || tbl="$tbl"$'\n'"○|Version|inconnue"
    echo "$tbl" | gum table -p -s "|" \
      --border rounded \
      --border.foreground 8 \
      --header.foreground 6
  else
    printf "  ${B}Installation${NC}\n\n"
    printf "  ${OK}  %-12s  ${D}%s commandes · %s subagents${NC}\n" "Agents" "$n_cmds" "$n_agents"
    printf "  ${OK}  %-12s  ${D}%s ulk · %s community${NC}\n" "Skills" "$n_skills_ulk" "$n_community"
    printf "  ${OK}  %-12s  ${D}v%s${NC}\n" "Version" "$installed_ver"
  fi

  echo

  # ── CLIs recommandés manquants ────────────────────────────────────────────────
  local registry="$SCRIPT_DIR/framework/tools/cli-registry.json"
  local check_script="$SCRIPT_DIR/framework/tools/check-tools.py"
  if [ -f "$registry" ] && command -v python3 >/dev/null 2>&1 && [ -f "$check_script" ]; then
    printf "  ${C}${B}CLIs${NC}\n\n"
    python3 "$check_script" "$registry" --missing-recommended ${NO_COLOR+--no-color} || true
  fi
  echo
}

