import Foundation

struct AgentParser {

    static func loadAgents(from repositoryRoot: URL) -> [Agent] {
        let agentsDir = repositoryRoot.appendingPathComponent("agents")
        let subdirs: [(String, AgentCategory)] = [
            ("10-analyze", .analyzer),
            ("11-deploy", .deploy),
            ("12-test", .test),
        ]

        var agents = parseDirectory(agentsDir, category: nil)
        for (name, category) in subdirs {
            agents += parseDirectory(agentsDir.appendingPathComponent(name), category: category)
        }

        let order = AgentCategory.allCases
        return agents.sorted { a, b in
            let ai = order.firstIndex(of: a.category) ?? 0
            let bi = order.firstIndex(of: b.category) ?? 0
            if ai != bi { return ai < bi }
            return a.displayName.localizedCaseInsensitiveCompare(b.displayName) == .orderedAscending
        }
    }

    static func parseAgentFile(_ url: URL, forcedCategory: AgentCategory? = nil) -> Agent? {
        guard let content = try? String(contentsOf: url, encoding: .utf8),
              let frontmatter = extractFrontmatter(from: content) else {
            return nil
        }

        let name = extractField("name", from: frontmatter) ?? url.deletingPathExtension().lastPathComponent
        let description = extractField("description", from: frontmatter) ?? ""
        let model = AgentModel(rawValue: extractField("model", from: frontmatter) ?? "sonnet") ?? .sonnet
        let category = forcedCategory ?? categorize(filename: url.lastPathComponent, name: name)

        let displayName = name
            .replacingOccurrences(of: "-", with: " ")
            .split(separator: " ")
            .map { $0.prefix(1).uppercased() + $0.dropFirst() }
            .joined(separator: " ")

        return Agent(id: name, displayName: displayName, description: description, model: model, category: category)
    }

    // MARK: - Private

    private static func parseDirectory(_ dir: URL, category: AgentCategory?) -> [Agent] {
        guard let files = try? FileManager.default.contentsOfDirectory(
            at: dir, includingPropertiesForKeys: nil, options: [.skipsHiddenFiles]
        ) else { return [] }

        return files
            .filter { $0.pathExtension == "md" }
            .compactMap { parseAgentFile($0, forcedCategory: category) }
    }

    private static func extractFrontmatter(from content: String) -> String? {
        let lines = content.components(separatedBy: "\n")
        guard lines.first?.trimmingCharacters(in: .whitespaces) == "---" else { return nil }

        var result: [String] = []
        for line in lines.dropFirst() {
            if line.trimmingCharacters(in: .whitespaces) == "---" { break }
            result.append(line)
        }
        return result.isEmpty ? nil : result.joined(separator: "\n")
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
        if name == "bruce" || name == "godspeed" { return .entryPoint }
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
}
