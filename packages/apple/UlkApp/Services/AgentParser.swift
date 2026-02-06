import Foundation

struct AgentParser {

    // MARK: - Multi-source loader

    /// Loads agents from all available sources, deduplicating by id.
    /// Priority: repository > installed > custom commands > bundled.
    static func loadAllAgents(repositoryRoot: URL?) -> [Agent] {
        var agentsByID: [String: Agent] = [:]

        // 1. Repository agents (highest priority — source of truth)
        if let root = repositoryRoot {
            for agent in loadFromRepository(root) {
                agentsByID[agent.id] = agent
            }
            // Also load from commands/vps/ if present
            for agent in loadFromCommandsVPS(root) {
                if agentsByID[agent.id] == nil {
                    agentsByID[agent.id] = agent
                }
            }
        }

        // 2. Installed commands (~/.claude/commands/ulk/)
        let home = FileManager.default.homeDirectoryForCurrentUser
        let installedPath = home.appendingPathComponent(".claude/commands/ulk")
        if FileManager.default.fileExists(atPath: installedPath.path) {
            for agent in loadFromInstalledCommands(installedPath) {
                if agentsByID[agent.id] == nil {
                    agentsByID[agent.id] = agent
                }
            }
        }

        // 3. Other custom commands in ~/.claude/commands/ (non-ulk)
        let commandsRoot = home.appendingPathComponent(".claude/commands")
        if FileManager.default.fileExists(atPath: commandsRoot.path) {
            for agent in loadCustomCommands(from: commandsRoot) {
                if agentsByID[agent.id] == nil {
                    agentsByID[agent.id] = agent
                }
            }
        }

        return sortAgents(Array(agentsByID.values))
    }

    // MARK: - Repository loading (agents/)

    static func loadFromRepository(_ repositoryRoot: URL) -> [Agent] {
        let agentsDir = repositoryRoot.appendingPathComponent("agents")
        let subdirs: [(String, AgentCategory)] = [
            ("10-analyze", .analyzer),
            ("11-deploy", .deploy),
            ("12-test", .test),
        ]

        var agents = parseDirectory(agentsDir, category: nil, source: .repository)
        for (name, category) in subdirs {
            agents += parseDirectory(agentsDir.appendingPathComponent(name), category: category, source: .repository)
        }

        return agents
    }

    /// Loads VPS agents from commands/vps/ (these exist only in commands/, not in agents/)
    static func loadFromCommandsVPS(_ repositoryRoot: URL) -> [Agent] {
        let vpsDir = repositoryRoot.appendingPathComponent("commands/vps")
        return parseDirectory(vpsDir, category: .vps, source: .repository)
    }

    // MARK: - Installed commands (~/.claude/commands/ulk/)

    static func loadFromInstalledCommands(_ ulkDir: URL) -> [Agent] {
        let categoryMap: [(String, AgentCategory?)] = [
            ("agents", nil),
            ("analyze", .analyzer),
            ("deploy", .deploy),
            ("test", .test),
            ("vps", .vps),
        ]

        var agents: [Agent] = []
        for (subdir, category) in categoryMap {
            let dir = ulkDir.appendingPathComponent(subdir)
            agents += parseDirectory(dir, category: category, source: .installed)
        }
        // Also check root level (update.md, etc.)
        agents += parseDirectory(ulkDir, category: nil, source: .installed)

        return agents
    }

    // MARK: - Other custom commands (~/.claude/commands/ excluding ulk/)

    static func loadCustomCommands(from commandsRoot: URL) -> [Agent] {
        guard let entries = try? FileManager.default.contentsOfDirectory(
            at: commandsRoot, includingPropertiesForKeys: [.isDirectoryKey], options: [.skipsHiddenFiles]
        ) else { return [] }

        var agents: [Agent] = []
        for entry in entries {
            // Skip the ulk directory (already loaded separately)
            if entry.lastPathComponent == "ulk" { continue }

            var isDir: ObjCBool = false
            if FileManager.default.fileExists(atPath: entry.path, isDirectory: &isDir) {
                if isDir.boolValue {
                    // Directory of custom commands (e.g. ~/.claude/commands/my-tools/)
                    agents += parseDirectory(entry, category: .specialist, source: .custom)
                } else if entry.pathExtension == "md" {
                    // Standalone .md file at root level
                    if let agent = parseAgentFile(entry, forcedCategory: .specialist, source: .custom) {
                        agents.append(agent)
                    }
                }
            }
        }

        return agents
    }

