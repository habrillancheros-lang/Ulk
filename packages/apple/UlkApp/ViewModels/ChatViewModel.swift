import Foundation
import Combine

/// ViewModel for the chat interface — manages messages and Claude Code interaction.
@MainActor
final class ChatViewModel: ObservableObject {

    @Published var messages: [ChatMessage] = []
    @Published var inputText: String = ""
    @Published var isProcessing: Bool = false
    @Published var workingDirectory: URL

    private let claudeService: ClaudeCodeService

    init(claudeService: ClaudeCodeService) {
        self.claudeService = claudeService
        self.workingDirectory = URL(fileURLWithPath: FileManager.default.currentDirectoryPath)

        // Welcome message
        messages.append(
            ChatMessage(
                role: .system,
                content: "Welcome to Ulk. Select an agent from the sidebar or type a message to start."
            )
        )
    }

    // MARK: - Actions

    /// Send the current input text as a user message.
    func send() {
        let text = inputText.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !text.isEmpty, !isProcessing else { return }

        inputText = ""
        let userMessage = ChatMessage(role: .user, content: text)
        messages.append(userMessage)

        Task {
            await processMessage(text)
        }
    }

    /// Invoke an agent and add its invocation to the chat.
    func invokeAgent(_ agent: Agent) {
        guard !isProcessing else { return }

        let systemMsg = ChatMessage(
            role: .system,
            content: "Invoking \(agent.displayName)..."
        )
        messages.append(systemMsg)

        Task {
            await processMessage(agent.slashCommand)
        }
    }

    /// Execute a quick command.
    func executeCommand(_ command: QuickCommand) {
        guard !isProcessing else { return }

        let userMessage = ChatMessage(role: .user, content: command.command)
        messages.append(userMessage)

        Task {
            await processMessage(command.command)
        }
    }

    /// Cancel the current operation.
    func cancel() {
        claudeService.cancelCurrentProcess()
        isProcessing = false

        if let last = messages.last, last.isStreaming {
            messages[messages.count - 1].isStreaming = false
        }

        messages.append(ChatMessage.system("Operation cancelled."))
    }

    /// Clear the chat history.
    func clearChat() {
        messages = [
            ChatMessage(
                role: .system,
                content: "Chat cleared. Ready for new conversation."
            )
        ]
    }

    // MARK: - Private

    private func processMessage(_ text: String) async {
        isProcessing = true

        // Add a streaming placeholder
        let placeholderIndex = messages.count
        messages.append(ChatMessage.thinking())

        var accumulated = ""

        let exitCode = await claudeService.sendMessage(
            text,
            workingDirectory: workingDirectory
        ) { [weak self] chunk in
            Task { @MainActor in
                guard let self else { return }
                accumulated += chunk
                if placeholderIndex < self.messages.count {
                    self.messages[placeholderIndex] = ChatMessage(
                        role: .assistant,
                        content: accumulated,
                        isStreaming: true
                    )
                }
            }
        }

        // Finalize the message
        if placeholderIndex < messages.count {
            messages[placeholderIndex] = ChatMessage(
                role: .assistant,
                content: accumulated.isEmpty ? "(No response)" : accumulated,
                isStreaming: false
            )
        }

        if exitCode != 0 && exitCode != -1 {
            messages.append(
                ChatMessage.system("Process exited with code \(exitCode)")
            )
        }

        isProcessing = false
    }
}
