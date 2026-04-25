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

  local registry="$SCRIPT_DIR/framework/tools/cli-registry.json"
  local check_script="$SCRIPT_DIR/framework/tools/check-tools.py"

  if [ ! -f "$registry" ]; then
    printf "  ${ERR}  registry introuvable : %s\n" "$registry" >&2; exit 1
  fi
  if ! command -v python3 >/dev/null 2>&1; then
    printf "  ${ERR}  python3 requis\n" >&2; exit 1
  fi

  # ── Scan ──────────────────────────────────────────────────────────────────────
  local tmp_json
  tmp_json="$(mktemp)"

  if _gum_ok; then
    gum spin --spinner pulse \
      --title "$(gum style --foreground "#AF5FFF" "✦") Scan des CLIs recommandés…" -- \
      sh -c "python3 '$check_script' '$registry' --missing-json > '$tmp_json' 2>/dev/null" || true
  else
    printf "  ${ARR} Scan des CLIs…\n"
    python3 "$check_script" "$registry" --missing-json > "$tmp_json" 2>/dev/null || true
  fi

  local count installable_count
  count="$(python3 -c "import json; print(len(json.load(open('$tmp_json'))))" 2>/dev/null || echo 0)"
  installable_count="$(python3 -c "import json; print(len([x for x in json.load(open('$tmp_json')) if x.get('install_cmd')]))" 2>/dev/null || echo 0)"

  # ── Tout installé ─────────────────────────────────────────────────────────────
  if [ "$count" = "0" ]; then
    rm -f "$tmp_json"
    if _gum_ok; then
      echo
      gum style \
        --border double --border-foreground "#A9DC76" \
        --padding "1 5" --margin "1 2" --align center \
        "$(gum style --bold --foreground "#A9DC76" "✓  Tous les CLIs recommandés sont installés")"
    else
      printf "\n  ${G}${B}✓  Tous les CLIs recommandés sont installés.${NC}\n\n"
    fi
    return
  fi

  # ── Construire choices + map (display_line → install_cmd) ─────────────────────
  # 3 fichiers temporaires :
  #   tmp_choices : lignes affichées par gum choose (une par outil)
  #   tmp_selected: sous-ensemble pré-sélectionné (outils installables)
  #   tmp_map     : display_line TAB install_cmd  (lookup O(1) dans la boucle)
  local tmp_choices tmp_selected tmp_map
  tmp_choices="$(mktemp)"
  tmp_selected="$(mktemp)"
  tmp_map="$(mktemp)"

  python3 - "$tmp_json" "$tmp_choices" "$tmp_selected" "$tmp_map" <<'PYEOF'
import json, sys

with open(sys.argv[1]) as f:
    tools = json.load(f)

with open(sys.argv[2], "w") as cf, \
     open(sys.argv[3], "w") as sf, \
     open(sys.argv[4], "w") as mf:
    for t in tools:
        name = t["name"]
        cmd  = t.get("install_cmd", "")
        note = t.get("note", "")
        prio = t.get("priority", "optional")
        disp = cmd or note or "(installation manuelle)"
        if len(disp) > 48:
            disp = disp[:47] + "…"
        prio_tag = "essential" if prio == "essential" else ""
        line = f"{name:<22}  {disp}"
        cf.write(line + "\n")
        mf.write(line + "\t" + cmd + "\n")
        if cmd:
            sf.write(line + "\n")
