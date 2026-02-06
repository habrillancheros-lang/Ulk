import Foundation

@MainActor
final class SidebarViewModel: ObservableObject {

    @Published var agents: [Agent] = []
    @Published var searchText: String = ""
    @Published var selectedAgent: Agent?

    var groupedAgents: [(category: AgentCategory, agents: [Agent])] {
        let filtered: [Agent]
        if searchText.isEmpty {
            filtered = agents
        } else {
            let query = searchText.lowercased()
            filtered = agents.filter {
                $0.displayName.lowercased().contains(query)
                || $0.description.lowercased().contains(query)
                || $0.id.lowercased().contains(query)
            }
        }

        let grouped = Dictionary(grouping: filtered, by: \.category)
        return AgentCategory.allCases.compactMap { cat in
            guard let items = grouped[cat], !items.isEmpty else { return nil }
            return (category: cat, agents: items)
        }
    }

    func loadAgents() {
        let candidates = [
            URL(fileURLWithPath: FileManager.default.currentDirectoryPath),
            FileManager.default.homeDirectoryForCurrentUser.appendingPathComponent("Developer/ulk"),
            FileManager.default.homeDirectoryForCurrentUser.appendingPathComponent("Projects/ulk"),
        ]

        for candidate in candidates {
            if FileManager.default.fileExists(atPath: candidate.appendingPathComponent("agents").path) {
                agents = AgentParser.loadAgents(from: candidate)
                return
            }
        }

        agents = Self.bundledAgents
    }

    // MARK: - Complete bundled agent list (fallback when agents/ directory not found)

