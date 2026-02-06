import SwiftUI

struct SidebarView: View {
    @ObservedObject var sidebarVM: SidebarViewModel
    @ObservedObject var claudeService: ClaudeCodeService
    @ObservedObject var chatVM: ChatViewModel
    let onShowAgentDetail: (Agent) -> Void

    private static let quickCommands: [(label: String, icon: String, command: String, tip: String)] = [
        ("Go",     "play.fill",                   "go",     "Launch most logical action"),
        ("Status", "chart.bar.fill",              "status", "Run Godspeed diagnostic"),
        ("Next",   "forward.fill",                "next",   "Next task"),
        ("Fix",    "wrench.fill",                 "fix",    "Run Robocop fixer"),
        ("Audit",  "magnifyingglass",             "audit",  "Run code auditor"),
        ("Ship",   "shippingbox.fill",            "ship",   "BlackEmperor ship mode"),
        ("Sync",   "arrow.triangle.2.circlepath", "sync",   "Brigitte sync"),
        ("Plan",   "map.fill",                    "plan",   "Activate plan mode"),
    ]

    var body: some View {
        VStack(spacing: 0) {
            sidebarHeader
            Divider()
            searchField

            ScrollView {
                LazyVStack(alignment: .leading, spacing: DS.Spacing.lg) {
                    if !sidebarVM.commandsInstalled {
                        installBanner
                    }
                    commandsGrid
                    Divider().padding(.horizontal)
                    agentsList
                }
                .padding(.vertical, DS.Spacing.sm)
            }

            Divider()
            sidebarFooter
        }
        .frame(
            minWidth: DS.Layout.sidebarMinWidth,
            idealWidth: DS.Layout.sidebarIdealWidth,
            maxWidth: DS.Layout.sidebarMaxWidth
        )
    }

    // MARK: - Sections

    private var sidebarHeader: some View {
        HStack(spacing: DS.Spacing.sm) {
            Image(systemName: "pawprint.fill")
                .font(.title2)
                .foregroundStyle(.accent)
            VStack(alignment: .leading, spacing: DS.Spacing.xxxs) {
                Text("Ulk").font(.headline)
                Text("AI Toolkit").font(.system(size: DS.Font.caption)).foregroundStyle(.secondary)
            }
            Spacer()
            Button {
                NotificationCenter.default.post(name: .newChat, object: nil)
            } label: {
                Image(systemName: "plus.message.fill")
                    .font(.system(size: DS.Icon.medium))
                    .foregroundStyle(.accent)
            }
            .buttonStyle(.plain)
            .help("New Chat (Cmd+N)")
        }
        .padding(.horizontal, DS.Spacing.lg)
        .padding(.vertical, DS.Spacing.md)
    }

    private var searchField: some View {
        HStack(spacing: DS.Spacing.xs) {
            Image(systemName: "magnifyingglass")
                .foregroundStyle(.secondary)
                .font(.system(size: DS.Font.caption))
            TextField("Search agents...", text: $sidebarVM.searchText)
                .textFieldStyle(.plain)
                .font(.system(size: DS.Font.caption))
            if !sidebarVM.searchText.isEmpty {
                Button { sidebarVM.searchText = "" } label: {
                    Image(systemName: "xmark.circle.fill")
                        .font(.system(size: DS.Icon.tiny))
                        .foregroundStyle(.tertiary)
                }
                .buttonStyle(.plain)
            }
        }
        .padding(DS.Spacing.sm)
        .background(.quinary)
        .cornerRadius(DS.Radius.md)
        .padding(.horizontal, DS.Spacing.md)
        .padding(.vertical, DS.Spacing.sm)
    }

    private var installBanner: some View {
        VStack(spacing: DS.Spacing.sm) {
            HStack(spacing: DS.Spacing.xs) {
                Image(systemName: "exclamationmark.triangle.fill")
                    .foregroundStyle(.yellow)
                Text("Ulk commands not found")
                    .font(.system(size: DS.Font.caption, weight: .medium))
            }

            Text("Commands are loaded dynamically from the ulk repository or ~/.claude/commands/ulk/.")
                .font(.system(size: DS.Font.small))
                .foregroundStyle(.secondary)
                .multilineTextAlignment(.center)

            if sidebarVM.canInstallFromRepo {
                Button("Install Commands") {
                    Task { _ = await sidebarVM.installCommands() }
                }
                .buttonStyle(.borderedProminent)
                .controlSize(.small)
            } else {
                Text("Clone the ulk repo and run ./install.sh")
                    .font(.system(size: DS.Font.small))
                    .foregroundStyle(.secondary)
            }
        }
        .padding(DS.Spacing.md)
        .frame(maxWidth: .infinity)
        .background(.yellow.opacity(0.1))
        .cornerRadius(DS.Radius.lg)
        .padding(.horizontal, DS.Spacing.md)
    }

    private var commandsGrid: some View {
        VStack(alignment: .leading, spacing: DS.Spacing.sm) {
            Text("Quick Commands")
                .font(.system(size: DS.Font.caption, weight: .semibold))
                .foregroundStyle(.secondary)
                .textCase(.uppercase)
                .padding(.horizontal, DS.Spacing.lg)

            LazyVGrid(
                columns: Array(repeating: GridItem(.flexible(), spacing: DS.Spacing.sm), count: DS.Layout.quickCommandColumns),
                spacing: DS.Spacing.sm
            ) {
                ForEach(Self.quickCommands, id: \.command) { cmd in
                    Button {
                        chatVM.executeQuickCommand(cmd.label, command: cmd.command)
                    } label: {
                        VStack(spacing: DS.Spacing.xs) {
                            Image(systemName: cmd.icon)
                                .font(.system(size: DS.Icon.medium))
                                .foregroundStyle(.accent)
                            Text(cmd.label)
                                .font(.system(size: DS.Font.tiny, weight: .medium))
                                .foregroundStyle(.primary)
                        }
                        .frame(maxWidth: .infinity)
                        .padding(.vertical, DS.Spacing.sm)
                    }
                    .buttonStyle(.plain)
                    .help(cmd.tip)
                }
            }
            .padding(.horizontal, DS.Spacing.md)
        }
    }

    private var agentsList: some View {
        ForEach(sidebarVM.groupedAgents, id: \.category) { group in
            AgentListSection(
                category: group.category,
                agents: group.agents,
                selectedAgent: sidebarVM.selectedAgent
            ) { agent in
                sidebarVM.selectedAgent = agent
                chatVM.invokeAgent(agent)
            } onDetail: { agent in
                onShowAgentDetail(agent)
            }
        }
    }

    private var sidebarFooter: some View {
        VStack(spacing: DS.Spacing.sm) {
            GitHubBar(workingDirectory: chatVM.workingDirectory)
            StatusButton(service: claudeService)
        }
        .padding(DS.Spacing.md)
    }
}
