import SwiftUI

struct SidebarView: View {
    @ObservedObject var sidebarVM: SidebarViewModel
    @ObservedObject var claudeService: ClaudeCodeService
    @ObservedObject var chatVM: ChatViewModel
    let onShowAgentDetail: (Agent) -> Void

    @State private var showTeamLauncher = false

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
                    } else {
                        updateSection
                    }
                    commandsGrid

                    if !sidebarVM.favoriteAgents.isEmpty {
                        favoritesSection
                    }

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
        .sheet(isPresented: $showTeamLauncher) {
            TeamLauncherSheet(chatVM: chatVM)
        }
        .onReceive(NotificationCenter.default.publisher(for: .showTeams)) { _ in
            showTeamLauncher = true
        }
    }

    // MARK: - Sections

    private var sidebarHeader: some View {
        HStack(spacing: DS.Spacing.sm) {
            Image(systemName: "pawprint.fill")
                .font(.title2)
                .foregroundStyle(Color.accentColor)
            VStack(alignment: .leading, spacing: DS.Spacing.xxxs) {
                Text("Ulk").font(.headline)
                if let stats = sidebarVM.agentStats {
                    Text("\(stats.total) agents")
                        .font(.system(size: DS.Font.caption))
                        .foregroundStyle(.secondary)
                } else {
                    Text("AI Toolkit")
                        .font(.system(size: DS.Font.caption))
                        .foregroundStyle(.secondary)
                }
            }
            Spacer()
            Button {
                showTeamLauncher = true
            } label: {
                Image(systemName: "person.3.fill")
                    .font(.system(size: DS.Icon.medium))
                    .foregroundStyle(Color.accentColor)
            }
            .buttonStyle(.plain)
            .help("Launch Agent Team")
            Button {
                Task { await sidebarVM.checkForUpdates() }
            } label: {
                Image(systemName: "arrow.clockwise")
                    .font(.system(size: DS.Icon.tiny))
                    .foregroundStyle(.secondary)
                    .rotationEffect(sidebarVM.updateState == .checking ? .degrees(360) : .zero)
                    .animation(
                        sidebarVM.updateState == .checking
                            ? .linear(duration: 1).repeatForever(autoreverses: false)
                            : .default,
                        value: sidebarVM.updateState
                    )
            }
            .buttonStyle(.plain)
            .help("Check for updates")
            Button {
                NotificationCenter.default.post(name: .newChat, object: nil)
            } label: {
                Image(systemName: "plus.message.fill")
                    .font(.system(size: DS.Icon.medium))
                    .foregroundStyle(Color.accentColor)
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

    // MARK: - Update Section

    private var updateSection: some View {
        Group {
            switch sidebarVM.updateState {
            case .idle:
                EmptyView()

            case .checking:
                updateBanner(
                    icon: "arrow.clockwise",
                    iconColor: .secondary,
                    text: AppConstants.Update.checking,
                    background: .quaternary
                )

            case .upToDate:
                updateBanner(
                    icon: "checkmark.circle.fill",
                    iconColor: .green,
                    text: AppConstants.Update.upToDate,
                    background: .green.opacity(0.08)
                )

            case .updateAvailable(let commits):
                updateAvailableBanner(commits: commits)

            case .pulling, .installing:
                updateBanner(
                    icon: "arrow.down.circle",
                    iconColor: .accentColor,
                    text: sidebarVM.updateState == .pulling ? "Pulling latest changes..." : "Installing commands...",
                    background: Color.accentColor.opacity(0.08)
                )

            case .error(let message):
                updateBanner(
                    icon: "exclamationmark.triangle.fill",
                    iconColor: .red,
                    text: message,
                    background: .red.opacity(0.08)
                )
            }
        }
    }

    private func updateBanner(icon: String, iconColor: Color, text: String, background: some ShapeStyle) -> some View {
        HStack(spacing: DS.Spacing.sm) {
            Image(systemName: icon)
                .font(.system(size: DS.Font.caption))
                .foregroundStyle(iconColor)
            Text(text)
                .font(.system(size: DS.Font.small))
                .foregroundStyle(.secondary)
            Spacer()
            if sidebarVM.updateState != .checking && sidebarVM.updateState != .pulling && sidebarVM.updateState != .installing {
                Button {
                    sidebarVM.updateState = .idle
                } label: {
                    Image(systemName: "xmark")
                        .font(.system(size: DS.Icon.micro))
                        .foregroundStyle(.tertiary)
                }
                .buttonStyle(.plain)
            }
        }
        .padding(DS.Spacing.sm)
        .background(background)
        .cornerRadius(DS.Radius.md)
        .padding(.horizontal, DS.Spacing.md)
    }

    private func updateAvailableBanner(commits: Int) -> some View {
        VStack(spacing: DS.Spacing.sm) {
            HStack(spacing: DS.Spacing.xs) {
                Image(systemName: "arrow.down.circle.fill")
                    .foregroundStyle(Color.accentColor)
                Text(AppConstants.Update.commitsAvailable(commits))
                    .font(.system(size: DS.Font.caption, weight: .medium))
                Spacer()
            }

            if let stats = sidebarVM.agentStats {
                HStack(spacing: DS.Spacing.sm) {
                    statBadge(count: stats.repoCount, label: "repo", color: .accentColor)
                    statBadge(count: stats.installedCount, label: "installed", color: .green)
                    if stats.customCount > 0 {
                        statBadge(count: stats.customCount, label: "custom", color: .orange)
                    }
                }
            }

            Button {
                Task { await sidebarVM.pullAndUpdate() }
            } label: {
                HStack(spacing: DS.Spacing.xs) {
                    Image(systemName: "arrow.down.to.line")
                        .font(.system(size: DS.Font.small))
                    Text("Pull & Update")
                        .font(.system(size: DS.Font.small, weight: .medium))
                }
                .frame(maxWidth: .infinity)
            }
            .buttonStyle(.borderedProminent)
            .controlSize(.small)
        }
        .padding(DS.Spacing.md)
        .background(Color.accentColor.opacity(0.06))
        .cornerRadius(DS.Radius.lg)
        .padding(.horizontal, DS.Spacing.md)
    }

    private func statBadge(count: Int, label: String, color: Color) -> some View {
        HStack(spacing: DS.Spacing.xxs) {
            Text("\(count)")
                .font(.system(size: DS.Font.tiny, weight: .bold, design: .monospaced))
                .foregroundStyle(color)
            Text(label)
                .font(.system(size: DS.Font.tiny))
                .foregroundStyle(.secondary)
        }
    }

    // MARK: - Install Banner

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

    // MARK: - Commands Grid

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
                                .foregroundStyle(Color.accentColor)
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

    // MARK: - Favorites Section

    private var favoritesSection: some View {
        VStack(alignment: .leading, spacing: DS.Spacing.sm) {
            HStack(spacing: DS.Spacing.xs) {
                Image(systemName: "star.fill")
                    .font(.system(size: DS.Icon.tiny))
                    .foregroundStyle(.yellow)
                Text("Favorites")
                    .font(.system(size: DS.Font.caption, weight: .semibold))
                    .foregroundStyle(.secondary)
                    .textCase(.uppercase)
                Spacer()
                Text("\(sidebarVM.favoriteAgents.count)")
                    .font(.system(size: DS.Font.tiny, weight: .medium, design: .monospaced))
                    .foregroundStyle(.secondary)
                    .padding(.horizontal, DS.Spacing.xs)
                    .padding(.vertical, DS.Spacing.xxs)
                    .background(.quaternary)
                    .cornerRadius(DS.Radius.sm)
            }
            .padding(.horizontal, DS.Spacing.lg)

            ForEach(sidebarVM.favoriteAgents) { agent in
                AgentRow(
                    agent: agent,
                    isSelected: sidebarVM.selectedAgent?.id == agent.id
                ) {
                    sidebarVM.selectedAgent = agent
                    chatVM.invokeAgent(agent)
                }
                .contextMenu {
                    Button {
                        sidebarVM.toggleFavorite(agent)
                    } label: {
                        Label("Remove from Favorites", systemImage: "star.slash")
                    }
                    Divider()
                    Button {
                        onShowAgentDetail(agent)
                    } label: {
                        Label("About \(agent.displayName)", systemImage: "info.circle")
                    }
                }
            }
        }
    }

    // MARK: - Agents List

    private var agentsList: some View {
        ForEach(sidebarVM.groupedAgents, id: \.category) { group in
            AgentListSection(
                category: group.category,
                agents: group.agents,
                selectedAgent: sidebarVM.selectedAgent,
                favoriteIDs: sidebarVM.favoriteIDs
            ) { agent in
                sidebarVM.selectedAgent = agent
                chatVM.invokeAgent(agent)
            } onDetail: { agent in
                onShowAgentDetail(agent)
            } onToggleFavorite: { agent in
                sidebarVM.toggleFavorite(agent)
            }
        }
    }

    // MARK: - Footer

    private var sidebarFooter: some View {
        VStack(spacing: DS.Spacing.sm) {
            GitHubBar(workingDirectory: chatVM.workingDirectory)
            StatusButton(service: claudeService)
        }
        .padding(DS.Spacing.md)
    }
}
