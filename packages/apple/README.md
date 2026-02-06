# Ulk macOS App

Native macOS application for the Ulk AI development toolkit, providing a sidebar-based interface for managing agents and interacting with Claude Code.

## Architecture

```
┌─────────────────────────────────────────────────────┐
│                    Ulk macOS App                     │
├──────────────┬──────────────────────────────────────┤
│              │                                      │
│   Sidebar    │         Content Area                 │
│              │                                      │
│ ┌──────────┐ │  ┌────────────────────────────────┐  │
│ │  Search   │ │  │  [Chat]  [Terminal]            │  │
│ ├──────────┤ │  ├────────────────────────────────┤  │
│ │  Quick    │ │  │                                │  │
│ │ Commands  │ │  │  Chat View (Zed-style)         │  │
│ │ ┌──┬──┐  │ │  │                                │  │
│ │ │Go│St│  │ │  │  ┌─ 🐾 Ulk ──────────────┐    │  │
│ │ ├──┼──┤  │ │  │  │ Agent response with    │    │  │
│ │ │Nx│Fx│  │ │  │  │ code blocks rendered   │    │  │
│ │ └──┴──┘  │ │  │  └────────────────────────┘    │  │
│ ├──────────┤ │  │                                │  │
│ │          │ │  │  ┌─ You ──────────────────┐    │  │
│ │ Agents   │ │  │  │ User message           │    │  │
│ │          │ │  │  └────────────────────────┘    │  │
│ │ ▸ Entry  │ │  │                                │  │
│ │   Bruce  │ │  ├────────────────────────────────┤  │
│ │   God... │ │  │  ┌──────────────────┐  [Send]  │  │
│ │ ▸ Work   │ │  │  │ Message Ulk...   │          │  │
│ │   Spec   │ │  │  └──────────────────┘          │  │
│ │   Todo   │ │  └────────────────────────────────┘  │
│ │ ▸ Audit  │ │                                      │
│ │ ▸ Spec.. │ │         OR                           │
│ ├──────────┤ │                                      │
│ │ Claude   │ │  ┌────────────────────────────────┐  │
│ │ ● v1.x ✓│ │  │  Terminal View                  │  │
│ ├──────────┤ │  │  ~/project $                    │  │
│ │ Terminal ▪│ │  │  > claude --print "..."         │  │
│ └──────────┘ │  └────────────────────────────────┘  │
└──────────────┴──────────────────────────────────────┘
```

## Requirements

- **macOS 14.0** (Sonoma) or later
- **Xcode 15.0** or later
- **Claude Code CLI** installed (`npm install -g @anthropic-ai/claude-code`)

## Building

### With XcodeGen (recommended)

```bash
# Install xcodegen if needed
brew install xcodegen

# Generate Xcode project
cd packages/apple
xcodegen generate

# Open in Xcode
open UlkApp.xcodeproj
```

### Manual Xcode setup

1. Open Xcode, create a new macOS App project
2. Set deployment target to macOS 14.0
3. Add all files from `UlkApp/` to the project
4. Set the entitlements file to `UlkApp/Resources/Ulk.entitlements`
5. Build and run

## Structure

```
packages/apple/
├── project.yml                    # XcodeGen configuration
├── README.md
├── UlkApp/
│   ├── App/
│   │   └── UlkApp.swift          # @main entry point, menus, keyboard shortcuts
│   ├── Models/
│   │   ├── Agent.swift            # Agent data model with categories and icons
│   │   ├── ChatMessage.swift      # Chat message (user/assistant/system)
│   │   ├── ClaudeCodeStatus.swift # CLI installation status
│   │   └── QuickCommand.swift     # Sidebar quick command buttons
│   ├── ViewModels/
│   │   ├── SidebarViewModel.swift # Agent loading, search, selection
│   │   ├── ChatViewModel.swift    # Message handling, Claude interaction
│   │   └── StatusViewModel.swift  # CLI status checking and updates
│   ├── Views/
│   │   ├── ContentView.swift      # Root NavigationSplitView
│   │   ├── Sidebar/
│   │   │   ├── SidebarView.swift  # Full sidebar layout
│   │   │   ├── AgentListSection.swift # Collapsible category section
│   │   │   ├── AgentRow.swift     # Single agent row with model badge
│   │   │   └── StatusButton.swift # Claude Code status indicator
│   │   ├── Chat/
│   │   │   ├── ChatView.swift     # Zed-style chat interface
│   │   │   ├── MessageView.swift  # Message rendering with code blocks
│   │   │   └── ChatInputView.swift # Text input with send button
│   │   └── Terminal/
│   │       └── TerminalView.swift # Embedded terminal emulator
│   ├── Services/
│   │   ├── ClaudeCodeService.swift # Claude CLI process management
│   │   └── AgentParser.swift      # Markdown frontmatter parser
│   ├── Theme/
│   │   └── NordTheme.swift        # Nord color palette + view modifiers
│   └── Resources/
│       ├── Assets.xcassets/
│       └── Ulk.entitlements       # App sandbox permissions
└── UlkAppTests/
    └── AgentParserTests.swift
```

## Features

### Sidebar
- **Agent Browser** — Browse all Ulk agents grouped by category (Entry Points, Workflow, Auditors, Specialists, Analyzers, Deploy, Test, VPS)
- **Quick Commands** — 8-button grid for frequent Bruce shortcuts (Go, Status, Next, Fix, Audit, Ship, Sync, Plan)
- **Search** — Filter agents by name or description
- **Claude Code Status** — Real-time version check with update detection
- **Open Terminal** — Launch Terminal.app in the current working directory

### Chat Interface
- **Zed-style** message layout with avatars and timestamps
- **Code block rendering** with monospace font and Nord syntax theme
- **Streaming responses** from Claude Code CLI
- **Working directory display** in the toolbar

### Terminal
- **Embedded terminal** for quick shell commands
- **Nord-themed** with monospace font
- Shares working directory with the chat view

### Keyboard Shortcuts
| Shortcut | Action |
|----------|--------|
| `Cmd+Shift+B` | Invoke Bruce |
| `Cmd+Shift+G` | Invoke Godspeed |
| `Cmd+Shift+R` | Invoke Robocop |
| `Cmd+Shift+K` | Invoke Gandalf |
| `Cmd+L` | Clear chat |
| `Cmd+1` | Switch to Chat |
| `Cmd+2` | Switch to Terminal |
| `Cmd+Shift+T` | Open external Terminal |

## Design

The app uses the **Nord** color palette consistently:
- **Polar Night** (dark backgrounds): `nord0`-`nord3`
- **Snow Storm** (light text/backgrounds): `nord4`-`nord6`
- **Frost** (accent blues): `nord7`-`nord10`
- **Aurora** (semantic colors): red errors, orange warnings, yellow pending, green success, purple for Opus model

Light/dark mode adapts automatically to macOS system preference.

## How It Works

1. **AgentParser** reads the `agents/` directory and extracts YAML frontmatter (name, description, model) from each `.md` file
2. Clicking an agent sends its `/ulk:agents:<name>` slash command to Claude Code CLI via `claude --print`
3. Quick commands send Bruce shorthand (`go`, `fix`, `ship`, etc.)
4. Responses stream back in real-time via stdout pipe
5. The status button runs `claude --version` and checks npm registry for updates
