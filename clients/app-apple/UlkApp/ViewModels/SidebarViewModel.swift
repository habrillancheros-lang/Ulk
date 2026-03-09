import Foundation

@MainActor
final class SidebarViewModel: ObservableObject {

    @Published var agents: [Agent] = []
    @Published var searchText: String = ""
    @Published var selectedAgent: Agent?
    @Published var favoriteIDs: Set<String> = []

    /// Whether ulk commands are installed (either in repo or ~/.claude/commands/ulk).
    @Published var commandsInstalled: Bool = true

    /// Path to the detected ulk repository root, if any.
    @Published var repositoryRoot: URL?

    /// Current update state for the agent repository.
    @Published var updateState: UpdateState = .idle

    /// Summary of what the repo vs installed looks like.
    @Published var agentStats: AgentStats?

    enum UpdateState: Equatable {
        case idle
        case checking
        case upToDate
        case updateAvailable(commits: Int)
        case pulling
        case installing
        case error(String)
    }

    struct AgentStats: Equatable {
        let repoCount: Int
        let installedCount: Int
        let customCount: Int
        let total: Int
    }

    // MARK: - Favorites

    func loadFavorites() {
        if let saved = UserDefaults.standard.array(forKey: AppConstants.SettingsKey.favoriteAgents) as? [String] {
            favoriteIDs = Set(saved)
        }
    }

    func toggleFavorite(_ agent: Agent) {
        if favoriteIDs.contains(agent.id) {
            favoriteIDs.remove(agent.id)
        } else {
            favoriteIDs.insert(agent.id)
        }
        UserDefaults.standard.set(Array(favoriteIDs), forKey: AppConstants.SettingsKey.favoriteAgents)
    }

    var favoriteAgents: [Agent] {
        agents.filter { favoriteIDs.contains($0.id) }
    }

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

    // MARK: - Load Agents

    func loadAgents(workingDirectory: URL? = nil) {
        loadFavorites()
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
            agentStats = nil
        } else {
            agents = loaded
            commandsInstalled = true
            agentStats = AgentStats(
                repoCount: loaded.filter { $0.source == .repository }.count,
                installedCount: loaded.filter { $0.source == .installed }.count,
                customCount: loaded.filter { $0.source == .custom }.count,
                total: loaded.count
            )
        }
    }

    // MARK: - Check for Updates

    /// Check if the repo has new commits on remote.
    func checkForUpdates() async {
        guard let root = repositoryRoot else {
            updateState = .error(AppConstants.Update.notAGitRepo)
            return
        }

        // Verify it's a git repo
        let gitDir = root.appendingPathComponent(".git")
        guard FileManager.default.fileExists(atPath: gitDir.path) else {
            updateState = .error(AppConstants.Update.notAGitRepo)
            return
        }

        updateState = .checking

        // Fetch latest from remote
        let fetch = await ShellExecutor.run("git fetch", at: root)
        guard fetch.exitCode == 0 else {
            updateState = .error(AppConstants.Update.pullFailed)
            return
        }

        // Count commits behind
        let result = await ShellExecutor.run("git rev-list --count HEAD..@{u}", at: root)
        if result.exitCode == 0, let count = Int(result.output.trimmingCharacters(in: .whitespacesAndNewlines)), count > 0 {
            updateState = .updateAvailable(commits: count)
        } else {
            updateState = .upToDate
        }
    }

    // MARK: - Pull & Update

    /// Pull latest changes and re-install commands.
    func pullAndUpdate() async {
        guard let root = repositoryRoot else { return }

        updateState = .pulling
        let pull = await ShellExecutor.run("git pull", at: root)
        guard pull.exitCode == 0 else {
            updateState = .error(AppConstants.Update.pullFailed)
            return
        }

        // Re-install if install.sh exists
        if canInstallFromRepo {
            updateState = .installing
            let success = await installCommands()
            if !success {
                updateState = .error(AppConstants.Update.installFailed)
                return
            }
        }

        // Reload agents and mark up-to-date
        loadAgents()
        updateState = .upToDate
    }

    // MARK: - Install

    /// Check if install.sh exists in the detected repository root.
    var canInstallFromRepo: Bool {
        guard let root = repositoryRoot else { return false }
        return FileManager.default.fileExists(atPath: root.appendingPathComponent(AppConstants.Paths.installScript).path)
    }

    /// Run install.sh to install ulk commands globally (uses direct exec to avoid shell injection).
    @discardableResult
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
