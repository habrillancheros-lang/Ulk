import Foundation

struct ChatMessage: Identifiable, Equatable, Codable {
    let id: UUID
    let role: Role
    let content: String
    let timestamp: Date
    var isStreaming: Bool

    enum Role: String, Codable { case user, assistant, system }

    init(role: Role, content: String, isStreaming: Bool = false) {
        self.id = UUID()
        self.role = role
        self.content = content
        self.timestamp = Date()
        self.isStreaming = isStreaming
    }

    static func thinking() -> ChatMessage {
        ChatMessage(role: .assistant, content: "", isStreaming: true)
    }

    static func system(_ text: String) -> ChatMessage {
        ChatMessage(role: .system, content: text)
    }
}

// MARK: - Chat Session (for persistence)

struct ChatSession: Identifiable, Codable {
    let id: UUID
    var title: String
    var messages: [ChatMessage]
    let workingDirectory: String
    let createdAt: Date
    var updatedAt: Date

    init(title: String, messages: [ChatMessage], workingDirectory: URL) {
        self.id = UUID()
        self.title = title
        self.messages = messages
        self.workingDirectory = workingDirectory.path
        self.createdAt = Date()
        self.updatedAt = Date()
    }

    init(id: UUID, title: String, messages: [ChatMessage], workingDirectory: URL, updatedAt: Date) {
        self.id = id
        self.title = title
        self.messages = messages
        self.workingDirectory = workingDirectory.path
        self.createdAt = Date()
        self.updatedAt = updatedAt
    }
}
