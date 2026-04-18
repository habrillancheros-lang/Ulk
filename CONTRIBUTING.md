# Contributing to ulk

Thank you for your interest in contributing to ulk!

## Ways to contribute

- **New agents** — Add a specialized agent for a use case not yet covered
- **Improve existing agents** — Sharpen prompts, fix drifts, add modes
- **Community skills** — Contribute skills for frameworks or design systems
- **Bug reports** — Open an issue if an agent misbehaves

## Adding a new agent

1. Pick the next available number (`prochain: 56` — see `agents/CLAUDE.md`)
2. Place it in the appropriate folder (`agents/<category>/NN-name.md`)
3. Follow the frontmatter spec in `.claude/rules/agents-authoring.md`
4. Add `invocation:` and `type: custom-command` — required fields
5. Choose `model: opus` or `model: sonnet` per `agents/_shared/model-policy.md`
6. Regenerate the registry: `node cheatheet/generate-registry.cjs`
7. Open a PR with a short description of what the agent does and when to use it

## Commit style

```
feat(agents): add NN-myagent — short description
fix(agents): correct drift in 01-shuri invocation
docs: update CLAUDE.md agent count
chore: regenerate registry after agent move
```

## Running tests

```bash
npm test          # All packages
./install.sh --check  # CLI + Skills diagnostic
```

## Code of Conduct

This project follows the [Contributor Covenant](CODE_OF_CONDUCT.md).

## Questions

Open an issue or start a Discussion on GitHub.
