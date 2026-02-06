import Foundation
import Combine

/// ViewModel for the sidebar — manages agent list, filtering, and commands.
@MainActor
final class SidebarViewModel: ObservableObject {

    @Published var agents: [Agent] = []
    @Published var searchText: String = ""
    @Published var selectedCategory: AgentCategory?
    @Published var selectedAgent: Agent?

    /// Agents grouped by category, filtered by search.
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
        return AgentCategory.allCases
            .compactMap { cat in
                guard let items = grouped[cat], !items.isEmpty else { return nil }
                return (category: cat, agents: items)
            }
    }

    var quickCommands: [QuickCommand] {
        QuickCommand.builtIn
    }

    // MARK: - Loading

    func loadAgents() {
        // Try to find the ulk repository root relative to the app bundle
        // or via a known location.
        let candidates = [
            // Development: relative to working directory
            URL(fileURLWithPath: FileManager.default.currentDirectoryPath),
            // Installed: look for ~/Developer/ulk
            FileManager.default.homeDirectoryForCurrentUser
                .appendingPathComponent("Developer/ulk"),
            // Or ~/Projects/ulk
            FileManager.default.homeDirectoryForCurrentUser
                .appendingPathComponent("Projects/ulk"),
        ]

        for candidate in candidates {
            let agentsDir = candidate.appendingPathComponent("agents")
            if FileManager.default.fileExists(atPath: agentsDir.path) {
                agents = AgentParser.loadAgents(from: candidate)
                return
            }
        }

        // Fallback: load bundled agent definitions
        agents = Self.bundledAgents
    }

    // MARK: - Bundled Fallback

    /// Hardcoded agent list when the repository is not available locally.
    private static let bundledAgents: [Agent] = [
        Agent(id: "bruce", name: "bruce", displayName: "Bruce", description: "Product Manager orchestrator — start, resume, or manage any project", model: .opus, category: .entryPoint, filePath: "", commandSlug: "bruce"),
        Agent(id: "godspeed", name: "godspeed", displayName: "Godspeed", description: "Diagnostic sub-agent — scans project, detects stack, classifies state", model: .sonnet, category: .entryPoint, filePath: "", commandSlug: "godspeed"),
        Agent(id: "spec-writer", name: "spec-writer", displayName: "Spec Writer", description: "Analyzes projects to generate comprehensive spec.md files", model: .opus, category: .workflow, filePath: "", commandSlug: "spec-writer"),
        Agent(id: "todo-generator", name: "todo-generator", displayName: "Todo Generator", description: "Creates actionable TODO lists from specifications", model: .sonnet, category: .workflow, filePath: "", commandSlug: "todo-generator"),
        Agent(id: "task-runner", name: "task-runner", displayName: "Task Runner", description: "Executes and tracks development tasks", model: .sonnet, category: .workflow, filePath: "", commandSlug: "task-runner"),
        Agent(id: "code-auditor", name: "code-auditor", displayName: "Code Auditor", description: "Code quality and architecture audit", model: .opus, category: .auditor, filePath: "", commandSlug: "code-auditor"),
        Agent(id: "a11y-auditor", name: "a11y-auditor", displayName: "A11y Auditor", description: "WCAG 2.1/2.2 accessibility audit", model: .sonnet, category: .auditor, filePath: "", commandSlug: "a11y-auditor"),
        Agent(id: "perf-auditor", name: "perf-auditor", displayName: "Perf Auditor", description: "Performance audit (Core Web Vitals, bundle analysis)", model: .sonnet, category: .auditor, filePath: "", commandSlug: "perf-auditor"),
        Agent(id: "robocop", name: "robocop", displayName: "Robocop", description: "Detective and fixer for all error types", model: .opus, category: .specialist, filePath: "", commandSlug: "robocop"),
        Agent(id: "brique", name: "brique", displayName: "Brique", description: "Figma OR HTML/Tailwind to shadcn/ui", model: .opus, category: .specialist, filePath: "", commandSlug: "brique"),
        Agent(id: "blackemperor", name: "blackemperor", displayName: "Black Emperor", description: "Unified orchestrator: audit, legacy, release, ship", model: .opus, category: .specialist, filePath: "", commandSlug: "blackemperor"),
        Agent(id: "gandalf", name: "gandalf", displayName: "Gandalf", description: "Context guardian — monitors usage, enforces session discipline", model: .sonnet, category: .specialist, filePath: "", commandSlug: "gandalf"),
        Agent(id: "sensei", name: "sensei", displayName: "Sensei", description: "Learning/explaining agent with ASCII diagrams and visualizations", model: .sonnet, category: .specialist, filePath: "", commandSlug: "sensei"),
        Agent(id: "steve", name: "steve", displayName: "Steve", description: "Apple orchestrator: API design + SwiftUI starter kit", model: .opus, category: .specialist, filePath: "", commandSlug: "steve"),
    ]
}
