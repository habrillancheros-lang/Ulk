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
                LazyVStack(alignment: .leading, spacing: 16) {
                    if !sidebarVM.commandsInstalled {
                        installBanner
                    }
                    commandsGrid
                    Divider().padding(.horizontal)
                    agentsList
                }
                .padding(.vertical, 8)
            }

            Divider()
            sidebarFooter
        }
        .frame(minWidth: 240, idealWidth: 280, maxWidth: 320)
    }

    // MARK: - Sections

    private var sidebarHeader: some View {
        HStack(spacing: 10) {
            Image(systemName: "pawprint.fill")
                .font(.title2)
                .foregroundStyle(.accent)
            VStack(alignment: .leading, spacing: 1) {
                Text("Ulk").font(.headline)
                Text("AI Toolkit").font(.caption).foregroundStyle(.secondary)
            }
            Spacer()
            Button {
                NotificationCenter.default.post(name: .newChat, object: nil)
            } label: {
                Image(systemName: "plus.message.fill")
                    .font(.system(size: 16))
                    .foregroundStyle(.accent)
            }
            .buttonStyle(.plain)
            .help("New Chat (Cmd+N)")
        }
        .padding(.horizontal, 16)
        .padding(.vertical, 12)
    }

    private var searchField: some View {
        HStack(spacing: 6) {
            Image(systemName: "magnifyingglass").foregroundStyle(.secondary).font(.caption)
            TextField("Search agents...", text: $sidebarVM.searchText)
                .textFieldStyle(.plain).font(.caption)
            if !sidebarVM.searchText.isEmpty {
                Button { sidebarVM.searchText = "" } label: {
                    Image(systemName: "xmark.circle.fill").font(.caption2).foregroundStyle(.tertiary)
                }
                .buttonStyle(.plain)
            }
        }
        .padding(8)
        .background(.quinary)
        .cornerRadius(6)
        .padding(.horizontal, 12)
        .padding(.vertical, 8)
    }

    private var installBanner: some View {
        VStack(spacing: 8) {
            HStack(spacing: 6) {
                Image(systemName: "exclamationmark.triangle.fill")
                    .foregroundStyle(.yellow)
                Text("Ulk commands not found")
                    .font(.caption).fontWeight(.medium)
            }

            Text("Commands are loaded dynamically from the ulk repository or ~/.claude/commands/ulk/.")
                .font(.caption2).foregroundStyle(.secondary)
                .multilineTextAlignment(.center)

            if sidebarVM.canInstallFromRepo {
                Button("Install Commands") {
                    Task { _ = await sidebarVM.installCommands() }
                }
                .buttonStyle(.borderedProminent)
                .controlSize(.small)
            } else {
                Text("Clone the ulk repo and run ./install.sh")
                    .font(.caption2).foregroundStyle(.secondary)
            }
        }
        .padding(12)
        .frame(maxWidth: .infinity)
        .background(.yellow.opacity(0.1))
        .cornerRadius(8)
        .padding(.horizontal, 12)
    }

    private var commandsGrid: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("Quick Commands")
                .font(.caption).fontWeight(.semibold)
                .foregroundStyle(.secondary).textCase(.uppercase)
                .padding(.horizontal, 16)

            LazyVGrid(columns: Array(repeating: GridItem(.flexible(), spacing: 8), count: 4), spacing: 8) {
                ForEach(Self.quickCommands, id: \.command) { cmd in
                    Button {
                        chatVM.executeQuickCommand(cmd.label, command: cmd.command)
                    } label: {
                        VStack(spacing: 4) {
                            Image(systemName: cmd.icon).font(.system(size: 16)).foregroundStyle(.accent)
                            Text(cmd.label).font(.system(size: 9, weight: .medium))
                                .foregroundStyle(.primary)
                        }
                        .frame(maxWidth: .infinity)
                        .padding(.vertical, 8)
                    }
                    .buttonStyle(.plain)
                    .help(cmd.tip)
                }
            }
            .padding(.horizontal, 12)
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
        VStack(spacing: 8) {
            GitHubBar(workingDirectory: chatVM.workingDirectory)
            StatusButton(service: claudeService)
        }
        .padding(12)
    }
}
