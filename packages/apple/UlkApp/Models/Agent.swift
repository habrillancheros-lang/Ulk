import Foundation

/// Represents a single Ulk agent parsed from the agents/ directory.
struct Agent: Identifiable, Hashable {
    let id: String
    let name: String
    let displayName: String
    let description: String
    let model: AgentModel
    let category: AgentCategory
    let filePath: String
    let commandSlug: String

    /// The slash command to invoke this agent in Claude Code.
    var slashCommand: String {
        "/ulk:agents:\(commandSlug)"
    }

    /// SF Symbol name based on agent purpose.
    var iconName: String {
        switch id {
        case "godspeed": return "bolt.circle.fill"
        case "bruce": return "pawprint.fill"
        case "spec-writer": return "doc.text.fill"
        case "todo-generator": return "checklist"
        case "sync-local": return "arrow.triangle.2.circlepath"
        case "task-runner": return "play.circle.fill"
        case "code-auditor": return "magnifyingglass.circle.fill"
        case "a11y-auditor": return "accessibility"
        case "perf-auditor": return "gauge.with.dots.needle.33percent"
        case "robocop": return "shield.checkered"
        case "documentalist": return "folder.fill"
        case "brique": return "square.grid.2x2.fill"
        case "frontend-qa": return "checkmark.seal.fill"
        case "code-simplifier": return "scissors"
        case "blackemperor": return "crown.fill"
        case "notion-importer": return "square.and.arrow.down.fill"
        case "brigitte": return "bubble.left.and.bubble.right.fill"
        case "picsou": return "dollarsign.circle.fill"
        case "steve": return "apple.logo"
        case "svg-analyzer": return "photo.artframe"
        case "ranma": return "arrow.right.arrow.left"
        case "seo-auditor": return "globe"
        case "pencil-generator": return "pencil.and.outline"
        case "gandalf": return "brain.head.profile"
        case "visual-auditor": return "eye.fill"
        case "marketing-maestro": return "megaphone.fill"
        case "beetlejuice": return "text.badge.checkmark"
        case "sensei": return "graduationcap.fill"
        case "backoffice-auditor": return "tablecells.fill"
        case "astride": return "theatermask.and.paintbrush.fill"
        case "context-generator": return "text.document"
        default: return "cpu"
        }
    }
}

// MARK: - Agent Model

enum AgentModel: String, CaseIterable {
    case opus
    case sonnet

    var displayName: String {
        switch self {
        case .opus: return "Opus"
        case .sonnet: return "Sonnet"
        }
    }

    var badgeColor: String {
        switch self {
        case .opus: return "nord10"   // Blue
        case .sonnet: return "nord14"  // Green
        }
    }
}

// MARK: - Agent Category

enum AgentCategory: String, CaseIterable, Identifiable {
    case entryPoint = "Entry Points"
    case workflow = "Workflow"
    case auditor = "Auditors"
    case specialist = "Specialists"
    case analyzer = "Stack Analyzers"
    case deploy = "Deployment"
    case test = "Testing"
    case vps = "VPS / Infra"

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

    var sortOrder: Int {
        switch self {
        case .entryPoint: return 0
        case .workflow: return 1
        case .auditor: return 2
        case .specialist: return 3
        case .analyzer: return 4
        case .deploy: return 5
        case .test: return 6
        case .vps: return 7
        }
    }
}
