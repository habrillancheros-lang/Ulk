import Foundation

/// A single message in the chat interface.
struct ChatMessage: Identifiable, Equatable {
    let id: UUID
    let role: Role
    let content: String
    let timestamp: Date
    var isStreaming: Bool

    enum Role: String {
        case user
        case assistant
        case system
    }

    init(
        id: UUID = UUID(),
        role: Role,
        content: String,
        timestamp: Date = Date(),
        isStreaming: Bool = false
    ) {
        self.id = id
        self.role = role
        self.content = content
        self.timestamp = timestamp
        self.isStreaming = isStreaming
    }
}

// MARK: - Convenience

extension ChatMessage {
    /// Placeholder message shown while Claude is thinking.
    static func thinking() -> ChatMessage {
        ChatMessage(role: .assistant, content: "", isStreaming: true)
    }

    /// System message for session events.
    static func system(_ text: String) -> ChatMessage {
        ChatMessage(role: .system, content: text)
    }
}
