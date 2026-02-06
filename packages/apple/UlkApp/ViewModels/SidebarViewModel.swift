import Foundation

@MainActor
final class SidebarViewModel: ObservableObject {

    @Published var agents: [Agent] = []
    @Published var searchText: String = ""
    @Published var selectedAgent: Agent?

    /// Whether ulk commands are installed (either in repo or ~/.claude/commands/ulk).
    @Published var commandsInstalled: Bool = true

    /// Path to the detected ulk repository root, if any.
    @Published var repositoryRoot: URL?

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

    func loadAgents(workingDirectory: URL? = nil) {
        // Try to find the repository root
        var candidates = [
            FileManager.default.homeDirectoryForCurrentUser.appendingPathComponent("Developer/ulk"),
            FileManager.default.homeDirectoryForCurrentUser.appendingPathComponent("Projects/ulk"),
        ]

        // Prioritize the current working directory
        if let wd = workingDirectory {
            candidates.insert(wd, at: 0)
        }
        candidates.insert(URL(fileURLWithPath: FileManager.default.currentDirectoryPath), at: 0)

        var repoRoot: URL?
        for candidate in candidates {
            if FileManager.default.fileExists(atPath: candidate.appendingPathComponent("agents").path) {
                repoRoot = candidate
                break
            }
        }
        repositoryRoot = repoRoot

        // Load from all sources (repo + installed + custom commands)
        let loaded = AgentParser.loadAllAgents(repositoryRoot: repoRoot)

        if loaded.isEmpty {
            // No agents found anywhere — commands not installed
            agents = []
            commandsInstalled = false
        } else {
            agents = loaded
            commandsInstalled = true
        }
    }

    /// Check if install.sh exists in the detected repository root.
    var canInstallFromRepo: Bool {
        guard let root = repositoryRoot else { return false }
        return FileManager.default.fileExists(atPath: root.appendingPathComponent("install.sh").path)
    }

    /// Run install.sh to install ulk commands globally.
    func installCommands() async -> Bool {
        guard let root = repositoryRoot else { return false }
        let installScript = root.appendingPathComponent("install.sh").path
        guard FileManager.default.isExecutableFile(atPath: installScript) else { return false }

        let result = await ShellExecutor.run("bash \"\(installScript)\"", at: root)
        if result.exitCode == 0 {
            loadAgents()
            return true
        }
        return false
    }
}
