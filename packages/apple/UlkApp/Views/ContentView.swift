import SwiftUI

struct ContentView: View {
    @StateObject private var claudeService = ClaudeCodeService()
    @StateObject private var sidebarVM = SidebarViewModel()
    @State private var chatVM: ChatViewModel?
    @State private var contentMode: ContentMode = .chat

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
                onOpenTerminal: { claudeService.openTerminal(at: vm.workingDirectory) }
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
}
