# Changelog

All notable changes to Claude Code for Nova will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2026-01-31

### Added

#### Core Features
- Sidebar chat interface with streaming responses
- Context-aware code assistance (file + selection context)
- Quick actions: Explain, Fix, Refactor code
- Dark/Light theme support matching Nova's appearance
- Configurable model selection (Sonnet 4, Opus 4.5, Haiku 3.5)

#### Conversation Management
- Persistent conversation history (~/.claude-code-nova/history/)
- Session switching with auto-naming
- Export conversations to Markdown
- Maximum 50 conversations, 100 messages per conversation

#### Code Integration
- Syntax highlighting for JS, TS, Python, Swift, Bash
- Copy, Apply, Insert buttons on code blocks
- Multi-file context support (up to 10 files)
- CLAUDE.md auto-detection for project instructions
- Binary file detection and filtering

#### Git Integration
- Git-aware context (staged/unstaged/untracked files)
- Commit message suggestions with style detection
- "Ask with Git Context" command
- Support for conventional, emoji, and ticket-based commit styles

#### Terminal Integration
- Run shell commands from Claude's suggestions
- Safety validation for dangerous commands
- "Run Anyway" override for blocked commands
- Command output display in chat

#### Ulk Commands Interface
- 50+ productivity commands organized by category
- Cmd+U keyboard shortcut to open picker
- Search/filter functionality
- Categories: Documentation, Audits, Orchestrators, Execution, Integrations, Design, Analyzers, Deployment, Tests, VPS

#### Accessibility
- Full VoiceOver support with ARIA labels
- Screen reader announcements
- Keyboard navigation (/, arrows, Enter, Escape)
- WCAG AA contrast compliance
- High contrast mode support
- prefers-reduced-motion support

#### Performance
- Response caching (50 entries, 5-minute TTL)
- Message virtualization for long conversations (>100 messages)
- Lazy loading optimizations

#### Animations
- Message slide-in animations
- Typing indicator (bouncing dots)
- Skeleton loading for tools
- Fade-out transitions

#### Robustness
- Configurable response timeout (default 2 minutes)
- Auto-retry on network errors (exponential backoff)
- User-friendly error messages
- Max 3 retries with 1s, 2s, 4s delays

### Keyboard Shortcuts

| Action | Shortcut |
|--------|----------|
| Open Claude Code | Cmd+Shift+L |
| Ask about Selection | Cmd+Shift+C |
| New Chat | Cmd+K |
| Stop Generation | Escape |
| Ulk Commands | Cmd+U |
| Focus Input | / |

### Testing

- **148 tests** across 6 test suites
- claude-process.js: 28 tests
- commands.js: 23 tests
- git-utils.js: 16 tests
- terminal-utils.js: 19 tests
- ulk-commands.js: 33 tests
- integration.test.js: 11 tests

### Architecture

```
ClaudeCode.novaextension/
├── Scripts/
│   ├── main.js            # Entry point
│   ├── claude-process.js  # CLI communication
│   ├── sidebar.js         # WebView controller
│   ├── commands.js        # Command handlers
│   ├── history.js         # Conversation persistence
│   ├── project-context.js # CLAUDE.md loader
│   ├── file-utils.js      # File validation
│   ├── git-utils.js       # Git integration
│   ├── terminal-utils.js  # Command execution
│   └── ulk-commands.js    # Ulk interface
├── Sidebars/
│   └── chat.html/css/js   # Chat UI
└── Images/
    └── *.svg              # Extension icons
```

### Technical Details
- Built for Nova 12.0+
- Requires Claude Code CLI (`npm install -g @anthropic-ai/claude-code`)
- Uses stream-json output format
- Supports conversation resume via --resume flag

---

## Links
- [GitHub Repository](https://github.com/izo/Ulk-nova)
- [Claude Code Documentation](https://docs.anthropic.com/claude-code)
- [Ulk Framework](https://github.com/izo/Ulk)
