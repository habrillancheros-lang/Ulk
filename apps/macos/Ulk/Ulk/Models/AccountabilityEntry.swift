import Foundation

/// One mutation logged by the ulk accountability hook (PostToolUse).
/// Persisted as JSON Lines in `<project>/.ulk-reports/accountability.jsonl`.
/// Spec: `framework/accountability/protocol.md`.
///
/// The schema is intentionally permissive — older entries may lack newer
/// fields and we keep them readable by treating optionals as missing.
struct AccountabilityEntry: Codable, Equatable, Identifiable {
    let timestamp: String         // ISO-8601, kept as String for direct display
    let agent: String?            // session_id or agent name (may be unknown for direct user actions)
    let tool: String              // "Edit" | "Write" | "MultiEdit" | "NotebookEdit" | "Bash"
    let filePath: String?         // present for Edit/Write/MultiEdit/NotebookEdit
    let command: String?          // present for Bash
    let project: String?
    let outcome: String?          // "success" | "failure" | nil for legacy entries

    var id: String { "\(timestamp)|\(tool)|\(filePath ?? command ?? "")" }

    enum CodingKeys: String, CodingKey {
        case timestamp = "ts"
        case agent
        case tool
        case filePath = "file"
        case command = "cmd"
        case project
        case outcome
    }

    var date: Date? {
        let f = ISO8601DateFormatter()
        f.formatOptions = [.withInternetDateTime, .withFractionalSeconds]
        return f.date(from: timestamp) ?? ISO8601DateFormatter().date(from: timestamp)
    }

    var subject: String {
        filePath ?? command ?? "—"
    }
}

enum AccountabilityReader {
    /// Reads up to `limit` most-recent entries from the JSONL log.
    /// Returns an empty list if the file doesn't exist (audit trail not enabled).
    static func read(at path: String, limit: Int = 200) -> [AccountabilityEntry] {
        guard let data = try? String(contentsOfFile: path, encoding: .utf8) else {
            return []
        }
        let lines = data.split(whereSeparator: \.isNewline).suffix(limit).reversed()
        let decoder = JSONDecoder()
        var entries: [AccountabilityEntry] = []
        entries.reserveCapacity(lines.count)
        for line in lines {
            let trimmed = line.trimmingCharacters(in: .whitespaces)
            guard !trimmed.isEmpty,
                  let bytes = trimmed.data(using: .utf8),
                  let entry = try? decoder.decode(AccountabilityEntry.self, from: bytes)
            else { continue }
            entries.append(entry)
        }
        return entries
    }

    /// Default project-relative path for the accountability log.
    static func defaultPath(projectDir: String) -> String {
        "\(projectDir)/.ulk-reports/accountability.jsonl"
    }
}