    // MARK: - Legacy single-source loader (kept for backward compatibility / tests)

    static func loadAgents(from repositoryRoot: URL) -> [Agent] {
        loadAllAgents(repositoryRoot: repositoryRoot)
    }

    // MARK: - File parsing

    static func parseAgentFile(_ url: URL, forcedCategory: AgentCategory? = nil, source: Agent.Source = .repository) -> Agent? {
        // Resolve symlinks to read the actual file content
        let resolvedURL = url.resolvingSymlinksInPath()
        guard let content = try? String(contentsOf: resolvedURL, encoding: .utf8),
              let frontmatter = extractFrontmatter(from: content) else {
            return nil
        }

        let name = extractField("name", from: frontmatter) ?? url.deletingPathExtension().lastPathComponent
        let description = extractField("description", from: frontmatter) ?? ""
        let model = AgentModel(rawValue: extractField("model", from: frontmatter) ?? "sonnet") ?? .sonnet
        let category = forcedCategory ?? categorize(filename: url.lastPathComponent, name: name)

        // Skip README, CLAUDE.md, and non-agent files
        let lower = name.lowercased()
        if lower == "readme" || lower == "claude" || lower == "_shared" { return nil }

        let displayName = name
            .replacingOccurrences(of: "-", with: " ")
            .split(separator: " ")
            .map { $0.prefix(1).uppercased() + $0.dropFirst() }
            .joined(separator: " ")

        return Agent(id: name, displayName: displayName, description: description, model: model, category: category, source: source)
    }

    // MARK: - Private

    private static func parseDirectory(_ dir: URL, category: AgentCategory?, source: Agent.Source) -> [Agent] {
        guard let files = try? FileManager.default.contentsOfDirectory(
            at: dir, includingPropertiesForKeys: nil, options: [.skipsHiddenFiles]
        ) else { return [] }

        return files
            .filter { $0.pathExtension == "md" }
            .compactMap { parseAgentFile($0, forcedCategory: category, source: source) }
    }

    static func extractFrontmatter(from content: String) -> String? {
        let lines = content.components(separatedBy: "\n")
        guard lines.first?.trimmingCharacters(in: .whitespaces) == "---" else { return nil }

        var result: [String] = []
        for line in lines.dropFirst() {
            if line.trimmingCharacters(in: .whitespaces) == "---" { break }
            result.append(line)
        }
        return result.isEmpty ? nil : result.joined(separator: "\n")
    }

    static func extractField(_ key: String, from yaml: String) -> String? {
        for line in yaml.components(separatedBy: "\n") {
            let trimmed = line.trimmingCharacters(in: .whitespaces)
            if trimmed.hasPrefix("\(key):") {
                let value = trimmed
                    .dropFirst(key.count + 1)
                    .trimmingCharacters(in: .whitespaces)
                    .trimmingCharacters(in: CharacterSet(charactersIn: "\"'"))
                return value.isEmpty ? nil : value
            }
        }
        return nil
    }

    private static func categorize(filename: String, name: String) -> AgentCategory {
        if name == "bruce" || name == "godspeed" { return .entryPoint }
        if name.hasSuffix("-vps") { return .vps }
        if name.hasPrefix("deploy-") { return .deploy }
        if name.hasPrefix("test-") { return .test }
        if name.hasPrefix("analyze-") { return .analyzer }
        let prefix = filename.prefix(while: { $0.isNumber })
        if let num = Int(prefix) {
            switch num {
            case 0...4, 9: return .workflow
            case 5...8, 16, 32, 35, 39: return .auditor
            default: return .specialist
            }
        }
        return .specialist
    }

    private static func sortAgents(_ agents: [Agent]) -> [Agent] {
        let order = AgentCategory.allCases
        return agents.sorted { a, b in
            let ai = order.firstIndex(of: a.category) ?? 0
            let bi = order.firstIndex(of: b.category) ?? 0
            if ai != bi { return ai < bi }
            return a.displayName.localizedCaseInsensitiveCompare(b.displayName) == .orderedAscending
        }
    }
}
