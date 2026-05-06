import Foundation

/// Loads ulk registries from disk so the app reflects the framework
/// without duplicating data. Sources:
/// - framework/tools/cli-registry.json
/// - framework/agents/registry.json
/// - framework/community-skills/*/SKILL.md  (scanned, not parsed deep)
struct RegistryLoader {
    static let shared = RegistryLoader()

    /// Best-effort guess of where the ulk repo lives.
    /// Order: $ULK_REPO_PATH → ~/.ulk/repo → walk up from Bundle resourceURL.
    func locateRepoRoot() -> URL? {
        if let env = ProcessInfo.processInfo.environment["ULK_REPO_PATH"] {
            return URL(fileURLWithPath: env)
        }
        let userRepo = NSString(string: "~/.ulk/repo").expandingTildeInPath
        if FileManager.default.fileExists(atPath: "\(userRepo)/framework") {
            return URL(fileURLWithPath: userRepo)
        }
        return nil
    }

    func loadCLIRegistry() -> [CLIRegistryEntry] {
        guard let root = locateRepoRoot() else { return CLIRegistryEntry.fallback }
        let path = root.appendingPathComponent("framework/tools/cli-registry.json")
        guard let data = try? Data(contentsOf: path) else { return CLIRegistryEntry.fallback }
        let decoder = JSONDecoder()
        if let entries = try? decoder.decode(CLIRegistryFile.self, from: data) {
            return entries.tools.map { (name, t) in
                CLIRegistryEntry(name: name,
                                 priority: t.priority,
                                 install: t.install,
                                 verify: t.verify,
                                 source: t.source)
            }.sorted { $0.name < $1.name }
        }
        return CLIRegistryEntry.fallback
    }

    func loadAgentRegistry() -> [AgentRegistryEntry] {
        guard let root = locateRepoRoot() else { return [] }
        let path = root.appendingPathComponent("framework/agents/registry.json")
        guard let data = try? Data(contentsOf: path),
              let file = try? JSONDecoder().decode(AgentRegistryFile.self, from: data) else {
            return []
        }
        return file.agents.sorted { $0.id < $1.id }
    }

    func loadCommunitySkills() -> [CommunitySkill] {
        guard let root = locateRepoRoot() else { return [] }
        let dir = root.appendingPathComponent("framework/community-skills")
        guard let entries = try? FileManager.default.contentsOfDirectory(at: dir,
                                                                          includingPropertiesForKeys: nil) else {
            return []
        }
        return entries
            .filter { $0.hasDirectoryPath }
            .map { CommunitySkill(name: $0.lastPathComponent, path: $0.path) }
            .sorted { $0.name < $1.name }
    }
}

// MARK: - Wire types

private struct CLIRegistryFile: Decodable {
    let tools: [String: Tool]

    struct Tool: Decodable {
        let priority: String
        let install: [String: String]?
        let verify: String?
        let source: String?
    }

    init(from decoder: Decoder) throws {
        let container = try decoder.singleValueContainer()
        self.tools = try container.decode([String: Tool].self)
    }
}

struct CLIRegistryEntry: Identifiable, Hashable {
    var id: String { name }
    let name: String
    let priority: String
    let install: [String: String]?
    let verify: String?
    let source: String?

    static let fallback: [CLIRegistryEntry] = [
        .init(name: "rtk", priority: "required", install: nil, verify: "rtk --version", source: nil),
        .init(name: "notesmd-cli", priority: "required", install: nil, verify: "notesmd-cli --version", source: nil),
        .init(name: "defuddle", priority: "required", install: nil, verify: "defuddle --version", source: nil),
        .init(name: "pandoc", priority: "required", install: nil, verify: "pandoc --version", source: nil),
        .init(name: "shot-scraper", priority: "required", install: nil, verify: "shot-scraper --version", source: nil),
        .init(name: "gh", priority: "recommended", install: nil, verify: "gh --version", source: nil),
        .init(name: "vercel", priority: "recommended", install: nil, verify: "vercel --version", source: nil),
        .init(name: "neonctl", priority: "optional", install: nil, verify: "neonctl --version", source: nil),
    ]
}

private struct AgentRegistryFile: Decodable {
    let agents: [AgentRegistryEntry]
}

struct AgentRegistryEntry: Decodable, Identifiable, Hashable {
    let id: String
    let name: String?
    let phase: String?
    let folder: String?
}

struct CommunitySkill: Identifiable, Hashable {
    var id: String { name }
    let name: String
    let path: String
}
