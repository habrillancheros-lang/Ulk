import Foundation

@MainActor
final class ChatViewModel: ObservableObject {

    @Published var messages: [ChatMessage] = []
    @Published var inputText: String = ""
    @Published var isProcessing: Bool = false
    @Published var workingDirectory: URL
    @Published var conversationTitle: String = AppConstants.Chat.newChatTitle
    @Published var savedSessions: [ChatSession] = []

    private var claudeService: ClaudeCodeService?
    private var currentSessionID: UUID?

    init() {
        let saved = UserDefaults.standard.string(forKey: AppConstants.SettingsKey.workingDirectory) ?? ""
        if !saved.isEmpty, FileManager.default.fileExists(atPath: saved) {
            self.workingDirectory = URL(fileURLWithPath: saved)
        } else {
            self.workingDirectory = URL(fileURLWithPath: FileManager.default.currentDirectoryPath)
        }

        messages.append(.system(AppConstants.Chat.welcomeMessage))
        savedSessions = ChatSessionStore.loadAll()
    }

    func setClaudeService(_ service: ClaudeCodeService) {
        self.claudeService = service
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
        claudeService?.cancelCurrentProcess()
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
        saveCurrentSession()
        currentSessionID = nil
        messages = [.system(AppConstants.Chat.welcomeMessage)]
        inputText = ""
        conversationTitle = AppConstants.Chat.newChatTitle
        isProcessing = false
    }

    func restoreSession(_ session: ChatSession) {
        saveCurrentSession()
        currentSessionID = session.id
        messages = session.messages
        conversationTitle = session.title
        if FileManager.default.fileExists(atPath: session.workingDirectory) {
            workingDirectory = URL(fileURLWithPath: session.workingDirectory)
        }
    }

    func deleteSession(_ id: UUID) {
        ChatSessionStore.delete(id)
        savedSessions = ChatSessionStore.loadAll()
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

        guard let claudeService else { return }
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
        saveCurrentSession()
    }

    // MARK: - Session Persistence

    private func saveCurrentSession() {
        // Don't save empty or welcome-only sessions
        let meaningful = messages.filter { $0.role != .system }
        guard !meaningful.isEmpty else { return }

        if let sessionID = currentSessionID {
            let session = ChatSession(id: sessionID, title: conversationTitle, messages: messages, workingDirectory: workingDirectory, updatedAt: Date())
            ChatSessionStore.save(session)
        } else {
            let session = ChatSession(title: conversationTitle, messages: messages, workingDirectory: workingDirectory)
            currentSessionID = session.id
            ChatSessionStore.save(session)
        }
        savedSessions = ChatSessionStore.loadAll()
    }
}

// MARK: - Chat Session Store

enum ChatSessionStore {
    private static var sessionsDirectory: URL {
        let appSupport = FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask).first!
        return appSupport.appendingPathComponent("Ulk/sessions", isDirectory: true)
    }

    static func loadAll() -> [ChatSession] {
        let dir = sessionsDirectory
        guard let files = try? FileManager.default.contentsOfDirectory(at: dir, includingPropertiesForKeys: nil) else {
            return []
        }
        let decoder = JSONDecoder()
        decoder.dateDecodingStrategy = .iso8601
        return files
            .filter { $0.pathExtension == "json" }
            .compactMap { try? decoder.decode(ChatSession.self, from: Data(contentsOf: $0)) }
            .sorted { $0.updatedAt > $1.updatedAt }
    }

    static func save(_ session: ChatSession) {
        let dir = sessionsDirectory
        try? FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
        let file = dir.appendingPathComponent("\(session.id.uuidString).json")
        let encoder = JSONEncoder()
        encoder.dateEncodingStrategy = .iso8601
        encoder.outputFormatting = .prettyPrinted
        if let data = try? encoder.encode(session) {
            try? data.write(to: file)
        }
    }

    static func delete(_ id: UUID) {
        let file = sessionsDirectory.appendingPathComponent("\(id.uuidString).json")
        try? FileManager.default.removeItem(at: file)
    }
}
