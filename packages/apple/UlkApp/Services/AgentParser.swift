import Foundation

/// Parses agent markdown files from the agents/ directory to extract metadata.
struct AgentParser {

    /// Parse all agents from a root repository path.
    static func loadAgents(from repositoryRoot: URL) -> [Agent] {
        let agentsDir = repositoryRoot.appendingPathComponent("agents")
        var agents: [Agent] = []

        // Main agents (NN-name.md)
        agents += parseDirectory(agentsDir, category: nil)

        // Stack analyzers (10-analyze/)
        let analyzeDir = agentsDir.appendingPathComponent("10-analyze")
        agents += parseDirectory(analyzeDir, category: .analyzer)

        // Deploy agents (11-deploy/)
        let deployDir = agentsDir.appendingPathComponent("11-deploy")
        agents += parseDirectory(deployDir, category: .deploy)

        // Test agents (12-test/)
        let testDir = agentsDir.appendingPathComponent("12-test")
        agents += parseDirectory(testDir, category: .test)

        return agents.sorted { a, b in
            if a.category.sortOrder != b.category.sortOrder {
                return a.category.sortOrder < b.category.sortOrder
            }
            return a.displayName.localizedCaseInsensitiveCompare(b.displayName) == .orderedAscending
        }
    }

    // MARK: - Private

    private static func parseDirectory(_ dir: URL, category: AgentCategory?) -> [Agent] {
        guard let files = try? FileManager.default.contentsOfDirectory(
            at: dir,
            includingPropertiesForKeys: nil,
            options: [.skipsHiddenFiles]
        ) else {
            return []
        }

        return files
            .filter { $0.pathExtension == "md" }
            .compactMap { parseAgentFile($0, forcedCategory: category) }
    }

    /// Parse a single agent markdown file, extracting YAML frontmatter.
    static func parseAgentFile(_ url: URL, forcedCategory: AgentCategory? = nil) -> Agent? {
        guard let content = try? String(contentsOf: url, encoding: .utf8) else {
            return nil
        }

        // Extract YAML frontmatter between --- delimiters
        guard let frontmatter = extractFrontmatter(from: content) else {
            return nil
        }

        let name = extractField("name", from: frontmatter) ?? url.deletingPathExtension().lastPathComponent
        let description = extractField("description", from: frontmatter) ?? ""
        let modelStr = extractField("model", from: frontmatter) ?? "sonnet"
        let model = AgentModel(rawValue: modelStr) ?? .sonnet

        // Determine category from file naming convention if not forced
        let category = forcedCategory ?? categorize(filename: url.lastPathComponent, name: name)

        let displayName = name
            .replacingOccurrences(of: "-", with: " ")
            .split(separator: " ")
            .map { $0.prefix(1).uppercased() + $0.dropFirst() }
            .joined(separator: " ")

        return Agent(
            id: name,
            name: name,
            displayName: displayName,
            description: description,
            model: model,
            category: category,
            filePath: url.path,
            commandSlug: name
        )
    }

    private static func extractFrontmatter(from content: String) -> String? {
        let lines = content.components(separatedBy: "\n")
        guard lines.first?.trimmingCharacters(in: .whitespaces) == "---" else {
            return nil
        }

        var frontmatterLines: [String] = []
        for line in lines.dropFirst() {
            if line.trimmingCharacters(in: .whitespaces) == "---" {
                break
            }
            frontmatterLines.append(line)
        }

        return frontmatterLines.isEmpty ? nil : frontmatterLines.joined(separator: "\n")
    }

    private static func extractField(_ key: String, from yaml: String) -> String? {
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
        // Entry points
        if name == "bruce" || name == "godspeed" {
            return .entryPoint
        }

        // Extract numeric prefix
        let prefix = filename.prefix(while: { $0.isNumber })
        if let num = Int(prefix) {
            switch num {
            case 0...4, 9:
                return .workflow
            case 5...8:
                return .auditor
            default:
                return .specialist
            }
        }

        return .specialist
    }
}
