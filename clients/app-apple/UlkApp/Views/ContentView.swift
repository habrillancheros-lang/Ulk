import SwiftUI

struct ContentView: View {
    @StateObject private var claudeService = ClaudeCodeService()
    @StateObject private var sidebarVM = SidebarViewModel()
    @StateObject private var editorVM = EditorViewModel()
    @StateObject private var chatVM = ChatViewModel()
    @StateObject private var projectVM = ProjectViewModel()
    @State private var detailAgent: Agent?
    @State private var rightPanelTab: RightPanelTab = .browser

    var body: some View {
        NavigationSplitView {
            SidebarView(
                sidebarVM: sidebarVM,
                claudeService: claudeService,
                chatVM: chatVM,
                onShowAgentDetail: { agent in detailAgent = agent }
            )
        } content: {
            ChatView(viewModel: chatVM)
        } detail: {
            RightPanelView(
                activeTab: $rightPanelTab,
                rootURL: chatVM.workingDirectory,
                editorVM: editorVM,
                projectVM: projectVM
            )
        }
        .navigationSplitViewStyle(.balanced)
        .frame(minWidth: DS.Layout.windowMinWidth, minHeight: DS.Layout.windowMinHeight)
        .onAppear {
            chatVM.setClaudeService(claudeService)
            sidebarVM.loadAgents(workingDirectory: chatVM.workingDirectory)
            projectVM.loadTodos(from: chatVM.workingDirectory)
        }
        .onChange(of: chatVM.workingDirectory) { _, newDir in
            sidebarVM.loadAgents(workingDirectory: newDir)
            projectVM.loadTodos(from: newDir)
        }
        .sheet(item: $detailAgent) { agent in
            AgentDetailSheet(agent: agent) {
                chatVM.invokeAgent(agent)
            }
        }
        // Menu handlers
        .onReceive(NotificationCenter.default.publisher(for: .newChat)) { _ in
            chatVM.newChat()
        }
        .onReceive(NotificationCenter.default.publisher(for: .openProject)) { _ in
            pickProjectDirectory()
        }
        .onReceive(NotificationCenter.default.publisher(for: .clearChat)) { _ in
            chatVM.clearChat()
        }
        .onReceive(NotificationCenter.default.publisher(for: .cancelProcess)) { _ in
            if chatVM.isProcessing { chatVM.cancel() }
        }
        .onReceive(NotificationCenter.default.publisher(for: .showBrowser)) { _ in
            rightPanelTab = .browser
        }
        .onReceive(NotificationCenter.default.publisher(for: .showEditor)) { _ in
            rightPanelTab = .editor
        }
        .onReceive(NotificationCenter.default.publisher(for: .showProject)) { _ in
            rightPanelTab = .project
        }
        .onReceive(NotificationCenter.default.publisher(for: .showTerminal)) { _ in
            rightPanelTab = .terminal
        }
    }

    private func pickProjectDirectory() {
        let panel = NSOpenPanel()
        panel.title = "Open Project"
        panel.canChooseFiles = false
        panel.canChooseDirectories = true
        panel.allowsMultipleSelection = false
        if panel.runModal() == .OK, let url = panel.url {
            chatVM.changeWorkingDirectory(url)
        }
    }
}
