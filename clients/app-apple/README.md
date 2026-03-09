# Ulk macOS App

Native macOS application for the Ulk AI development toolkit.

```
┌──────────────┬──────────────────────────────────┐
│   Sidebar    │        Chat  │  Right Panel       │
├──────────────┼──────────────┼────────────────────┤
│ 🐾 Ulk 👥[+]│  📁 dir/ ▾  │ [Brwsr][Edit][Prj] │
│──────────────│  New Chat    │ [Terminal]          │
│ 🔍 Search  ×│──────────────│────────────────────│
│──────────────│              │  ☑ 12/18 tasks     │
│ Quick Cmds   │  🐾 Ulk:    │  ▓▓▓▓▓▓▓░░░ 67%    │
│ [Go][St][Nx] │  **bold**   │  ● Fix auth bug     │
│ [Fx][Au][Sh] │  `code`     │  ● Add tests        │
│──────────────│              │                    │
│ ⭐ Favorites │  👤 You:    │                    │
│   Bruce      │──────────────│                    │
│   Robocop    │  [Message..] │                    │
│──────────────└──────────────┴────────────────────┘
│ ▸ Entry Pts
│ ▸ Workflow
│ ▸ Auditors
│ ▸ Specialists
│ ▸ Analyzers
│ ▸ Deploy
│ ▸ Test
│ ▸ VPS
│──────────────
│ ⎇ main ↑0 ↓0
│ ● Claude v1.x
└──────────────
```

## Features

- **Dynamic agents** across 8 categories (Entry Points, Workflow, Auditors, Specialists, Stack Analyzers, Deploy, Test, VPS) — loaded from repo, installed commands, and custom sources
- **Favorites** — pin/unpin agents via context menu, dedicated section at top of sidebar, persisted via UserDefaults
- **3-column layout** — NavigationSplitView with Sidebar, Chat, and Right Panel (Browser/Editor/Project/Terminal)
- **Rich markdown rendering** — code blocks with language labels, headers, lists, **bold**, *italic*, `inline code`
- **File browser** — tree view of project files with icons and lazy expansion
- **File editor** — tabbed editor with line numbers, language detection, and save support
- **Project tab** — parses `docs/todo.md`, displays todos with stats, progress bar, and status filters
- **Agent Teams launcher** — 4 predefined templates (Full Audit, Feature Build, Bug Hunt, Code Review), modal with member preview (experimental)
- **Integrated terminal** — runs commands in the project's working directory
- **Git status bar** — branch, ahead/behind, modified/untracked counts, quick GitHub actions
- **Working directory picker** — click folder in toolbar or use Cmd+O
- **Agent detail sheets** — right-click any agent to see description, model, category, and slash command
- **Preferences window** — configure default working directory, Claude Code binary path, and appearance
- **Menu bar with keyboard shortcuts** — Cmd+N (new chat), Cmd+K (clear), Cmd+1/2/3/4 (panel tabs), Cmd+Shift+T (Agent Teams), Cmd+. (cancel)
- **Context menus** — right-click agents to view details, invoke, copy slash command, or toggle favorite
- **Empty states with keyboard hints** — welcoming first experience with discoverable shortcuts
- **Real CLI integration** — streams Claude Code responses via Process/Pipe
- **Auto-detect Claude Code** — checks version, compares with npm registry, one-click update
- **Auto-update agents** — pull latest from git and reinstall commands

## Requirements

- macOS 14.0+ (Sonoma)
- Xcode 15.0+
- Claude Code CLI (`npm install -g @anthropic-ai/claude-code`)

## Build

```bash
brew install xcodegen      # one-time
cd packages/apple
xcodegen generate
open UlkApp.xcodeproj
```

## Structure

