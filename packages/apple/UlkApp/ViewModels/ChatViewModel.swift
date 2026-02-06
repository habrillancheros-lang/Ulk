import Foundation

@MainActor
final class ChatViewModel: ObservableObject {

    @Published var messages: [ChatMessage] = []
    @Published var inputText: String = ""
    @Published var isProcessing: Bool = false
    @Published var workingDirectory: URL
    @Published var conversationTitle: String = "New Chat"

    private let claudeService: ClaudeCodeService

    init(claudeService: ClaudeCodeService) {
        self.claudeService = claudeService

        // Respect saved working directory from Settings
        let saved = UserDefaults.standard.string(forKey: "workingDirectory") ?? ""
        if !saved.isEmpty, FileManager.default.fileExists(atPath: saved) {
            self.workingDirectory = URL(fileURLWithPath: saved)
        } else {
            self.workingDirectory = URL(fileURLWithPath: FileManager.default.currentDirectoryPath)
        }

        messages.append(.system("Welcome to Ulk. Select an agent or type a message to get started."))
    }

    // MARK: - Actions

    func send() {
        let text = inputText.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !text.isEmpty, !isProcessing else { return }
        inputText = ""
        if conversationTitle == "New Chat" {
            conversationTitle = String(text.prefix(40))
        }
        submitMessage(text, announce: ChatMessage(role: .user, content: text))
    }

    func invokeAgent(_ agent: Agent) {
        guard !isProcessing else { return }
        conversationTitle = agent.displayName
        submitMessage(agent.slashCommand, announce: .system("Invoking \(agent.displayName)..."))
    }

    func executeQuickCommand(_ label: String, command: String) {
        guard !isProcessing else { return }
        submitMessage(command, announce: ChatMessage(role: .user, content: label))
    }

    func cancel() {
        claudeService.cancelCurrentProcess()
        isProcessing = false
        if let last = messages.last, last.isStreaming {
            messages[messages.count - 1].isStreaming = false
        }
        messages.append(.system("Operation cancelled."))
    }

    func clearChat() {
        messages = [.system("Chat cleared.")]
    }

    func newChat() {
        if isProcessing { cancel() }
        messages = [.system("Welcome to Ulk. Select an agent or type a message to get started.")]
        inputText = ""
        conversationTitle = "New Chat"
        isProcessing = false
    }

    func changeWorkingDirectory(_ url: URL) {
        workingDirectory = url
        messages.append(.system("Working directory changed to \(url.lastPathComponent)/"))
    }

    // MARK: - Private

    private func submitMessage(_ text: String, announce: ChatMessage) {
        messages.append(announce)
        Task { await processMessage(text) }
    }

    private func processMessage(_ text: String) async {
        isProcessing = true
        let placeholderIndex = messages.count
        messages.append(.thinking())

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
                        role: .assistant, content: accumulated, isStreaming: true
                    )
                }
            }
        }

        if placeholderIndex < messages.count {
            messages[placeholderIndex] = ChatMessage(
                role: .assistant,
                content: accumulated.isEmpty ? "(No response)" : accumulated
            )
        }

        if exitCode != 0 && exitCode != -1 {
            messages.append(.system("Process exited with code \(exitCode)"))
        }

        isProcessing = false
    }
}
