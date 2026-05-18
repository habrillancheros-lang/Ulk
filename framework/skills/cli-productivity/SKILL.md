---
name: ulk-productivity
description: "macOS productivity CLIs for agents: gcalcli (Google Calendar), remindctl (Apple Reminders), notesmd-cli (Obsidian vault), op (1Password secrets), fzf (interactive selection), ranger (file navigation), nb (notes+bookmarks), peekaboo (screenshot/OCR), apple-notes-cli (Apple Notes). Use for calendar, reminders, notes, secrets, and file tasks."
source: internal
---

# Productivity CLIs — Routing Guide

| Task | Tool |
|------|------|
| Google Calendar events | `gcalcli` |
| Apple Reminders | `remindctl` |
| Obsidian vault notes | `notesmd-cli` |
| Secrets / API keys | `op` |
| Interactive selection | `fzf` |
| File navigation | `ranger` |
| Notes + bookmarks | `nb` |
| Screenshot / OCR | `peekaboo` |
| Apple Notes.app | `apple-notes-cli` |

---

## gcalcli (Google Calendar)
Prerequisite: `command -v gcalcli` — requires OAuth setup
Install: `uv tool install gcalcli` or `pip install gcalcli`
Auth: `gcalcli --configure` (first run, opens browser)

```bash
gcalcli agenda                                    # Today's agenda
gcalcli agenda '2026-06-01' '2026-06-07'         # Week view
gcalcli calw                                      # Week calendar grid
gcalcli quick 'Standup tomorrow 10am 30min'       # Natural language add
gcalcli search 'deploy'                           # Search events
gcalcli delete 'Standup'                          # Delete matching events
```

---

## remindctl (Apple Reminders)
Prerequisite: `command -v remindctl` — macOS only
Install: `brew install steipete/formulae/remindctl`

```bash
remindctl list                                    # All reminders
remindctl list --list 'Work'                      # Specific list
remindctl add 'Ship v2.0' --list 'Work' --due 'tomorrow at 9am'
remindctl complete <id>
remindctl delete <id>
remindctl search 'deploy'
```

Output: `[ ] Ship v2.0  (Work, due 2026-05-20 09:00)`

---

## notesmd-cli (Obsidian Vault)
Prerequisite: `command -v notesmd-cli`
Install: `brew tap yakitrak/yakitrak && brew install yakitrak/yakitrak/notesmd-cli`
Setup: `notesmd-cli add-vault path="$(pwd)"` (run once per vault)

```bash
notesmd-cli daily                                 # Open/create today's daily note
notesmd-cli create 'sprint-review-2026-05'
notesmd-cli print 'sprint-review-2026-05'         # Read to stdout
notesmd-cli search 'deploy'                       # Search note titles
notesmd-cli search-content 'neon postgres'        # Full-text search
notesmd-cli list
notesmd-cli move 'old-name' 'new-name'
notesmd-cli frontmatter 'note' --key tags --value '[deploy, infra]'
```

---

## op (1Password CLI)
Prerequisite: `command -v op`
Install: `brew install --cask 1password-cli`
Auth: `eval $(op signin)`

```bash
op item get 'Vercel Token' --fields password
op read 'op://Private/Vercel/password'
op item list --categories Login
op run --env-file=.env.tpl -- node server.js      # Inject secrets into process
```

Agent pattern — inject without exposing:
```bash
export VERCEL_TOKEN=$(op read 'op://Private/Vercel/token')
```

---

## fzf (Interactive Selection)
Prerequisite: `command -v fzf`
Install: `brew install fzf`

```bash
FILE=$(find . -name '*.md' | fzf)
BRANCH=$(git branch | fzf | tr -d '* ')
FILES=$(find . -name '*.ts' | fzf --multi)
fzf --preview 'cat {}' --preview-window right:50%
```

Agent use: pipe any list into `fzf` when the user must pick one item interactively.

---

## ranger (File Manager TUI)
Prerequisite: `command -v ranger`
Install: `brew install ranger` / `pip install ranger-fm`

```bash
ranger /path/to/docs
ranger --choosefile=/tmp/selected && cat /tmp/selected
```

---

## nb (Notes, Bookmarks, Tasks)
Prerequisite: `command -v nb`
Install: `brew install nb`

```bash
nb add --title 'Deploy checklist' --content '...'
nb list
nb search 'postgres'
nb show 42
nb edit 42
nb bookmark https://neon.tech --tags postgres
nb tasks add 'Review PR #42'
nb tasks done 1
```

---

## peekaboo (Screenshot / OCR)
Prerequisite: `command -v peekaboo` — macOS only
Install: `brew install steipete/formulae/peekaboo`

```bash
peekaboo screenshot --output /tmp/screen.png
peekaboo screenshot --window 'Xcode' --output /tmp/xcode.png
peekaboo ocr --input /tmp/screen.png              # Returns plain text
peekaboo list-windows
```

---

## apple-notes-cli (Apple Notes.app)
Prerequisite: macOS only
Install: `npm install -g @apple-notes-cli/cli`

```bash
apple-notes-cli add 'Sprint Review'
apple-notes-cli add 'Work' 'Sprint Review'        # Create in folder
apple-notes-cli open 'Sprint Review'
apple-notes-cli exists 'Sprint Review'            # exit 0 = exists
apple-notes-cli rm 'Sprint Review'
apple-notes-cli add-folder 'Work'
apple-notes-cli add-folder 'Work' 'Sprints'
```
