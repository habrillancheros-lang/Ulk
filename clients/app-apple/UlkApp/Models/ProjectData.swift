import Foundation

// MARK: - Todo Item

struct TodoItem: Identifiable, Codable, Hashable {
    let id: String
    let title: String
    var description: String?
    let priority: Priority
    var status: Status
    var tags: [String]?
    var assignee: String?
    var parentId: String?

    enum Priority: String, Codable, CaseIterable {
        case critical, high, medium, low

        var label: String { rawValue.capitalized }

        var color: String {
            switch self {
            case .critical: return "red"
            case .high: return "orange"
            case .medium: return "yellow"
            case .low: return "green"
            }
        }
    }

    enum Status: String, Codable, CaseIterable {
        case pending, in_progress, done, blocked

        var label: String {
            switch self {
            case .pending: return "Pending"
            case .in_progress: return "In Progress"
            case .done: return "Done"
            case .blocked: return "Blocked"
            }
        }

        var iconName: String {
            switch self {
            case .pending: return "circle"
            case .in_progress: return "arrow.triangle.2.circlepath"
            case .done: return "checkmark.circle.fill"
            case .blocked: return "exclamationmark.octagon.fill"
            }
        }
    }
}

// MARK: - Todo File

struct TodoFile: Codable {
    let path: String
    let project: String
    let todos: [TodoItem]
    var metadata: Metadata?

    struct Metadata: Codable {
        var title: String?
        var description: String?
        var lastUpdated: String?
    }
}

// MARK: - Project Data

struct ProjectData: Identifiable, Codable {
    let id: String
    let name: String
    var description: String?
    let health: Health
    var stats: Stats

    enum Health: String, Codable {
        case healthy, warning, critical, unknown
    }

    struct Stats: Codable {
        let totalTodos: Int
        let completedTodos: Int
        let blockedTodos: Int
        let criticalTodos: Int
        let progress: Int
    }
}
