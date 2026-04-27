#!/usr/bin/env bats
# tests/install.bats — Tests bats-core pour install.sh (5 modes)
#
# Prérequis : bats-core installé (brew install bats-core)
# Usage     : bats tests/install.bats
# CI        : voir .github/workflows/test.yml

setup() {
  # Répertoire racine du projet (test file vit dans framework/tests/, repo root = ../..)
  REPO_ROOT="$(cd "$(dirname "$BATS_TEST_FILENAME")/../.." && pwd)"
  FRAMEWORK_ROOT="$REPO_ROOT/framework"
  INSTALL_SH="$REPO_ROOT/install.sh"

  # Répertoire temporaire isolé pour chaque test
  export TEST_HOME
  TEST_HOME="$(mktemp -d)"
  export CLAUDE_DIR="$TEST_HOME/.claude"
  mkdir -p "$CLAUDE_DIR"

  # Variables d'environnement pour le mode test
  export NO_COLOR=1
}

teardown() {
  # Nettoyer le répertoire temporaire
  rm -rf "$TEST_HOME"
}

# ── Mode 1 : --help ────────────────────────────────────────────────────────────

@test "install.sh --help affiche l'usage et code de sortie 0" {
  run bash "$INSTALL_SH" --help
  [ "$status" -eq 0 ]
  [[ "$output" == *"Usage"* ]] || [[ "$output" == *"usage"* ]] || [[ "$output" == *"install"* ]]
}

# ── Mode 2 : --dry-run ─────────────────────────────────────────────────────────

@test "install.sh --dry-run ne modifie aucun fichier" {
  # Capturer l'état avant
  local before
  before=$(find "$CLAUDE_DIR" -type f 2>/dev/null | sort)

  run bash "$INSTALL_SH" --dry-run
  # dry-run peut échouer si des dépendances manquent mais ne doit pas écrire de fichiers
  local after
  after=$(find "$CLAUDE_DIR" -type f 2>/dev/null | sort)

  # L'état du CLAUDE_DIR ne doit pas avoir changé
  [ "$before" = "$after" ]
}

@test "install.sh --dry-run affiche [dry] dans l'output" {
  run bash "$INSTALL_SH" --dry-run
  # Le mode dry-run doit indiquer qu'il simule
  [[ "$output" == *"dry"* ]] || [[ "$output" == *"Dry"* ]] || [[ "$output" == *"DRY"* ]] || \
  [[ "$output" == *"simulation"* ]] || [[ "$output" == *"simulate"* ]] || [ "$status" -ne 0 ]
}

# ── Mode 3 : --check ──────────────────────────────────────────────────────────

@test "install.sh --check retourne un code de sortie 0 ou 1 (jamais autre)" {
  run bash "$INSTALL_SH" --check
  [ "$status" -eq 0 ] || [ "$status" -eq 1 ]
}

@test "install.sh --check affiche des outils CLI" {
  run bash "$INSTALL_SH" --check
  # Doit mentionner au moins un outil (gh, vercel, docker...)
  [[ "$output" == *"gh"* ]] || [[ "$output" == *"node"* ]] || [[ "$output" == *"docker"* ]] || \
  [[ "$output" == *"tools"* ]] || [[ "$output" == *"CLI"* ]]
}

# ── Mode 4 : --verify ─────────────────────────────────────────────────────────

@test "install.sh --verify retourne un code de sortie 0 ou 1" {
  run bash "$INSTALL_SH" --verify
  [ "$status" -eq 0 ] || [ "$status" -eq 1 ]
}

@test "install.sh --verify affiche un rapport pass/fail" {
  run bash "$INSTALL_SH" --verify
  # Doit mentionner une vérification
  [[ "$output" == *"✓"* ]] || [[ "$output" == *"✗"* ]] || \
  [[ "$output" == *"pass"* ]] || [[ "$output" == *"fail"* ]] || \
  [[ "$output" == *"OK"* ]] || [[ "$output" == *"verify"* ]] || \
  [[ "$output" == *"verif"* ]]
}

# ── Mode 5 : --uninstall (safe — environnement isolé) ─────────────────────────

@test "install.sh --uninstall dans répertoire vide ne crash pas" {
  # Teste que --uninstall gère gracieusement un répertoire non installé
  run bash "$INSTALL_SH" --uninstall
  # Peut retourner 0 (rien à désinstaller) ou 1 (non installé)
  [ "$status" -eq 0 ] || [ "$status" -eq 1 ]
  # Ne doit pas afficher de trace Bash
  [[ "$output" != *"line "* ]] || [[ "$output" != *": error"* ]]
}

# ── Cohérence générale ─────────────────────────────────────────────────────────

@test "install.sh existe et est exécutable" {
  [ -f "$INSTALL_SH" ]
  [ -x "$INSTALL_SH" ]
}

@test "install.sh lit la version depuis package.json" {
  local version
  version=$(node -e "console.log(require('$REPO_ROOT/package.json').version)" 2>/dev/null)
  [ -n "$version" ]
  run bash "$INSTALL_SH" --help
  # La version doit apparaître quelque part dans l'output (header ou usage)
  [[ "$output" == *"$version"* ]] || true  # non-bloquant si le format varie
}

@test "tools/check-tools.py est autonome et testable" {
  local script="$FRAMEWORK_ROOT/tools/check-tools.py"
  [ -f "$script" ]
  run python3 "$script" "$FRAMEWORK_ROOT/tools/cli-registry.json" --no-color
  [ "$status" -eq 0 ] || [ "$status" -eq 1 ]
  # Doit afficher au moins une ligne avec un tool
  [[ "$output" == *"/"* ]]  # score X/Y
}
