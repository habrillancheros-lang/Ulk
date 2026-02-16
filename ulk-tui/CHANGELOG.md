# Changelog

All notable changes to ulk-tui will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2026-02-16

### Added
- Initial release of ulk-tui dashboard
- Real-time diagnostic dashboard with Nord theme
- Skills detection and counting (59 agents)
- Category-based view (Agents, Frontend, Analyze, Deploy, Test)
- Recent activity panel (mocked data)
- Keyboard navigation (↑/↓/r/d/q/Enter)
- Automated test suite (19 tests)
- Comprehensive documentation

### Features
- **Dashboard UI**: Header, main content (2 panels), footer
- **Nord Theme**: Complete palette (8 colors)
- **Navigation**: 6 keyboard shortcuts
- **Diagnostic**: Automatic skill counting via `find`
- **Performance**: < 1ms render, 895KB binary
- **Testing**: Automated validation script

### Technical
- Rust 2021 edition
- Ratatui 0.28 framework
- Crossterm 0.28 backend
- 5 direct dependencies
- ~85 total crates
- 459 lines of code

### Documentation
- README.md with usage guide
- Test suite (test.sh)
- Implementation report
- Proposal document (8000+ words)
- Code examples

### Known Limitations
- Recent activity is mocked (TODO: connect to real logs)
- Details mode UI exists but content not implemented
- No auto-refresh / watch mode yet
- Tested on macOS only (should work on Linux/Windows)

### Next Steps
- Connect to real ulk logs
- Parse diagnostic-skills.sh output
- Implement watch mode (auto-refresh)
- Add interactive agent launcher
- Implement details panel content

---

## [Unreleased]

### Planned
- Real activity data from ulk logs
- Watch mode with auto-refresh
- Export to Markdown reports
- Interactive agent launcher
- Project manager interface
- Audit visualizer
- Configurable themes
- Cross-platform testing (Linux, Windows)

---

**Maintainer**: ulk project
**Repository**: https://github.com/izo/ulk
**License**: Same as ulk parent project
