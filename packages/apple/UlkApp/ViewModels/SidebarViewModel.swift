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

    private static let bundledAgents: [Agent] = [
        Agent(id: "bruce", displayName: "Bruce", description: "Product Manager orchestrator", model: .opus, category: .entryPoint),
        Agent(id: "godspeed", displayName: "Godspeed", description: "Diagnostic sub-agent", model: .sonnet, category: .entryPoint),
        Agent(id: "spec-writer", displayName: "Spec Writer", description: "Generate comprehensive spec.md", model: .opus, category: .workflow),
        Agent(id: "todo-generator", displayName: "Todo Generator", description: "Create actionable TODO lists", model: .sonnet, category: .workflow),
        Agent(id: "task-runner", displayName: "Task Runner", description: "Execute and track tasks", model: .sonnet, category: .workflow),
        Agent(id: "code-auditor", displayName: "Code Auditor", description: "Code quality and architecture audit", model: .opus, category: .auditor),
        Agent(id: "a11y-auditor", displayName: "A11y Auditor", description: "WCAG 2.1/2.2 accessibility audit", model: .sonnet, category: .auditor),
        Agent(id: "perf-auditor", displayName: "Perf Auditor", description: "Performance audit", model: .sonnet, category: .auditor),
        Agent(id: "robocop", displayName: "Robocop", description: "Detective and fixer for all error types", model: .opus, category: .specialist),
        Agent(id: "brique", displayName: "Brique", description: "Figma OR HTML/Tailwind to shadcn/ui", model: .opus, category: .specialist),
        Agent(id: "blackemperor", displayName: "Black Emperor", description: "Unified orchestrator: audit, legacy, release, ship", model: .opus, category: .specialist),
        Agent(id: "gandalf", displayName: "Gandalf", description: "Context guardian", model: .sonnet, category: .specialist),
        Agent(id: "sensei", displayName: "Sensei", description: "Learning/explaining agent", model: .sonnet, category: .specialist),
        Agent(id: "steve", displayName: "Steve", description: "Apple orchestrator: API + SwiftUI", model: .opus, category: .specialist),
    ]
}
