#!/usr/bin/env bash
# worktree-guard.sh — SessionStart/SessionEnd hook: détecte les sessions Claude
# concurrentes sur un même working tree et recommande l'isolation par worktree (#228)
#
# Installed to ~/.claude/hooks/worktree-guard.sh by install.sh --with-worktree-guard
#
# Comportement (propose-only, 0 token si pas de collision) :
#   SessionStart : enregistre un lock .ulk/sessions/<session_id> dans le repo
#                  principal, purge les locks morts (PID éteint ou > 24h), et si
#                  ≥ 1 autre session vivante partage le même arbre → émet un
#                  avertissement recommandant `ulk wt new <slug>`.
#   SessionEnd   : supprime son propre lock.
#
# Une session déjà DANS un worktree lié est isolée → aucun lock, aucun message.
# Fail-safe: any error → silent exit 0

set +e
command -v python3 >/dev/null 2>&1 || exit 0
command -v git >/dev/null 2>&1 || exit 0

HOOK_INPUT="$(cat)"
export HOOK_INPUT
# PID du processus Claude (parent du wrapper) — pas celui du wrapper ni de python,
# qui meurent dès la fin du hook et rendraient tous les locks "morts".
export HOOK_PPID="$PPID"

python3 - <<'PY'
import json, os, sys, time, subprocess
from pathlib import Path

try:
    try:
        data = json.loads(os.environ.get("HOOK_INPUT", ""))
    except Exception:
        sys.exit(0)

    event = data.get("hook_event_name", "SessionStart")
    sid = data.get("session_id", "")
    cwd = data.get("cwd") or os.getcwd()
    if not sid:
        sys.exit(0)

    def git(*args):
        r = subprocess.run(["git", "-C", cwd, *args],
                           capture_output=True, text=True, timeout=3)
        if r.returncode != 0:
            raise RuntimeError(r.stderr.strip())
        return r.stdout.strip()

    try:
        git_dir = git("rev-parse", "--git-dir")
        common = git("rev-parse", "--git-common-dir")
    except Exception:
        sys.exit(0)  # pas un repo git → rien à garder

    git_dir = os.path.abspath(os.path.join(cwd, git_dir))
    common = os.path.abspath(os.path.join(cwd, common))
    if git_dir != common:
        sys.exit(0)  # worktree lié → session déjà isolée, bon élève

    main_repo = os.path.dirname(common)
    locks = Path(main_repo) / ".ulk" / "sessions"

    if event == "SessionEnd":
        try:
            (locks / sid).unlink(missing_ok=True)
        except Exception:
            pass
        sys.exit(0)

    # SessionStart — enregistrer, purger, compter.
    locks.mkdir(parents=True, exist_ok=True)
    (locks / sid).write_text(os.environ.get("HOOK_PPID", "") or str(os.getppid()))

    def alive(pid):
        try:
            os.kill(int(pid), 0)
            return True
        except Exception:
            return False

    others = 0
    now = time.time()
    for f in locks.iterdir():
        if not f.is_file():
            continue
        stale = now - f.stat().st_mtime > 86400
        if stale or not alive(f.read_text().strip() or "0"):
            f.unlink(missing_ok=True)
            continue
        if f.name != sid:
            others += 1

    if others:
        s = "s" if others > 1 else ""
        print(f"""⚠️ WORKTREE GUARD — {others} autre{s} session{s} Claude active{s} sur ce working tree ({main_repo}).
Risques de collision : checkout concurrent (git est mono-branche par arbre), `git add` qui embarque le travail d'une autre session, .git/hooks écrasés.
Recommandé : isoler cette session dans son propre worktree —
  `ulk wt new <slug>` puis `cd` + relancer, ou outil natif EnterWorktree.
À défaut : add explicite par fichier, vérifier la branche avant/après commit.""")
    sys.exit(0)
except Exception:
    sys.exit(0)
PY
exit 0