    private static let bundledAgents: [Agent] = [
        // Entry Points
        Agent(id: "bruce", displayName: "Bruce", description: "Product Manager orchestrator — starts, resumes, or accompanies any project", model: .opus, category: .entryPoint),
        Agent(id: "godspeed", displayName: "Godspeed", description: "Diagnostic sub-agent — scans project, detects stack, classifies state", model: .sonnet, category: .entryPoint),

        // Workflow
        Agent(id: "spec-writer", displayName: "Spec Writer", description: "Analyzes projects to produce clear, actionable spec.md documents", model: .opus, category: .workflow),
        Agent(id: "todo-generator", displayName: "Todo Generator", description: "Generates detailed, actionable TODO list from spec.md", model: .sonnet, category: .workflow),
        Agent(id: "sync-local", displayName: "Sync Local", description: "Synchronizes local project documentation (spec, CLAUDE, README)", model: .sonnet, category: .workflow),
        Agent(id: "task-runner", displayName: "Task Runner", description: "Implements tasks from docs/todo.md one by one, tracks progress", model: .sonnet, category: .workflow),
        Agent(id: "context-generator", displayName: "Context Generator", description: "Generates llm.txt snapshot (15K chars max) for instant LLM onboarding", model: .sonnet, category: .workflow),

        // Auditors
        Agent(id: "code-auditor", displayName: "Code Auditor", description: "Comprehensive code audit: architecture, quality, security, performance, debt", model: .opus, category: .auditor),
        Agent(id: "a11y-auditor", displayName: "A11y Auditor", description: "Complete accessibility audit to WCAG 2.1/2.2 standards", model: .sonnet, category: .auditor),
        Agent(id: "perf-auditor", displayName: "Perf Auditor", description: "Frontend and backend performance audit: bundle, Core Web Vitals, caching", model: .sonnet, category: .auditor),
        Agent(id: "seo-auditor", displayName: "SEO Auditor", description: "SEO & GEO audit: meta, sitemap, schema.org, Core Web Vitals, AI citations", model: .sonnet, category: .auditor),
        Agent(id: "visual-auditor", displayName: "Visual Auditor", description: "Visual audit via Chrome DevTools MCP: screenshots, DOM/CSS, LCP/CLS/FCP", model: .opus, category: .auditor),
        Agent(id: "backoffice-auditor", displayName: "Backoffice Auditor", description: "Back Office consistency auditor: Next.js + Shadcn UI standardization", model: .opus, category: .auditor),
        Agent(id: "frontend-qa", displayName: "Frontend QA", description: "Unified frontend QA: full audit, landing page, or shadcn deep audit", model: .sonnet, category: .auditor),

        // Specialists
        Agent(id: "robocop", displayName: "Robocop", description: "Detective and fixer for all error types: runtime, compilation, tests, linting", model: .opus, category: .specialist),
        Agent(id: "documentalist", displayName: "Documentalist", description: "Manages /docs folder — organizes, cleans, validates documentation", model: .sonnet, category: .specialist),
        Agent(id: "brique", displayName: "Brique", description: "Transforms Figma designs OR HTML/Tailwind into shadcn/ui components", model: .opus, category: .specialist),
        Agent(id: "code-simplifier", displayName: "Code Simplifier", description: "Codebase simplification audit, identifies and applies improvements", model: .opus, category: .specialist),
        Agent(id: "blackemperor", displayName: "Black Emperor", description: "Unified orchestrator: audit, legacy revival, release check, ship", model: .opus, category: .specialist),
        Agent(id: "notion-importer", displayName: "Notion Importer", description: "Imports Notion page with links → generates spec and todo in /docs", model: .sonnet, category: .specialist),
        Agent(id: "brigitte", displayName: "Brigitte", description: "Unified comms + sync: non-tech communications and Notion/Linear sync", model: .sonnet, category: .specialist),
        Agent(id: "picsou", displayName: "Picsou", description: "Hosting cost estimator: compares providers, generates monthly/annual estimates", model: .opus, category: .specialist),
        Agent(id: "steve", displayName: "Steve", description: "Unified Apple orchestrator: API design + SwiftUI starter kit generation", model: .opus, category: .specialist),
        Agent(id: "svg-analyzer", displayName: "SVG Analyzer", description: "React/Next.js project analysis — inventories pages, generates SVG visualizations", model: .opus, category: .specialist),
        Agent(id: "ranma", displayName: "Ranma", description: "Migration planning agent: analyzes source → generates migration plan", model: .opus, category: .specialist),
        Agent(id: "pencil-generator", displayName: "Pencil Generator", description: "Next.js to Pencil: generates .pen files with design tokens", model: .opus, category: .specialist),
        Agent(id: "gandalf", displayName: "Gandalf", description: "Context guardian — monitors usage, enforces session discipline", model: .sonnet, category: .specialist),
        Agent(id: "marketing-maestro", displayName: "Marketing Maestro", description: "Marketing orchestrator: CRO, copywriting, digital presence for showcase sites", model: .opus, category: .specialist),
        Agent(id: "beetlejuice", displayName: "Beetlejuice", description: "Markdown to Notion QA: transforms tasks into enriched Notion databases", model: .sonnet, category: .specialist),
        Agent(id: "sensei", displayName: "Sensei", description: "Learning/explaining agent: explains code, generates visualizations", model: .opus, category: .specialist),
        Agent(id: "astride", displayName: "Astride", description: "Sarcastic code reviewer — excellent advice wrapped in contempt", model: .opus, category: .specialist),

        // Stack Analyzers
        Agent(id: "analyze-astro", displayName: "Analyze Astro", description: "In-depth Astro analysis: Islands, Content Collections, performance", model: .sonnet, category: .analyzer),
        Agent(id: "analyze-next", displayName: "Analyze Next.js", description: "In-depth Next.js analysis: App Router, Server/Client Components", model: .sonnet, category: .analyzer),
        Agent(id: "analyze-nuxt", displayName: "Analyze Nuxt", description: "In-depth Nuxt analysis: SSR, hydration, Nuxt UI migration", model: .sonnet, category: .analyzer),
        Agent(id: "analyze-spip", displayName: "Analyze SPIP", description: "In-depth SPIP analysis: squelettes, boucles, CVT, plugins", model: .sonnet, category: .analyzer),
        Agent(id: "analyze-swiftui", displayName: "Analyze SwiftUI", description: "In-depth SwiftUI analysis: MVVM, TCA, multi-platform", model: .sonnet, category: .analyzer),
    ]
}
