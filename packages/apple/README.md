# Ulk macOS App

Native macOS application for the Ulk AI development toolkit.

```
┌──────────────┬──────────────────────────────────┐
│   Sidebar    │        Chat / Terminal            │
├──────────────┼──────────────────────────────────┤
│ 🐾 Ulk      │  [Chat]  [Terminal]               │
│──────────────│──────────────────────────────────│
│ 🔍 Search    │  🐾 Ulk: streaming response...   │
│──────────────│  with code blocks rendered        │
│ Quick Cmds   │                                   │
│ [Go][St][Nx] │  👤 You: message                  │
│ [Fx][Au][Sh] │──────────────────────────────────│
│──────────────│  [Message Ulk...          ] [↑]  │
│ ▸ Entry Pts  └──────────────────────────────────┘
│ ▸ Workflow
│ ▸ Auditors
│──────────────
│ ● Claude v1.x
│ [Open Term ▪]
└──────────────
```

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
├── App/UlkApp.swift              # @main entry point
├── Models/
│   ├── Agent.swift                # Agent model, AgentModel, AgentCategory
│   └── ChatMessage.swift          # Chat message (user/assistant/system)
├── ViewModels/
│   ├── SidebarViewModel.swift     # Agent loading, search, selection
│   └── ChatViewModel.swift        # Messages, Claude interaction
├── Views/
│   ├── ContentView.swift          # Root NavigationSplitView
│   ├── Sidebar/
│   │   ├── SidebarView.swift      # Sidebar layout + quick commands
│   │   ├── AgentListSection.swift # Collapsible category
│   │   ├── AgentRow.swift         # Agent row with model badge
│   │   └── StatusButton.swift     # Claude Code status
│   ├── Chat/
│   │   ├── ChatView.swift         # Chat + input bar
│   │   └── MessageView.swift      # Message rendering + code blocks
│   └── Terminal/
│       └── TerminalView.swift     # Embedded terminal
├── Services/
│   ├── ClaudeCodeService.swift    # CLI process mgmt + status
│   └── AgentParser.swift          # Markdown frontmatter parser
├── Theme/NordTheme.swift          # Nord color palette
└── Resources/
    ├── Assets.xcassets/
    └── Ulk.entitlements
```

## How It Works

1. **AgentParser** reads `agents/*.md` frontmatter (name, description, model)
2. Clicking an agent sends `/ulk:agents:<name>` to `claude --print`
3. Quick commands send Bruce shorthand (`go`, `fix`, `ship`, etc.)
4. Responses stream via stdout pipe
5. Status button checks `claude --version` + npm registry
