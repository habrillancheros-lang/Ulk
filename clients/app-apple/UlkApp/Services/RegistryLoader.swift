import Foundation

/// Loads repository agents from the pre-generated agents/registry.json.
///
/// This is the primary source for all agents defined in the ulk repository.
/// It replaces directory scanning + Markdown frontmatter parsing for repo agents.
/// Falls back gracefully to an empty array when registry.json is absent.
enum RegistryLoader {

    // MARK: - Decodable schema

    private struct Registry: Decodable {
        let agents: [RegistryAgent]
    }

    private struct RegistryAgent: Decodable {
        let name: String
        let category: String
        let model: String
        let description: String
    }

    // MARK: - Public

    static func load(from repositoryRoot: URL) -> [Agent] {
        let url = repositoryRoot.appendingPathComponent(AppConstants.Paths.registryJSON)
        guard let data = try? Data(contentsOf: url),
              let registry = try? JSONDecoder().decode(Registry.self, from: data) else {
            return []
        }
        return registry.agents.map(agent(from:))
    }

    // MARK: - Private

    private static func agent(from entry: RegistryAgent) -> Agent {
        let displayName = entry.name
            .split(separator: "-")
            .map { $0.prefix(1).uppercased() + $0.dropFirst() }
            .joined(separator: " ")

        return Agent(
            id: entry.name,
            displayName: displayName,
            description: entry.description,
            model: AgentModel(rawValue: entry.model) ?? .sonnet,
            category: AgentCategory.fromRegistry(entry.category),
            source: .repository
        )
    }
}
