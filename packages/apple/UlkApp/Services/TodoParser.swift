import Foundation

enum TodoParser {

    /// Parse a `docs/todo.md` file into a `TodoFile`.
    static func parse(fileAt url: URL, project: String) -> TodoFile? {
        guard let content = try? String(contentsOf: url, encoding: .utf8) else { return nil }

        let lines = content.components(separatedBy: .newlines)
        var todos: [TodoItem] = []
        var title: String?
        var description: String?
        var index = 0

        for line in lines {
            let trimmed = line.trimmingCharacters(in: .whitespaces)

            // Extract title from first H1
            if title == nil, trimmed.hasPrefix("# ") {
                title = String(trimmed.dropFirst(2))
                continue
            }

            // Extract description from first paragraph after title
            if title != nil, description == nil, !trimmed.isEmpty, !trimmed.hasPrefix("#"), !trimmed.hasPrefix("-") {
                description = trimmed
                continue
            }

            // Parse todo lines: - [ ] / - [x] / - [!]
            if let todo = parseTodoLine(trimmed, index: &index) {
                todos.append(todo)
            }
        }

        let metadata = TodoFile.Metadata(
            title: title,
            description: description,
            lastUpdated: nil
        )

        return TodoFile(
            path: "docs/todo.md",
            project: project,
            todos: todos,
            metadata: metadata
        )
    }

    // MARK: - Private

    private static func parseTodoLine(_ line: String, index: inout Int) -> TodoItem? {
        let status: TodoItem.Status
        var rest: String

        if line.hasPrefix("- [ ]") {
            status = .pending
            rest = String(line.dropFirst(5))
        } else if line.hasPrefix("- [x]") || line.hasPrefix("- [X]") {
            status = .done
            rest = String(line.dropFirst(5))
        } else if line.hasPrefix("- [!]") {
            status = .blocked
            rest = String(line.dropFirst(5))
        } else if line.hasPrefix("- [~]") {
            status = .in_progress
            rest = String(line.dropFirst(5))
        } else {
            return nil
        }

        rest = rest.trimmingCharacters(in: .whitespaces)
        let priority = extractPriority(from: &rest)
        let tags = extractTags(from: &rest)
        let assignee = extractAssignee(from: &rest)

        index += 1
        return TodoItem(
            id: "todo-\(index)",
            title: rest.trimmingCharacters(in: .whitespaces),
            description: nil,
            priority: priority,
            status: status,
            tags: tags.isEmpty ? nil : tags,
            assignee: assignee,
            parentId: nil
        )
    }

    private static func extractPriority(from text: inout String) -> TodoItem.Priority {
        let patterns: [(String, TodoItem.Priority)] = [
            ("[P0]", .critical), ("[P1]", .high), ("[P2]", .medium), ("[P3]", .low),
        ]
        for (pattern, priority) in patterns {
            if text.contains(pattern) {
                text = text.replacingOccurrences(of: pattern, with: "")
                return priority
            }
        }
        return .medium
    }

    private static func extractTags(from text: inout String) -> [String] {
        var tags: [String] = []
        while let hashRange = text.range(of: #"#\w+"#, options: .regularExpression) {
            let tag = String(text[hashRange].dropFirst())
            tags.append(tag)
            text.removeSubrange(hashRange)
        }
        return tags
    }

    private static func extractAssignee(from text: inout String) -> String? {
        guard let atRange = text.range(of: #"@\w+"#, options: .regularExpression) else { return nil }
        let assignee = String(text[atRange].dropFirst())
        text.removeSubrange(atRange)
        return assignee
    }
}
