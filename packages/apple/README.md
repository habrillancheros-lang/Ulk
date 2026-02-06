# Ulk macOS App

Native macOS application for the Ulk AI development toolkit.

```
┌──────────────┬──────────────────────────────────┐
│   Sidebar    │        Chat / Terminal            │
├──────────────┼──────────────────────────────────┤
│ 🐾 Ulk   [+]│  [Chat]  [Terminal]               │
│──────────────│──────────────────────────────────│
│ 🔍 Search  ×│  📁 project/ ▾   New Chat   ...  │
│──────────────│──────────────────────────────────│
│ Quick Cmds   │  🐾 Ulk: **bold** and `code`     │
│ [Go][St][Nx] │  with code blocks, headers,      │
│ [Fx][Au][Sh] │  lists, and inline markdown       │
│──────────────│                                   │
│ ▸ Entry Pts  │  👤 You: message                  │
│ ▸ Workflow   │──────────────────────────────────│
│ ▸ Auditors   │  [Message Ulk...          ] [↑]  │
│ ▸ Specialists└──────────────────────────────────┘
│ ▸ Analyzers
│──────────────
│ ● Claude v1.x
│ [Open Term ▪]
└──────────────
```

## Features

- **35 bundled agents** across 5 categories (Entry Points, Workflow, Auditors, Specialists, Stack Analyzers)
- **Rich markdown rendering** — code blocks with language labels, headers, lists, **bold**, *italic*, `inline code`
- **Working directory picker** — click folder in toolbar or use Cmd+O
- **Agent detail sheets** — right-click any agent to see description, model, category, and slash command
- **Preferences window** — configure default working directory and Claude Code binary path
- **Menu bar with keyboard shortcuts** — Cmd+N (new chat), Cmd+K (clear), Cmd+1/2 (chat/terminal), Cmd+. (cancel)
- **Context menus** — right-click agents to view details, invoke, or copy slash command
- **Empty state with keyboard hints** — welcoming first experience with discoverable shortcuts
- **Real CLI integration** — streams Claude Code responses via Process/Pipe
- **Auto-detect Claude Code** — checks version, compares with npm registry, one-click update
- **Nord theme** — full dark/light mode adaptation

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
├── App/UlkApp.swift              # @main, menus, keyboard shortcuts
├── Models/
│   ├── Agent.swift                # Agent model, icons, categories
│   └── ChatMessage.swift          # Chat message (user/assistant/system)
├── ViewModels/
│   ├── SidebarViewModel.swift     # 35 bundled agents, search, selection
│   └── ChatViewModel.swift        # Messages, conversation mgmt, directory
├── Views/
│   ├── ContentView.swift          # Root NavigationSplitView + menu wiring
│   ├── Sidebar/
│   │   ├── SidebarView.swift      # Layout, quick commands, new chat button
│   │   ├── AgentListSection.swift # Collapsible categories + context menus
│   │   ├── AgentRow.swift         # Agent row with model badge + hover
│   │   ├── AgentDetailSheet.swift # Agent info sheet (invoke/copy)
│   │   └── StatusButton.swift     # Claude Code status + update
│   ├── Chat/
│   │   ├── ChatView.swift         # Chat, input, empty state, dir picker
│   │   └── MessageView.swift      # Rich markdown (blocks, inline, code)
│   ├── Terminal/
│   │   └── TerminalView.swift     # Embedded terminal
│   └── Settings/
│       └── SettingsView.swift     # Preferences (directory, binary, appearance)
├── Services/
│   ├── ClaudeCodeService.swift    # CLI process mgmt, status, custom path
│   └── AgentParser.swift          # Markdown frontmatter parser
├── Theme/NordTheme.swift          # Nord color palette
└── Resources/
    ├── Assets.xcassets/
    └── Ulk.entitlements
```

## How It Works

1. **AgentParser** reads `agents/*.md` frontmatter (name, description, model) or falls back to 35 bundled agents
2. Clicking an agent sends `/ulk:agents:<name>` to `claude --print`
3. Quick commands send Bruce shorthand (`go`, `fix`, `ship`, etc.)
4. Responses stream via stdout pipe with rich markdown rendering
5. Status button checks `claude --version` + npm registry for updates
6. Settings persist via `@AppStorage` (working directory, Claude binary path)
7. Menu actions communicate via `NotificationCenter` for decoupled architecture

## Keyboard Shortcuts

| Shortcut | Action |
|----------|--------|
| Cmd+N | New Chat |
| Cmd+O | Open Project (directory picker) |
| Cmd+K | Clear Chat |
| Cmd+. | Cancel Process |
| Cmd+1 | Show Chat |
| Cmd+2 | Show Terminal |
| Cmd+, | Settings |
| Return | Send Message |
