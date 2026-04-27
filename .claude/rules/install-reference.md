---
paths:
  - "install.sh"
  - "framework/install/**"
  - "framework/community-skills/**"
---

# Options install.sh et Community Skills

## Options install.sh

```bash
./install.sh                              # Installation de base (inclut Figma + Swift + Flutter skills)
./install.sh --with-vps                   # + agents VPS
./install.sh --with-teams                 # + Agent Teams (expérimental)
./install.sh --with-figma-mcp             # + configurer le serveur MCP Figma automatiquement
./install.sh --with-addy-skills           # + skills addyosmani
./install.sh --with-a11y-skills           # + skills accessibilité (RAWeb/RAAM)
./install.sh --with-obsidian-skills       # + skills Obsidian (kepano)
./install.sh --with-nothing-design        # + skill Nothing design system (dominikmartn)
./install.sh --with-hue-skill             # + skill Hue design language generator (dominikmartn)
./install.sh --with-memory-loop           # + hooks memory loop
./install.sh --with-xavier-hook           # + hook SessionStart Xavier (carte contexte + mini-diff, 0 tokens Claude)
./install.sh --with-cli-telemetry         # + hook CLI usage tracking → ./framework/tools/cli-report.sh
./install.sh --with-accountability        # + audit trail mutations (Edit/Write/Bash) → .ulk-reports/accountability.jsonl
./install.sh --with-logo-generator-skill  # + skill logo-generator (SVG+PNG logos via Gemini API, requiert GEMINI_API_KEY)
./install.sh --with-cwb-app-icon          # + skill cwb-app-icon (SnapAI → AppIcon natif iOS/macOS, requiert clé OpenAI)
./install.sh --with-caveman-skill         # + skill caveman-compress (compression CLAUDE.md -46% tokens, MIT)
./install.sh --dry-run                    # Simuler sans modifier
```

## Community Skills (bundlés par défaut)

Figma (7) : figma-use, figma-implement-design, figma-code-connect, figma-generate-library, figma-generate-design, figma-create-design-system-rules, figma-create-new-file — installés sous `~/.claude/skills/figma-*/`
Swift (7) : SwiftUI Pro, SwiftData Pro, Concurrency Pro, Testing Pro, iOS A11y, Architecture, Security — installés sous `~/.claude/skills/swift-*/`
Flutter (2) : Flutter Tester, OWASP Mobile Security — installés sous `~/.claude/skills/flutter-*/`
context-audit (1) : `/context-audit` — health score 0-100, détecte token waste (MCP inutiles · CLAUDE.md bloaté · skills surdimensionnées · settings manquants) — installé sous `~/.claude/skills/context-audit/`
architecture-diagram (1) : `/architecture-diagram` — diagrammes d'architecture HTML+SVG self-contained, $0, aucune API, 100% local (Cocoon-AI, MIT) — installé sous `~/.claude/skills/architecture-diagram/` · hint d'invocation depuis shuri (01) et strange (16)

cwb-app-icon (1, opt-in) : `/cwb-app-icon` — génère AppIcon.appiconset natif via SnapAI (IA, ~$0.04) + mobicon · iOS 26 Liquid Glass · macOS/watchOS · installé sous `~/.claude/skills/cwb-app-icon/` via `--with-cwb-app-icon`
hue (1, opt-in) : `/hue` — génère un design language complet (design-model.yaml + SKILL.md + tokens + composants + previews HTML) à partir d'une marque, URL, screenshots ou codebase · installé sous `~/.claude/skills/hue/` via `--with-hue-skill`
logo-generator (1, opt-in) : `/logo-generator` — génère logos SVG+PNG via Google Gemini API (~$0.01-0.05/image, requiert `GEMINI_API_KEY`) · pipeline 5 phases (brief → concepts → SVG → PNG → showcase) · installé sous `~/.claude/skills/logo-generator/` via `--with-logo-generator-skill` · hint d'invocation depuis Stark (58)

Sources : `framework/community-skills/figma/` (Figma Inc., Figma Terms) · `framework/community-skills/swift/` (twostraws + communauté) · `framework/community-skills/flutter/` (Harishwarrior) · `framework/community-skills/nothing/` (dominikmartn, MIT) · `framework/community-skills/hue/` (dominikmartn, MIT) · `framework/community-skills/context-audit/` (Vesely/skills) · `framework/community-skills/cwb-app-icon/` (Code with Beto, MIT — adapté natif par ulk) · `framework/community-skills/architecture-diagram/` (Cocoon-AI, MIT) · `framework/community-skills/logo-generator/` (op7418, MIT)
