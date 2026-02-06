import Foundation

struct Agent: Identifiable, Hashable {
    let id: String
    let displayName: String
    let description: String
    let model: AgentModel
    let category: AgentCategory
    let source: Source

    enum Source: String, Hashable {
        case repository     // From agents/ directory in repo
        case installed      // From ~/.claude/commands/ulk/
        case custom         // From ~/.claude/commands/ (non-ulk)
        case bundled        // Hardcoded fallback
    }

    init(id: String, displayName: String, description: String, model: AgentModel, category: AgentCategory, source: Source = .bundled) {
        self.id = id
        self.displayName = displayName
        self.description = description
        self.model = model
        self.category = category
        self.source = source
    }

    var slashCommand: String {
        switch source {
        case .custom:
            return "/\(id)"
        default:
            return "/ulk:agents:\(id)"
        }
    }

    var iconName: String {
        if let icon = Self.iconMap[id] { return icon }
        if id.hasPrefix("analyze-") { return "waveform.and.magnifyingglass" }
        if id.hasPrefix("deploy-") { return "icloud.and.arrow.up.fill" }
        if id.hasPrefix("test-") { return "checkmark.circle.fill" }
        if id.hasSuffix("-vps") { return "server.rack" }
        return "command.square.fill"
    }

    // swiftlint:disable:next line_length
    private static let iconMap: [String: String] = [
        // Entry Points
        "godspeed": "bolt.circle.fill", "bruce": "pawprint.fill",
        // Workflow
        "spec-writer": "doc.text.fill", "todo-generator": "checklist",
        "sync-local": "arrow.triangle.2.circlepath", "task-runner": "play.circle.fill",
        "context-generator": "text.document",
        // Auditors
        "code-auditor": "magnifyingglass.circle.fill", "a11y-auditor": "accessibility",
        "perf-auditor": "gauge.with.dots.needle.33percent", "frontend-qa": "checkmark.seal.fill",
        "seo-auditor": "globe", "visual-auditor": "eye.fill", "backoffice-auditor": "tablecells.fill",
        // Specialists
        "robocop": "shield.checkered", "documentalist": "folder.fill",
        "brique": "square.grid.2x2.fill", "code-simplifier": "scissors",
        "blackemperor": "crown.fill", "notion-importer": "square.and.arrow.down.fill",
        "brigitte": "bubble.left.and.bubble.right.fill", "picsou": "dollarsign.circle.fill",
        "steve": "apple.logo", "svg-analyzer": "photo.artframe",
        "ranma": "arrow.right.arrow.left", "pencil-generator": "pencil.and.outline",
        "gandalf": "brain.head.profile", "marketing-maestro": "megaphone.fill",
        "beetlejuice": "text.badge.checkmark", "sensei": "graduationcap.fill",
        "astride": "theatermask.and.paintbrush.fill",
        // Stack Analyzers
        "analyze-astro": "sparkles", "analyze-next": "arrowshape.right.fill",
        "analyze-nuxt": "leaf.fill", "analyze-spip": "globe.europe.africa.fill",
        "analyze-swiftui": "swift",
        // Deployment
        "deploy-vercel": "triangle.fill", "deploy-netlify": "link.circle.fill",
        "deploy-cloudflare": "bolt.shield.fill", "deploy-docker": "shippingbox.fill",
        "deploy-aws": "cloud.fill",
        // Testing
        "test-unit": "testtube.2", "test-e2e": "rectangle.on.rectangle.angled",
        // VPS
        "orchestrateur-vps": "gearshape.2.fill", "audit-vps": "stethoscope",
        "securite-vps": "lock.shield.fill", "monitoring-vps": "chart.xyaxis.line",
        "docker-vps": "cube.fill", "reseau-vps": "network",
        "backups-vps": "externaldrive.fill", "deploiement-vps": "arrow.up.doc.fill",
        "cicd-vps": "arrow.triangle.branch", "incidents-vps": "exclamationmark.triangle.fill",
        "cleanup-vps": "trash.circle.fill", "installateur-vps": "wrench.and.screwdriver.fill",
        "migration-vps": "airplane", "documentation-vps": "book.closed.fill",
        "environnements-vps": "square.stack.3d.up.fill", "couts-ressources-vps": "chart.bar.fill",
        "compliance-vps": "checkmark.shield.fill",
    ]
}

enum AgentModel: String {
    case opus, sonnet
    var displayName: String { rawValue.capitalized }
}

enum AgentCategory: String, CaseIterable, Identifiable {
    case entryPoint = "Entry Points"
    case workflow = "Workflow"
    case auditor = "Auditors"
    case specialist = "Specialists"
    case analyzer = "Stack Analyzers"
    case deploy = "Deployment"
    case test = "Testing"
    case vps = "VPS Infrastructure"

    var id: String { rawValue }

    var iconName: String {
        switch self {
        case .entryPoint: return "star.fill"
        case .workflow: return "arrow.triangle.branch"
        case .auditor: return "magnifyingglass"
        case .specialist: return "wrench.and.screwdriver.fill"
        case .analyzer: return "cpu"
        case .deploy: return "icloud.and.arrow.up.fill"
        case .test: return "testtube.2"
        case .vps: return "server.rack"
        }
    }
}
