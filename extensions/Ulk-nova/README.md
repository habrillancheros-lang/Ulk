# Claude Code for Nova

![Version](https://img.shields.io/badge/version-1.0.0-blue)
![License](https://img.shields.io/badge/license-MIT-green)
![Nova](https://img.shields.io/badge/Nova-12.0+-purple)

A powerful AI coding assistant extension for [Nova](https://nova.app), bringing Claude's intelligence directly into your editor.

![Claude Code for Nova](ClaudeCode.novaextension/Images/extension.svg)

## Features

### Core
- **Sidebar Chat Interface**: Beautiful, native-feeling chat in Nova's sidebar
- **Context-Aware Assistance**: Automatically includes file context and selected code
- **Code Actions**: Quick actions (Explain, Fix, Refactor) on selected code
- **Streaming Responses**: Real-time streaming with typing indicator
- **Tool Visualization**: See when Claude uses tools with skeleton loading
- **Dark/Light Theme Support**: Automatically matches Nova's appearance

### Advanced
- **Conversation History**: Persistent chat history across sessions
- **Multi-File Context**: Attach up to 10 files for context
- **CLAUDE.md Support**: Auto-detect project instructions
- **Git Integration**: Context-aware commit message suggestions
- **Terminal Integration**: Run shell commands from Claude's suggestions
- **Ulk Commands**: 50+ productivity commands via ⌘U
- **Accessibility**: Full VoiceOver support, keyboard navigation, WCAG AA contrast

## Installation

### Prerequisites

1. Install the Claude Code CLI:
   ```bash
   npm install -g @anthropic-ai/claude-code
   ```

2. Authenticate with your Anthropic API key:
   ```bash
   claude auth
   ```

### Install the Extension

1. Download `ClaudeCode.novaextension` from releases
2. Double-click to install in Nova
3. Restart Nova if prompted

Or manually:
1. Clone this repository
2. Double-click `ClaudeCode.novaextension` folder
3. Nova will prompt to install

## Usage

### Opening the Sidebar

- Click the Claude icon in Nova's sidebar
- Or use the menu: **Extensions > Claude Code > Open Claude Code**

### Chatting with Claude

Simply type your question or request in the input field and press Enter. Claude will respond with helpful information, code suggestions, or explanations.

### Using Code Context

1. **Automatic Context**: When "Send file context" is enabled in settings, Claude automatically sees your current file
2. **Selection Context**: Select code in the editor, then ask a question - Claude will focus on that selection

### Quick Actions

Right-click on selected code to access quick actions:

- **Explain Code**: Get a detailed explanation of what the code does
- **Fix Code**: Let Claude find and fix bugs
- **Refactor Code**: Improve code quality and structure
- **Ask Claude about Selection**: Ask a custom question about the selected code

### Keyboard Shortcuts

| Action | Shortcut |
|--------|----------|
| Open Claude Code | `Cmd+Shift+L` |
| Ask about Selection | `Cmd+Shift+C` |
| New Chat | `Cmd+K` |
| Stop Generation | `Escape` |
| Ulk Commands | `Cmd+U` |
| Focus Input | `/` |

## Configuration

### Extension Settings

Access settings via **Extensions > Claude Code > Settings** or the gear icon in the sidebar.

| Setting | Description | Default |
|---------|-------------|---------|
| Model | Claude model to use | Claude Sonnet 4 |
| Auto-save after edits | Save files after Claude makes changes | Enabled |
| Send file context | Include current file in requests | Enabled |
| Max response tokens | Maximum length of Claude's responses | 4096 |

### Workspace Settings

Per-project settings can be configured in Nova's workspace settings:

- **Project Instructions**: Custom instructions for this project (similar to CLAUDE.md)

## Architecture

```
ClaudeCode.novaextension/
├── extension.json       # Extension manifest
├── Scripts/
│   ├── main.js         # Entry point
│   ├── claude-process.js  # CLI communication
│   ├── sidebar.js      # Sidebar controller
│   └── commands.js     # Command handlers
├── Sidebars/
│   ├── chat.html       # Chat interface
│   ├── chat.css        # Styles
│   └── chat.js         # Client-side JS
└── Images/
    ├── claude-small.svg
    ├── claude-large.svg
    └── extension.svg
```

## Development

### Building from Source

```bash
git clone https://github.com/anthropics/claude-code-nova
cd claude-code-nova
# The extension is ready to use - no build step required
```

### Testing

1. Open Nova's Extension Library
2. Click "Add Local Extension..."
3. Select the `ClaudeCode.novaextension` folder
4. The extension will reload automatically when you make changes

### Debugging

Open Nova's Extension Console:
- **Extensions > Show Extension Console**

Logs from the extension will appear here.

## Troubleshooting

### "Claude Code CLI not found"

Make sure you have installed the CLI:
```bash
npm install -g @anthropic-ai/claude-code
```

Verify installation:
```bash
which claude
claude --version
```

### "Authentication required"

Run the authentication command:
```bash
claude auth
```

### Extension not loading

1. Check the Extension Console for errors
2. Ensure Nova has the required permissions
3. Try disabling and re-enabling the extension

## Contributing

Contributions are welcome! Please read our contributing guidelines before submitting a pull request.

## License

MIT License - see [LICENSE](LICENSE) for details.

## Links

- [Claude Code Documentation](https://docs.anthropic.com/claude-code)
- [Nova Extension API](https://docs.nova.app)
- [Anthropic](https://anthropic.com)
- [Changelog](CHANGELOG.md)

---

Made with Claude by Anthropic