PYEOF

  # ── Sélecteur gum choose ──────────────────────────────────────────────────────
  local selected_lines=""

  if [ "$installable_count" = "0" ]; then
    printf "  ${WARN}  Aucun outil installable automatiquement :\n\n"
    while IFS= read -r line; do
      printf "  ${D}—  %s${NC}\n" "$line"
    done < "$tmp_choices"
    rm -f "$tmp_json" "$tmp_choices" "$tmp_selected" "$tmp_map"
    echo
    return

  elif [ "$OPT_DRY" = true ] || [ "${OPT_NO_INTERACTIVE:-false}" = true ]; then
    # Mode non-interactif / dry-run : sélectionner tous les outils installables
    printf "\n  ${B}CLIs manquants :${NC}\n\n"
    while IFS= read -r line; do printf "  ${WARN}  %s\n" "$line"; done < "$tmp_choices"
    echo
    selected_lines="$(cat "$tmp_selected")"

  elif _gum_ok; then
    # Sélecteur interactif gum
    local selected_csv
    selected_csv="$(tr '\n' ',' < "$tmp_selected" | sed 's/,$//')"
    gum style --foreground "#626880" --margin "0 2" \
      "  $(gum style --foreground "#AF5FFF" "${count}") CLI(s) manquant(s)  ·  $(gum style --foreground "#AF5FFF" "${installable_count}") installable(s) automatiquement"
    echo
    selected_lines="$(gum choose --no-limit \
      --header "  ↑↓ naviguer   espace (dés)sélectionner   entrée confirmer" \
      --cursor.foreground 212 \
      --selected.foreground 212 \
      --selected="$selected_csv" \
      --height 15 \
      < "$tmp_choices")" || true

  else
    # Fallback sans gum : afficher la liste + confirm globale
    printf "\n  ${B}CLIs manquants :${NC}\n\n"
    while IFS= read -r line; do printf "  ${WARN}  %s\n" "$line"; done < "$tmp_choices"
    echo
    printf "  Installer les %s CLI(s) installables ? [O/n] " "$installable_count"
    local ans; read -r ans
    if [ "${ans:-O}" = "n" ] || [ "${ans:-O}" = "N" ]; then
      printf "\n  ${D}Annulé.${NC}\n\n"
      rm -f "$tmp_json" "$tmp_choices" "$tmp_selected" "$tmp_map"
      return
    fi
    selected_lines="$(cat "$tmp_selected")"
  fi

  if [ -z "$selected_lines" ]; then
    rm -f "$tmp_json" "$tmp_choices" "$tmp_selected" "$tmp_map"
    printf "\n  ${D}Annulé.${NC}\n\n"
    return
  fi

  echo
  printf "  ${D}────────────────────────────────────────────────${NC}\n\n"

  # ── Boucle d'installation ─────────────────────────────────────────────────────
  local n_ok=0 n_fail=0 n_skip=0

  while IFS= read -r sel_line; do
    [ -z "$sel_line" ] && continue

    # Lookup O(1) via map (display_line TAB install_cmd)
    local install_cmd
    install_cmd="$(grep -F "$sel_line" "$tmp_map" | cut -f2 | head -1)"

    if [ -z "$install_cmd" ]; then
      # Outil sans commande d'install automatique
      if _gum_ok; then
        gum style \
          "  $(gum style --foreground "#FFB86C" "○")  $(gum style --foreground "#626880" "$sel_line")  $(gum style --faint "installation manuelle requise")"
      else
        printf "  ${WARN}  %s  ${D}installation manuelle${NC}\n" "$sel_line"
      fi
      n_skip=$((n_skip + 1))
      continue
    fi

    # Nom seul (avant les espaces) pour l'affichage
    local t_name
    t_name="$(echo "$sel_line" | sed 's/  .*//' | xargs)"

    if [ "$OPT_DRY" = true ]; then
      printf "  ${D}[dry-run]  %-24s  %s${NC}\n" "$t_name" "$install_cmd"
      n_ok=$((n_ok + 1))
    elif _gum_ok; then
      local ret=0
      gum spin --spinner pulse \
        --title "  $(gum style --bold --foreground "#FFFDF5" "$t_name")  $(gum style --faint "$install_cmd")" -- \
        sh -c "${install_cmd} >/dev/null 2>&1" || ret=$?
      if [ "$ret" -eq 0 ]; then
        gum style \
          "  $(gum style --foreground "#A9DC76" "✓")  $(gum style --bold --foreground "#FFFDF5" "$t_name")  $(gum style --foreground "#626880" "installé")"
        n_ok=$((n_ok + 1))
      else
        gum style \
          "  $(gum style --foreground "#FF5F87" "✗")  $(gum style --foreground "#626880" "$t_name")  $(gum style --faint "échec — lancez : ${install_cmd}")"
        n_fail=$((n_fail + 1))
      fi
    else
      printf "  ${ARR}  %-28s ${D}%s${NC}\n" "$t_name" "$install_cmd"
      if sh -c "${install_cmd}" >/dev/null 2>&1; then
        printf "  ${OK}  %-28s ${D}installé${NC}\n" "$t_name"
        n_ok=$((n_ok + 1))
      else
        printf "  ${ERR}  %-28s ${D}échec${NC}\n" "$t_name"
        n_fail=$((n_fail + 1))
      fi
    fi
  done <<< "$selected_lines"

  rm -f "$tmp_json" "$tmp_choices" "$tmp_selected" "$tmp_map"

  # ── Résumé final ──────────────────────────────────────────────────────────────
  echo
  printf "  ${D}────────────────────────────────────────────────${NC}\n\n"

  if [ "$OPT_DRY" = true ]; then
    printf "  ${Y}${B}Dry-run — rien n'a été modifié.${NC}\n"
  elif _gum_ok; then
    local _border="#A9DC76"
    [ "$n_fail" -gt 0 ] && _border="#FFB86C"
    local _l1="" _l2="" _l3=""
    [ "$n_ok"   -gt 0 ] && _l1="$(gum style --bold --foreground "#A9DC76" "${n_ok} outil(s) installé(s)")"
    [ "$n_fail" -gt 0 ] && _l2="$(gum style --foreground "#FF5F87" "${n_fail} échec(s) — lancez les commandes manuellement")"
    [ "$n_skip" -gt 0 ] && _l3="$(gum style --foreground "#626880" "${n_skip} installation(s) manuelle(s) requise(s)")"
    gum style \
      --border double \
      --border-foreground "$_border" \
      --padding "1 4" --margin "1 2" --align center \
      ${_l1:+"$_l1"} ${_l2:+"$_l2"} ${_l3:+"$_l3"}
  else
    printf "  ${G}${B}%s outil(s) installé(s)${NC}" "$n_ok"
    [ "$n_fail" -gt 0 ] && printf "   ${R}%s échec(s)${NC}" "$n_fail"
    [ "$n_skip" -gt 0 ] && printf "   ${Y}%s manuelle(s)${NC}" "$n_skip"
    echo
  fi

  echo
  printf "  ${D}→ ./install.sh --check  pour vérifier${NC}\n\n"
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