```
UlkApp/
├── App/UlkApp.swift              # @main, menus, keyboard shortcuts, Notification.Name
├── Models/
│   ├── Agent.swift               # Agent model, icons, categories (8 categories)
│   ├── ChatMessage.swift         # Chat message (user/assistant/system)
│   ├── AgentTeam.swift           # TeamTemplate, TeamMember (4 predefined templates)
│   └── ProjectData.swift         # TodoItem, TodoFile, ProjectData (Codable, schema-compliant)
├── ViewModels/
│   ├── SidebarViewModel.swift    # Dynamic agents (3 sources), search, favorites, update
│   ├── ChatViewModel.swift       # Messages, conversation mgmt, directory, quick commands
│   ├── EditorViewModel.swift     # Tabbed file editor, open/save/close
│   └── ProjectViewModel.swift    # Parses docs/todo.md, filters, stats
├── Views/
│   ├── ContentView.swift         # Root NavigationSplitView (3 columns) + menu wiring
│   ├── Sidebar/
│   │   ├── SidebarView.swift     # Layout, quick commands, favorites, install/update banners
│   │   ├── AgentListSection.swift # Collapsible categories + context menus (favorite/detail)
│   │   ├── AgentRow.swift        # Agent row with model badge + hover
│   │   ├── AgentDetailSheet.swift # Agent info sheet (invoke/copy)
│   │   ├── ModelBadge.swift      # Opus/Sonnet model indicator
│   │   ├── GitHubBar.swift       # Git status (branch, ahead/behind, gh actions)
│   │   └── StatusButton.swift    # Claude Code status + update
│   ├── Chat/
│   │   ├── ChatView.swift        # Chat, input, empty state, dir picker
│   │   └── MessageView.swift     # Rich markdown (blocks, inline, code)
│   ├── Editor/
│   │   ├── RightPanelView.swift  # 4-tab panel (Browser/Editor/Project/Terminal)
│   │   ├── RepoBrowserView.swift # File tree browser with icons
│   │   └── FileEditorView.swift  # Tabbed editor with line numbers
│   ├── Project/
│   │   └── ProjectView.swift     # Todo list (stats, progress bar, status filters)
│   ├── Teams/
│   │   └── TeamLauncherSheet.swift # Agent Teams modal (templates, members, context)
│   ├── Terminal/
│   │   └── TerminalView.swift    # Embedded terminal (uses project directory)
│   └── Settings/
│       └── SettingsView.swift    # Preferences (directory, binary, appearance)
├── Services/
│   ├── ClaudeCodeService.swift   # CLI process mgmt, status, custom path
│   ├── AgentParser.swift         # Markdown frontmatter parser (3 sources)
│   ├── TodoParser.swift          # Parses docs/todo.md into ProjectData model
│   └── ShellExecutor.swift       # Shell execution (run + runDirect for safety)
├── Theme/
│   ├── DesignTokens.swift        # DS enum (spacing, fonts, layout, radii, icons)
│   ├── AppConstants.swift        # Centralized strings, paths, configuration
│   └── FileIcon.swift            # File type → icon/color mapping
└── Resources/
    ├── Assets.xcassets/
    └── Ulk.entitlements
```

## How It Works

1. **AgentParser** reads `agents/*.md` frontmatter from 3 sources: repo directory, installed commands (`~/.claude/commands/ulk/`), and custom commands
2. Agents are deduplicated by ID (repo > installed > custom) and grouped into 8 categories
3. Favorites are persisted via `UserDefaults` and displayed at the top of the sidebar
4. Clicking an agent sends its slash command to `claude --print`
5. Quick commands send Bruce shorthand (`go`, `fix`, `ship`, etc.)
6. Responses stream via stdout pipe with rich markdown rendering
7. **Project tab** parses `docs/todo.md` using `TodoParser`, displays tasks with a progress bar and status filters
8. **Agent Teams** sends a structured prompt to Claude Code to spawn a coordinated multi-agent team
9. Status button checks `claude --version` + npm registry for updates
10. Settings persist via `@AppStorage` (working directory, Claude binary path, appearance)
11. Menu actions communicate via `NotificationCenter` for decoupled architecture

## Keyboard Shortcuts

| Shortcut | Action |
|----------|--------|
| Cmd+N | New Chat |
| Cmd+O | Open Project (directory picker) |
| Cmd+K | Clear Chat |
| Cmd+. | Cancel Process |
| Cmd+Shift+T | Launch Agent Team |
| Cmd+1 | Show Browser |
| Cmd+2 | Show Editor |
| Cmd+3 | Show Project |
| Cmd+4 | Show Terminal |
| Cmd+S | Save File (in editor) |
| Cmd+, | Settings |
| Return | Send Message |

## Agent Teams (Experimental)

The Teams launcher sends a structured prompt to Claude Code to coordinate multiple agent instances. Requires the `--with-teams` flag during installation:

```bash
./install.sh --with-teams
```

Four predefined templates are available:
- **Full Audit** — Code + Performance + A11y + SEO reviewers
- **Feature Build** — Backend, Frontend, and Test engineers
- **Bug Hunt** — Multiple agents investigating with different hypotheses
- **Code Review** — Architecture, Security, and Style reviewers
