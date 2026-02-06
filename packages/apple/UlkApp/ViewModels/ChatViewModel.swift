import Foundation

@MainActor
final class ChatViewModel: ObservableObject {

    @Published var messages: [ChatMessage] = []
    @Published var inputText: String = ""
    @Published var isProcessing: Bool = false
    @Published var workingDirectory: URL
    @Published var conversationTitle: String = AppConstants.Chat.newChatTitle

    private let claudeService: ClaudeCodeService

    init(claudeService: ClaudeCodeService) {
        self.claudeService = claudeService

        let saved = UserDefaults.standard.string(forKey: AppConstants.SettingsKey.workingDirectory) ?? ""
        if !saved.isEmpty, FileManager.default.fileExists(atPath: saved) {
            self.workingDirectory = URL(fileURLWithPath: saved)
        } else {
            self.workingDirectory = URL(fileURLWithPath: FileManager.default.currentDirectoryPath)
        }

        messages.append(.system(AppConstants.Chat.welcomeMessage))
    }

    // MARK: - Actions

    func send() {
        let text = inputText.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !text.isEmpty, !isProcessing else { return }
        inputText = ""
        if conversationTitle == AppConstants.Chat.newChatTitle {
            conversationTitle = String(text.prefix(AppConstants.Chat.titleMaxLength))
        }
        submitMessage(text, announce: ChatMessage(role: .user, content: text))
    }

    func invokeAgent(_ agent: Agent) {
        guard !isProcessing else { return }
        conversationTitle = agent.displayName
        submitMessage(agent.slashCommand, announce: .system(AppConstants.Chat.invoking(agent.displayName)))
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
        messages.append(.system(AppConstants.Chat.operationCancelled))
    }

    func clearChat() {
        messages = [.system(AppConstants.Chat.chatCleared)]
    }

    func newChat() {
        if isProcessing { cancel() }
        messages = [.system(AppConstants.Chat.welcomeMessage)]
        inputText = ""
        conversationTitle = AppConstants.Chat.newChatTitle
        isProcessing = false
    }

    func changeWorkingDirectory(_ url: URL) {
        workingDirectory = url
        messages.append(.system(AppConstants.Chat.directoryChanged(url.lastPathComponent)))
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

        var chunks: [String] = []

        let exitCode = await claudeService.sendMessage(
            text,
            workingDirectory: workingDirectory
        ) { [weak self] chunk in
            Task { @MainActor in
                guard let self else { return }
                chunks.append(chunk)
                let accumulated = chunks.joined()
                if placeholderIndex < self.messages.count {
                    self.messages[placeholderIndex] = ChatMessage(
                        role: .assistant, content: accumulated, isStreaming: true
                    )
                }
            }
        }

        let finalContent = chunks.joined()
        if placeholderIndex < messages.count {
            messages[placeholderIndex] = ChatMessage(
                role: .assistant,
                content: finalContent.isEmpty ? AppConstants.Chat.noResponse : finalContent
            )
        }

        if exitCode != 0 && exitCode != AppConstants.Process.processFailedExitCode {
            messages.append(.system(AppConstants.Chat.exitCode(exitCode)))
        }

        isProcessing = false
    }
}
