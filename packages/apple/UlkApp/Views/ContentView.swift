import SwiftUI

struct ContentView: View {
    @StateObject private var claudeService = ClaudeCodeService()
    @StateObject private var sidebarVM = SidebarViewModel()
    @StateObject private var editorVM = EditorViewModel()
    @State private var chatVM: ChatViewModel?
    @State private var detailAgent: Agent?
    @State private var rightPanelTab: RightPanelTab = .browser

    var body: some View {
        let vm = resolvedChatVM

        NavigationSplitView {
            SidebarView(
                sidebarVM: sidebarVM,
                claudeService: claudeService,
                chatVM: vm,
                onShowAgentDetail: { agent in detailAgent = agent }
            )
        } content: {
            ChatView(viewModel: vm)
        } detail: {
            RightPanelView(
                activeTab: $rightPanelTab,
                rootURL: vm.workingDirectory,
                editorVM: editorVM
            )
        }
        .navigationSplitViewStyle(.balanced)
        .frame(minWidth: DS.Layout.windowMinWidth, minHeight: DS.Layout.windowMinHeight)
        .onAppear { sidebarVM.loadAgents(workingDirectory: vm.workingDirectory) }
        .onChange(of: vm.workingDirectory) { _, newDir in
            sidebarVM.loadAgents(workingDirectory: newDir)
        }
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
        .onReceive(NotificationCenter.default.publisher(for: .showBrowser)) { _ in
            rightPanelTab = .browser
        }
        .onReceive(NotificationCenter.default.publisher(for: .showEditor)) { _ in
            rightPanelTab = .editor
        }
        .onReceive(NotificationCenter.default.publisher(for: .showTerminal)) { _ in
            rightPanelTab = .terminal
        }
    }

    /// Lazily create ChatViewModel once, then reuse.
    private var resolvedChatVM: ChatViewModel {
        if let existing = chatVM { return existing }
        let vm = ChatViewModel(claudeService: claudeService)
        DispatchQueue.main.async { chatVM = vm }
        return vm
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
