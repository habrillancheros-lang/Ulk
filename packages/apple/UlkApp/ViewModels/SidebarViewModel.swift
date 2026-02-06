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
        let home = FileManager.default.homeDirectoryForCurrentUser

        var candidates: [URL] = []
        candidates.append(URL(fileURLWithPath: FileManager.default.currentDirectoryPath))
        if let wd = workingDirectory {
            candidates.insert(wd, at: 0)
        }
        for suffix in AppConstants.Paths.repoCandidateSuffixes {
            candidates.append(home.appendingPathComponent(suffix))
        }

        var repoRoot: URL?
        for candidate in candidates {
            let agentsPath = candidate.appendingPathComponent(AppConstants.Paths.agentsDirectory)
            var isDir: ObjCBool = false
            if FileManager.default.fileExists(atPath: agentsPath.path, isDirectory: &isDir), isDir.boolValue {
                repoRoot = candidate
                break
            }
        }
        repositoryRoot = repoRoot

        let loaded = AgentParser.loadAllAgents(repositoryRoot: repoRoot)

        if loaded.isEmpty {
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
        return FileManager.default.fileExists(atPath: root.appendingPathComponent(AppConstants.Paths.installScript).path)
    }

    /// Run install.sh to install ulk commands globally (uses direct exec to avoid shell injection).
    func installCommands() async -> Bool {
        guard let root = repositoryRoot else { return false }
        let scriptPath = root.appendingPathComponent(AppConstants.Paths.installScript).path
        guard FileManager.default.isExecutableFile(atPath: scriptPath) else { return false }

        let result = await ShellExecutor.runDirect(AppConstants.Process.shellPath, arguments: [scriptPath], at: root)
        if result.exitCode == 0 {
            loadAgents()
            return true
        }
        return false
    }
}
