import SwiftUI

struct ContentView: View {
    @StateObject private var claudeService = ClaudeCodeService()
    @StateObject private var sidebarVM = SidebarViewModel()
    @State private var chatVM: ChatViewModel?
    @State private var contentMode: ContentMode = .chat
    @State private var detailAgent: Agent?

    @Environment(\.colorScheme) private var colorScheme

    enum ContentMode: String, CaseIterable {
        case chat = "Chat"
        case terminal = "Terminal"
    }

    var body: some View {
        let vm = resolvedChatVM

        NavigationSplitView {
            SidebarView(
                sidebarVM: sidebarVM,
                claudeService: claudeService,
                chatVM: vm,
                onOpenTerminal: { claudeService.openTerminal(at: vm.workingDirectory) },
                onShowAgentDetail: { agent in detailAgent = agent }
            )
        } detail: {
            VStack(spacing: 0) {
                modeSwitcher
                switch contentMode {
                case .chat: ChatView(viewModel: vm)
                case .terminal: TerminalView()
                }
            }
        }
        .navigationSplitViewStyle(.balanced)
        .frame(minWidth: 900, minHeight: 600)
        .onAppear { sidebarVM.loadAgents() }
        .sheet(item: $detailAgent) { agent in
            AgentDetailSheet(agent: agent) {
                vm.invokeAgent(agent)
            }
        }
        // Menu handlers
        .onReceive(NotificationCenter.default.publisher(for: .newChat)) { _ in
            vm.newChat()
        }
        .onReceive(NotificationCenter.default.publisher(for: .openProject)) { _ in
            pickProjectDirectory(vm: vm)
        }
        .onReceive(NotificationCenter.default.publisher(for: .clearChat)) { _ in
            vm.clearChat()
        }
        .onReceive(NotificationCenter.default.publisher(for: .cancelProcess)) { _ in
            if vm.isProcessing { vm.cancel() }
        }
        .onReceive(NotificationCenter.default.publisher(for: .showChat)) { _ in
            contentMode = .chat
        }
        .onReceive(NotificationCenter.default.publisher(for: .showTerminal)) { _ in
            contentMode = .terminal
        }
    }

    /// Lazily create ChatViewModel once, then reuse.
    private var resolvedChatVM: ChatViewModel {
        if let existing = chatVM { return existing }
        let vm = ChatViewModel(claudeService: claudeService)
        DispatchQueue.main.async { chatVM = vm }
        return vm
    }

    private var modeSwitcher: some View {
        HStack(spacing: 0) {
            ForEach(ContentMode.allCases, id: \.self) { mode in
                Button { contentMode = mode } label: {
                    HStack(spacing: 4) {
                        Image(systemName: mode == .chat ? "bubble.left.fill" : "terminal.fill")
                            .font(.caption2)
                        Text(mode.rawValue)
                            .font(.system(size: 11, weight: .medium))
                    }
                    .padding(.horizontal, 16)
                    .padding(.vertical, 6)
                    .background(contentMode == mode ? (colorScheme == .dark ? Nord.nord2 : Nord.nord6) : Color.clear)
                    .foregroundColor(contentMode == mode ? Nord.nord8 : Nord.nord3)
                    .cornerRadius(4)
                }
                .buttonStyle(.plain)
            }
            Spacer()
        }
        .padding(.horizontal, 8)
        .padding(.vertical, 4)
        .background(colorScheme == .dark ? Nord.nord1 : Nord.nord5)
    }

    private func pickProjectDirectory(vm: ChatViewModel) {
        let panel = NSOpenPanel()
        panel.title = "Open Project"
        panel.canChooseFiles = false
        panel.canChooseDirectories = true
        panel.allowsMultipleSelection = false
        if panel.runModal() == .OK, let url = panel.url {
            vm.changeWorkingDirectory(url)
        }
    }
}
