# Contributing to ulk-tui

Thank you for your interest in contributing to ulk-tui! 🦀

## Getting Started

### Prerequisites

- Rust 1.70+ ([rustup.rs](https://rustup.rs/))
- ulk installed (`./install.sh` from parent repo)
- Git

### Setup

```bash
git clone https://github.com/izo/ulk.git
cd ulk/ulk-tui
cargo build
./run.sh  # Test the TUI
```

## Development Workflow

### 1. Create a Branch

```bash
git checkout -b feature/my-feature
# or
git checkout -b fix/my-bugfix
```

### 2. Make Changes

- Write clean, documented code
- Follow Rust conventions (use `cargo fmt` and `cargo clippy`)
- Add tests where appropriate
- Update documentation if needed

### 3. Test

```bash
# Run automated tests
./test.sh

# Test compilation
cargo check

# Test release build
cargo build --release

# Test the TUI manually
./run.sh

# Run Rust tests (when added)
cargo test
```

### 4. Commit

Follow [Conventional Commits](https://www.conventionalcommits.org/):

```bash
# Features
git commit -m "feat(ui): add details panel content"

# Fixes
git commit -m "fix(diagnostic): handle missing directories"

# Documentation
git commit -m "docs(readme): update installation instructions"

# Refactoring
git commit -m "refactor(ui): extract theme module"

# Tests
git commit -m "test(diagnostic): add unit tests for category counting"
```

### 5. Push and PR

```bash
git push origin feature/my-feature
gh pr create  # or via GitHub web interface
```

## Code Style

### Rust Conventions

- Use `cargo fmt` before committing
- Run `cargo clippy` and fix warnings
- Write doc comments (`///`) for public items
- Keep functions focused and small
- Avoid unwrap(), prefer `?` operator

### Example

```rust
/// Counts skills in a specific category directory
///
/// # Arguments
/// * `display_name` - Human-readable category name
/// * `dir_name` - Directory name in ~/.claude/commands/ulk/
/// * `max` - Maximum expected count
///
/// # Returns
/// Category struct with count and health status
fn get_category_count(display_name: &str, dir_name: &str, max: usize) -> Category {
    // Implementation
}
```

## Testing Guidelines

### Automated Tests

Add tests to `test.sh` for:
- File structure validation
- Build verification
- Feature detection

### Manual Tests

Always test manually before submitting:
- Launch the TUI (`./run.sh`)
- Test all keyboard shortcuts
- Verify visual appearance
- Check data accuracy

### Unit Tests

Add Rust unit tests for:
- Diagnostic logic
- Status calculations
- Data parsing

```rust
#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_status_calculation() {
        // Test implementation
    }
}
```

## Architecture

### Module Structure

```
src/
├── main.rs       - Entry point, terminal setup, event loop
├── app.rs        - Application state and logic
├── ui.rs         - Ratatui rendering (Nord theme)
└── diagnostic.rs - ulk installation scanning
```

### Key Concepts

- **Stateless UI**: `ui.rs` renders based on `App` state
- **Diagnostic on demand**: Scans only when requested (refresh)
- **Nord theme**: Constants defined in `ui.rs`
- **Separation of concerns**: Logic in `app.rs`, rendering in `ui.rs`

## Areas for Contribution

### High Priority

- [ ] Connect to real ulk logs (replace mocked activity)
- [ ] Parse `diagnostic-skills.sh` output
- [ ] Implement watch mode (auto-refresh)
- [ ] Add details panel content
- [ ] Cross-platform testing (Linux, Windows)

### Medium Priority

- [ ] Interactive agent launcher
- [ ] Project manager interface
- [ ] Audit visualizer
- [ ] Export to Markdown
- [ ] Configurable themes

### Nice to Have

- [ ] Unit tests for all modules
- [ ] Integration tests
- [ ] Benchmarks
- [ ] CI/CD pipeline
- [ ] Pre-commit hooks

## Communication

- **Issues**: Report bugs and request features via GitHub Issues
- **Discussions**: Use GitHub Discussions for questions
- **PRs**: Reference issue number in PR description

## Code of Conduct

- Be respectful and constructive
- Focus on the code, not the person
- Help others learn and grow
- Credit original authors

## License

By contributing, you agree that your contributions will be licensed under the same license as the parent ulk project.

## Questions?

Open a GitHub issue or discussion if you have questions!

---

**Happy coding!** 🦀
