---
name: environments-manager
description: Set up per-worktree environments for Claude Code, Cursor, or Codex. Use for worktree-ready repos, IDE environment config, worktree-up/down scripts, dev.sh wiring, or isolated database setup.
license: MIT
metadata:
  maintainer: izo
---

# Environments Manager

Set up per-worktree environments so a fresh worktree is instantly ready: env files copied, dependencies installed, isolated database created, and common commands one click away.

Supports Claude Code, Cursor, and Codex. **The shared scripts are identical on every IDE** — only the config file that points at them differs.

## Interactive Flow

**Ask before writing anything.** The right setup depends on the project.

### Step 1: What should happen in a fresh worktree?

Multi-select — first option is the default-on baseline:

| Option | What it adds to `scripts/worktree-up.sh` |
| :--- | :--- |
| Copy ignored env files from source checkout | `cp` of `.env`, `.env.local`, `.env.development.local` *(default — almost always wanted)* |
| Install dependencies | `pnpm install` / `bun install` / `npm install` based on lockfile |
| Create an isolated database for this worktree | Unique DB name from worktree dir, rewrite `DATABASE_URL` in `.env`, run `createdb` + import |
| Run codegen (Prisma, Drizzle, generated types) | `pnpm prisma:generate` / `bun run db:generate` / etc. |

If the user has project-specific steps (seed data, S3 sync, etc.), ask a follow-up free-form question.

### Step 2: Which IDEs should be wired up?

Multi-select: Claude Code · Cursor · Codex

### Step 3: Apply IDE-specific linking

For each selected IDE, load the matching reference file. Do not duplicate script logic — the IDE config just points at `scripts/worktree-up.sh`, `scripts/worktree-down.sh`, and `scripts/dev.sh`.

- **Claude Code** → `references/claude.md`
- **Cursor** → `references/cursor.md`
- **Codex** → `references/codex.md`

---

## Shared Shape

Every project ends up with:

```text
scripts/
├── worktree-up.sh        # idempotent setup
├── worktree-down.sh      # cleanup before worktree teardown
├── dev.sh                # start dev server on a free port
└── (project-specific helpers, all *.sh)
```

Plus one or more IDE config files. **All scripts MUST end in `.sh`** — IDE configs reference them by full filename.

## Environment Variable Cascade

```bash
WORKTREE_PATH="${CODEX_WORKTREE_PATH:-${CURSOR_WORKTREE_PATH:-$(pwd)}}"
SOURCE_PATH="${CODEX_SOURCE_TREE_PATH:-${ROOT_WORKTREE_PATH:-}}"
```

| Platform | Worktree path | Source path | Setup trigger |
| :--- | :--- | :--- | :--- |
| Codex | `$CODEX_WORKTREE_PATH` | `$CODEX_SOURCE_TREE_PATH` | `[setup]` in TOML, once per worktree |
| Cursor | `pwd` inside worktree | `$ROOT_WORKTREE_PATH` | `setup-worktree-unix` in JSON, once |
| Claude Code | `pwd` (hook `cd`s in) | `$CLAUDE_PROJECT_DIR` → re-exported as `$ROOT_WORKTREE_PATH` | `WorktreeCreate` hook, once |

**Claude Code**: use `WorktreeCreate` hook, NOT `SessionStart` (fires every session, not once per worktree).

---

## `scripts/worktree-up.sh`

Setup must be **idempotent**. Built from Step 1 selections.

```bash
#!/usr/bin/env bash
set -euo pipefail

WORKTREE_PATH="${CODEX_WORKTREE_PATH:-${CURSOR_WORKTREE_PATH:-$(pwd)}}"
SOURCE_PATH="${CODEX_SOURCE_TREE_PATH:-${ROOT_WORKTREE_PATH:-$HOME/Developer/saas/<repo>}}"

cd "$WORKTREE_PATH"

# Copy ignored env files (skip if already present)
for f in .env .env.local .env.development.local; do
  if [[ -f "$SOURCE_PATH/$f" && ! -f "$WORKTREE_PATH/$f" ]]; then
    cp "$SOURCE_PATH/$f" "$WORKTREE_PATH/$f"
    echo "copied $f"
  fi
done

# Install deps — detect package manager from lockfile
if   [[ -f pnpm-lock.yaml ]];                then pnpm install
elif [[ -f bun.lock || -f bun.lockb ]];      then bun install
elif [[ -f yarn.lock ]];                     then yarn install
elif [[ -f package-lock.json ]];             then npm install
fi

# Project-specific DB isolation and codegen go here (from Step 1)
```

**Isolated database section** (add if selected):
```bash
BRANCH=$(basename "$WORKTREE_PATH" | tr '/' '-')
DB_NAME="<project>_${BRANCH}"

if ! psql -lqt 2>/dev/null | cut -d\| -f1 | grep -qw "$DB_NAME"; then
  createdb "$DB_NAME"
  # import from dev source — never from prod (see guardrails below)
fi

# Rewrite only DATABASE_URL in copied .env
sed -i.bak "s|DATABASE_URL=.*|DATABASE_URL=postgresql://localhost/$DB_NAME|" .env && rm .env.bak
```

