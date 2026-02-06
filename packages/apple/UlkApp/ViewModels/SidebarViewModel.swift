import Foundation

@MainActor
final class SidebarViewModel: ObservableObject {

    @Published var agents: [Agent] = []
    @Published var searchText: String = ""
    @Published var selectedAgent: Agent?

    /// Number of agents loaded from disk (vs bundled fallback)
    var loadedFromDisk: Bool { agents.first?.source != .bundled }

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
        // Try to find the repository root
        let candidates = [
            URL(fileURLWithPath: FileManager.default.currentDirectoryPath),
            FileManager.default.homeDirectoryForCurrentUser.appendingPathComponent("Developer/ulk"),
            FileManager.default.homeDirectoryForCurrentUser.appendingPathComponent("Projects/ulk"),
        ]

        var repositoryRoot: URL?
        for candidate in candidates {
            if FileManager.default.fileExists(atPath: candidate.appendingPathComponent("agents").path) {
                repositoryRoot = candidate
                break
            }
        }

        // Load from all sources (repo + installed + custom commands)
        let loaded = AgentParser.loadAllAgents(repositoryRoot: repositoryRoot)

        if loaded.isEmpty {
            agents = Self.bundledAgents
        } else {
            agents = loaded
        }
    }

    // MARK: - Complete bundled agent list (fallback when no sources found)

    static let bundledAgents: [Agent] = [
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

        // Deployment
        Agent(id: "deploy-vercel", displayName: "Deploy Vercel", description: "Auto-deploy to Vercel: config, env vars, previews, production", model: .sonnet, category: .deploy),
        Agent(id: "deploy-netlify", displayName: "Deploy Netlify", description: "Auto-deploy to Netlify: config, redirects, headers, serverless functions", model: .sonnet, category: .deploy),
        Agent(id: "deploy-cloudflare", displayName: "Deploy Cloudflare", description: "Deploy to Cloudflare Pages or Workers with Wrangler", model: .sonnet, category: .deploy),
        Agent(id: "deploy-docker", displayName: "Deploy Docker", description: "Create Dockerfile and docker-compose.yml, build and deploy containers", model: .sonnet, category: .deploy),
        Agent(id: "deploy-aws", displayName: "Deploy AWS", description: "Deploy to AWS: S3 + CloudFront or ECS/Elastic Beanstalk", model: .sonnet, category: .deploy),

        // Testing
        Agent(id: "test-unit", displayName: "Test Unit", description: "Configure and generate unit tests with Jest, Vitest, or native framework", model: .sonnet, category: .test),
        Agent(id: "test-e2e", displayName: "Test E2E", description: "Configure and run end-to-end tests with Playwright or Cypress", model: .sonnet, category: .test),

        // VPS Infrastructure
        Agent(id: "orchestrateur-vps", displayName: "Orchestrateur VPS", description: "Coordinates all VPS agents, analyzes requests and delegates", model: .opus, category: .vps),
        Agent(id: "audit-vps", displayName: "Audit VPS", description: "Complete server analysis: OS, services, resources, security, performance", model: .opus, category: .vps),
        Agent(id: "securite-vps", displayName: "Securite VPS", description: "Server hardening: SSH, firewall, fail2ban, permissions, updates", model: .opus, category: .vps),
        Agent(id: "monitoring-vps", displayName: "Monitoring VPS", description: "Install and configure monitoring: uptime, metrics, alerts, dashboards", model: .opus, category: .vps),
        Agent(id: "docker-vps", displayName: "Docker VPS", description: "Container infrastructure: docker-compose, networks, volumes, images", model: .opus, category: .vps),
        Agent(id: "reseau-vps", displayName: "Reseau VPS", description: "Network management: DNS, reverse-proxy, TLS certificates, redirects", model: .opus, category: .vps),
        Agent(id: "backups-vps", displayName: "Backups VPS", description: "Backup setup and verification: auto, rotation, restore tests", model: .opus, category: .vps),
        Agent(id: "deploiement-vps", displayName: "Deploiement VPS", description: "Application deployment: build, run, update, rollback, migrations", model: .opus, category: .vps),
        Agent(id: "cicd-vps", displayName: "CI/CD VPS", description: "Continuous integration/deployment: GitHub Actions, GitLab CI, secrets", model: .opus, category: .vps),
        Agent(id: "incidents-vps", displayName: "Incidents VPS", description: "Incident diagnosis and resolution: services down, 502/503, crashes", model: .opus, category: .vps),
        Agent(id: "cleanup-vps", displayName: "Cleanup VPS", description: "Server maintenance: Docker images, logs, volumes, caches", model: .opus, category: .vps),
        Agent(id: "installateur-vps", displayName: "Installateur VPS", description: "Service installation: Ollama, PostgreSQL, MongoDB, Redis, Minio", model: .opus, category: .vps),
        Agent(id: "migration-vps", displayName: "Migration VPS", description: "Infrastructure transfers: server migration, IP/DNS changes", model: .opus, category: .vps),
        Agent(id: "documentation-vps", displayName: "Documentation VPS", description: "Technical docs: runbooks, architecture diagrams, service inventory", model: .opus, category: .vps),
        Agent(id: "environnements-vps", displayName: "Environnements VPS", description: "Environment management: prod/staging/test isolation, .env, access", model: .opus, category: .vps),
        Agent(id: "couts-ressources-vps", displayName: "Couts Ressources VPS", description: "Resource monitoring: CPU, RAM, disk optimization, saturation alerts", model: .opus, category: .vps),
        Agent(id: "compliance-vps", displayName: "Compliance VPS", description: "Compliance: GDPR, access audit, traceability, log retention, encryption", model: .opus, category: .vps),
    ]
}
