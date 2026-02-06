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
        switch id {
        // Entry Points
        case "godspeed": return "bolt.circle.fill"
        case "bruce": return "pawprint.fill"
        // Workflow
        case "spec-writer": return "doc.text.fill"
        case "todo-generator": return "checklist"
        case "sync-local": return "arrow.triangle.2.circlepath"
        case "task-runner": return "play.circle.fill"
        case "context-generator": return "text.document"
        // Auditors
        case "code-auditor": return "magnifyingglass.circle.fill"
        case "a11y-auditor": return "accessibility"
        case "perf-auditor": return "gauge.with.dots.needle.33percent"
        case "frontend-qa": return "checkmark.seal.fill"
        case "seo-auditor": return "globe"
        case "visual-auditor": return "eye.fill"
        case "backoffice-auditor": return "tablecells.fill"
        // Specialists
        case "robocop": return "shield.checkered"
        case "documentalist": return "folder.fill"
        case "brique": return "square.grid.2x2.fill"
        case "code-simplifier": return "scissors"
        case "blackemperor": return "crown.fill"
        case "notion-importer": return "square.and.arrow.down.fill"
        case "brigitte": return "bubble.left.and.bubble.right.fill"
        case "picsou": return "dollarsign.circle.fill"
        case "steve": return "apple.logo"
        case "svg-analyzer": return "photo.artframe"
        case "ranma": return "arrow.right.arrow.left"
        case "pencil-generator": return "pencil.and.outline"
        case "gandalf": return "brain.head.profile"
        case "marketing-maestro": return "megaphone.fill"
        case "beetlejuice": return "text.badge.checkmark"
        case "sensei": return "graduationcap.fill"
        case "astride": return "theatermask.and.paintbrush.fill"
        // Stack Analyzers (each stack gets a unique icon)
        case "analyze-astro": return "sparkles"
        case "analyze-next": return "arrowshape.right.fill"
        case "analyze-nuxt": return "leaf.fill"
        case "analyze-spip": return "globe.europe.africa.fill"
        case "analyze-swiftui": return "swift"
        case _ where id.hasPrefix("analyze-"): return "waveform.and.magnifyingglass"
        // Deployment (each provider gets a unique icon)
        case "deploy-vercel": return "triangle.fill"
        case "deploy-netlify": return "link.circle.fill"
        case "deploy-cloudflare": return "bolt.shield.fill"
        case "deploy-docker": return "shippingbox.fill"
        case "deploy-aws": return "cloud.fill"
        case _ where id.hasPrefix("deploy-"): return "icloud.and.arrow.up.fill"
        // Testing
        case "test-unit": return "testtube.2"
        case "test-e2e": return "rectangle.on.rectangle.angled"
        case _ where id.hasPrefix("test-"): return "checkmark.circle.fill"
        // VPS (each role gets a unique icon)
        case "orchestrateur-vps": return "gearshape.2.fill"
        case "audit-vps": return "stethoscope"
        case "securite-vps": return "lock.shield.fill"
        case "monitoring-vps": return "chart.xyaxis.line"
        case "docker-vps": return "cube.fill"
        case "reseau-vps": return "network"
        case "backups-vps": return "externaldrive.fill"
        case "deploiement-vps": return "arrow.up.doc.fill"
        case "cicd-vps": return "arrow.triangle.branch"
        case "incidents-vps": return "exclamationmark.triangle.fill"
        case "cleanup-vps": return "trash.circle.fill"
        case "installateur-vps": return "wrench.and.screwdriver.fill"
        case "migration-vps": return "airplane"
        case "documentation-vps": return "book.closed.fill"
        case "environnements-vps": return "square.stack.3d.up.fill"
        case "couts-ressources-vps": return "chart.bar.fill"
        case "compliance-vps": return "checkmark.shield.fill"
        case _ where id.hasSuffix("-vps"): return "server.rack"
        // Default
        default: return "command.square.fill"
        }
    }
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
