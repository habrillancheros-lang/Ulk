import Foundation

/// Mirror of `./install.sh --with-*` flags. Source of truth eventually generated
/// from `framework/cli/cmd/install.go` (see CARD §risks). Keep in sync manually for v0.1.
struct InstallOption: Identifiable, Hashable {
    let id: String          // flag name without leading "--", e.g. "with-vps"
    let title: String
    let summary: String
    let category: Category
    let recommended: Bool
    let defaultOn: Bool

    enum Category: String, CaseIterable, Identifiable {
        case core = "Core"
        case skills = "Skills"
        case agents = "Agents"
        case clis = "CLIs"
        case telemetry = "Telemetry & Audit"
        case ux = "UX"
        var id: String { rawValue }
    }

    var flag: String { "--\(id)" }
}

extension InstallOption {
    static let catalog: [InstallOption] = [
        // Core
        .init(id: "with-vps", title: "VPS agents",
              summary: "Adds the VPS deploy/ops agents (provision, ssh, doctor).",
              category: .core, recommended: false, defaultOn: false),
        .init(id: "with-teams", title: "Agent Teams (experimental)",
              summary: "Enable Agent Teams via .claude/settings.local.json.",
              category: .core, recommended: false, defaultOn: false),
        .init(id: "with-managed-agents", title: "Managed Agents (Anthropic beta)",
              summary: "Cloud Claude Code sessions: ed209 · sargeras · 2b3 · ci-guard · lovecraft.",
              category: .core, recommended: true, defaultOn: false),
        .init(id: "with-faru", title: "faru kanban (long-courrier specs + dojo)",
              summary: "Git-native kanban for specs and recurring kata. Coexists with docs/todo.md.",
              category: .core, recommended: false, defaultOn: false),

        // Skills
        .init(id: "with-figma-mcp", title: "Figma MCP",
              summary: "Auto-configure the Figma MCP server.",
              category: .skills, recommended: false, defaultOn: false),
        .init(id: "without-obsidian-skills", title: "Skip Obsidian skills (kepano)",
              summary: "Opt out of the 5 bundled Obsidian skills (canonical doc base since 2026-04-29).",
              category: .skills, recommended: false, defaultOn: false),
        .init(id: "with-addy-skills", title: "addy osmani skills",
              summary: "Web perf and best-practices skills.",
              category: .skills, recommended: false, defaultOn: false),
        .init(id: "with-a11y-skills", title: "Accessibility skills (RAWeb / RAAM)",
              summary: "French accessibility audit skills.",
              category: .skills, recommended: false, defaultOn: false),
        .init(id: "with-nothing-design", title: "Nothing design system",
              summary: "Skill for the Nothing brand design language.",
              category: .skills, recommended: false, defaultOn: false),
        .init(id: "with-hue-skill", title: "Hue (design language generator)",
              summary: "/hue — full design language from a brand, URL or codebase.",
              category: .skills, recommended: true, defaultOn: false),
        .init(id: "with-logo-generator-skill", title: "Logo generator (Gemini API)",
              summary: "/logo-generator — SVG+PNG logos via Google Gemini. Requires GEMINI_API_KEY.",
              category: .skills, recommended: false, defaultOn: false),
        .init(id: "with-cwb-app-icon", title: "cwb-app-icon (SnapAI)",
              summary: "Native iOS/macOS AppIcon.appiconset via SnapAI. Requires OpenAI key.",
              category: .skills, recommended: false, defaultOn: false),
        .init(id: "with-caveman-skill", title: "caveman (CLAUDE.md compression −46%)",
              summary: "Compress CLAUDE.md using telegraphic syntax.",
              category: .skills, recommended: false, defaultOn: false),
        .init(id: "with-caveman-output-skill", title: "/caveman output mode (−79% on agent reports)",
              summary: "Telegraphic agent report mode. Clean → caveman, blocking/🚨 → normal.",
              category: .skills, recommended: true, defaultOn: false),
        .init(id: "with-kami-skill", title: "Kami (pro documents)",
              summary: "One-Pager / Long Doc / Letter / Portfolio / Resume / Slides.",
              category: .skills, recommended: false, defaultOn: false),

        // Telemetry & Audit
        .init(id: "with-memory-loop", title: "Memory loop hooks",
              summary: "MEMORY.md → docs/_memory/ → CLAUDE.md vault block.",
              category: .telemetry, recommended: false, defaultOn: false),
        .init(id: "with-cli-telemetry", title: "CLI usage telemetry",
              summary: "Track which CLIs agents actually invoke. Local-only.",
              category: .telemetry, recommended: false, defaultOn: false),
        .init(id: "with-accountability", title: "Accountability audit trail",
              summary: ".ulk-reports/accountability.jsonl — Edit/Write/Bash mutations.",
              category: .telemetry, recommended: true, defaultOn: false),
        .init(id: "with-context-mode", title: "Context Mode (token optimization)",
              summary: "Intercept >2k token outputs into SQLite. Saves $8–24/month.",
              category: .telemetry, recommended: true, defaultOn: false),
        .init(id: "with-sentinel", title: "Sentinel (pre-push/pre-deploy guards)",
              summary: "Cascade xavier+ed209 (push) and killbill+ed209 (deploy).",
              category: .telemetry, recommended: false, defaultOn: false),

        // UX
        .init(id: "with-xavier-hook", title: "Xavier SessionStart hook",
              summary: "Context card + mini-diff at session start. 0 tokens.",
              category: .ux, recommended: true, defaultOn: false),
        .init(id: "with-statusline", title: "ulk statusline",
              summary: "cwd · model · ctx% · P0 Kanban · git hash.",
              category: .ux, recommended: true, defaultOn: false),

        // CLI bundles
        .init(id: "with-container-clis", title: "Container bundle",
              summary: "docker · kubectl · helm · k9s · lazydocker.",
              category: .clis, recommended: false, defaultOn: false),
        .init(id: "with-monitoring-clis", title: "Monitoring bundle",
              summary: "vegeta · hyperfine · gping · mtr.",
              category: .clis, recommended: false, defaultOn: false),
        .init(id: "with-ai-clis", title: "AI bundle",
              summary: "ollama · apfel · aider · llm.",
              category: .clis, recommended: false, defaultOn: false),
        .init(id: "with-doc-clis", title: "Doc bundle",
              summary: "mdbook · vale · markdownlint-cli2.",
              category: .clis, recommended: false, defaultOn: false),
        .init(id: "with-data-clis", title: "Data bundle",
              summary: "jq · yq · csvkit · duckdb · visidata.",
              category: .clis, recommended: false, defaultOn: false),
        .init(id: "with-design-clis", title: "Design bundle",
              summary: "imagemagick · ffmpeg · svgo · sharp-cli.",
              category: .clis, recommended: false, defaultOn: false),
        .init(id: "with-devops-clis", title: "DevOps bundle",
              summary: "terraform · ansible · pulumi · act.",
              category: .clis, recommended: false, defaultOn: false),
        .init(id: "with-mobile-clis", title: "Mobile bundle",
              summary: "xcrun · bundler · fastlane · expo · eas-cli.",
              category: .clis, recommended: false, defaultOn: false),
        .init(id: "with-code-graph", title: "Code Review Graph MCP",
              summary: "−8.2× to −49× token savings. Python 3.10+ required.",
              category: .clis, recommended: false, defaultOn: false),
    ]

    static func grouped() -> [(Category, [InstallOption])] {
        Category.allCases.map { cat in
            (cat, catalog.filter { $0.category == cat })
        }
    }
}