Reset escape hatch: `<PROJECT>_RESET_DB=1` drops and recreates.

---

## `scripts/worktree-down.sh`

Read DB names from the worktree `.env` — **never guess from branch names**.

```bash
#!/usr/bin/env bash
set -euo pipefail

WORKTREE_PATH="${CODEX_WORKTREE_PATH:-${CURSOR_WORKTREE_PATH:-$(pwd)}}"
cd "$WORKTREE_PATH"

[[ ! -f .env ]] && { echo "no .env in worktree, nothing to clean"; exit 0; }

db_name=$(grep -E '^DATABASE_URL=' .env | sed -E 's|.*/([^/?]+).*|\1|' | head -n1 || true)
if [[ -n "${db_name:-}" ]] && command -v dropdb >/dev/null 2>&1; then
  dropdb --if-exists -d postgres "$db_name" || true
fi

rm -f .env .env.local .env.development.local
```

---

## `scripts/dev.sh`

Pick a free port so multiple worktrees can run in parallel.

```bash
#!/usr/bin/env bash
set -euo pipefail

WORKTREE_PATH="${CODEX_WORKTREE_PATH:-${CURSOR_WORKTREE_PATH:-$(pwd)}}"
cd "$WORKTREE_PATH"

port="${DEV_PORT_START:-3910}"
while lsof -nP -iTCP:"$port" -sTCP:LISTEN >/dev/null 2>&1; do
  port=$((port + 1))
done

echo "Starting app on http://localhost:$port"
exec pnpm dev -p "$port"   # adapt to project package manager
```

---

## Standard Actions (wire per IDE)

| Action | Command |
| :--- | :--- |
| Dev | `scripts/dev.sh` |
| Typecheck | `pnpm ts` / `bun run typecheck` |
| Unit tests | `pnpm test:ci` / `bun test` |
| Lint | `pnpm lint:ci` / `bun run lint` |

---

## Codex — environment.toml pattern

```toml
version = 1
name = "Project Worktree"

[setup]
script = "cd \"$CODEX_WORKTREE_PATH\"\nscripts/worktree-up.sh"

[cleanup]
script = "cd \"$CODEX_WORKTREE_PATH\"\nscripts/worktree-down.sh"

[[actions]]
name = "Dev"
icon = "tool"
command = "scripts/dev.sh"

[[actions]]
name = "Typecheck"
icon = "tool"
command = "pnpm ts"

[[actions]]
name = "Unit tests"
icon = "tool"
command = "pnpm test:ci"

[[actions]]
name = "Lint"
icon = "tool"
command = "pnpm lint:ci"
```

**Keep TOML strings short** — all logic in `scripts/`, never inline large shell programs in TOML.

---

## Universal Guardrails

- Never commit secrets. Copying ignored env files locally is fine; logging their values is not.
- Never drop a database whose name was guessed from a branch. Read from `.env` only.
- Never put fragile multi-line shell in IDE config files. Keep all logic in `scripts/`.
- Never hardcode a dev port. Use `${DEV_PORT_START:-3910}`.
- Setup must be idempotent. Provide a reset escape hatch via env var.
- Print DB names and redacted hosts only — no full connection strings in logs.
- Scripts and IDE config must live on the source checkout / main branch, not only the current worktree.

**Production source guard** — mandatory if setup can copy data from a remote source:

```bash
assert_dev_source() {
  case "$1" in
    prod|prod:*|prod/*|production|production:*|production/*)
      echo "refusing prod source: $1" >&2; exit 1 ;;
    *prod*|*production*)
      [ "${ALLOW_PROD_SOURCE:-0}" = "1" ] || { echo "looks like prod: $1" >&2; exit 1; } ;;
  esac
}
```

Default the source to `dev` and validate before each export. Require `<PROJECT>_ALLOW_PROD_SOURCE=1` to override. A single mistaken `--replace-all` against the wrong source can nuke a teammate's environment.

---

## Verification

After generating files:

```bash
bash -n scripts/worktree-up.sh scripts/worktree-down.sh scripts/dev.sh
git status --short
```

Validate TOML (if Python 3.11+):

```bash
python3 - <<'PY'
import tomllib
with open(".codex/environments/environment.toml", "rb") as f:
    tomllib.load(f)
PY
```

Validate JSON configs:

```bash
python3 -c "import json; json.load(open('.cursor/worktrees.json'))"
python3 -c "import json; json.load(open('.claude/settings.json'))"
```

---

## Online References

- Codex Local Environments: https://developers.openai.com/codex/app/local-environments
- Codex Worktrees: https://developers.openai.com/codex/app/worktrees
- `CODEX_SOURCE_TREE_PATH` / `CODEX_WORKTREE_PATH`: https://zenn.dev/route06/articles/c1f686b4479957
- Codex environment.toml practice: https://zenn.dev/devneko/articles/8a5f6f44adf606
