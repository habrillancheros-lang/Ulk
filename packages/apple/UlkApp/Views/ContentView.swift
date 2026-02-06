import SwiftUI

/// Root view — NavigationSplitView with sidebar and chat/terminal content area.
struct ContentView: View {
    @StateObject private var claudeService = ClaudeCodeService()
    @StateObject private var sidebarVM = SidebarViewModel()

    @State private var contentMode: ContentMode = .chat

    @Environment(\.colorScheme) private var colorScheme

    enum ContentMode: String, CaseIterable {
        case chat = "Chat"
        case terminal = "Terminal"
    }

    var body: some View {
        let statusVM = StatusViewModel(claudeService: claudeService)
        let chatVM = ChatViewModel(claudeService: claudeService)

        NavigationSplitView {
            SidebarView(
                sidebarVM: sidebarVM,
                statusVM: statusVM,
                chatVM: chatVM,
                onOpenTerminal: {
                    claudeService.openTerminal(at: chatVM.workingDirectory)
                }
            )
        } detail: {
            VStack(spacing: 0) {
                // Mode switcher
                modeSwitcher

                // Content area
                switch contentMode {
                case .chat:
                    ChatView(viewModel: chatVM)
                case .terminal:
                    TerminalView()
                }
            }
        }
        .navigationSplitViewStyle(.balanced)
        .frame(minWidth: 900, minHeight: 600)
        .onAppear {
            sidebarVM.loadAgents()
        }
    }

    // MARK: - Mode Switcher

    private var modeSwitcher: some View {
        HStack(spacing: 0) {
            ForEach(ContentMode.allCases, id: \.self) { mode in
                Button(action: { contentMode = mode }) {
                    HStack(spacing: 4) {
                        Image(systemName: mode == .chat ? "bubble.left.fill" : "terminal.fill")
                            .font(.caption2)
                        Text(mode.rawValue)
                            .font(.system(size: 11, weight: .medium))
                    }
                    .padding(.horizontal, 16)
                    .padding(.vertical, 6)
                    .background(
                        contentMode == mode
                            ? (colorScheme == .dark ? Nord.nord2 : Nord.nord6)
                            : Color.clear
                    )
                    .foregroundColor(
                        contentMode == mode
                            ? Nord.nord8
                            : Nord.nord3
                    )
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
