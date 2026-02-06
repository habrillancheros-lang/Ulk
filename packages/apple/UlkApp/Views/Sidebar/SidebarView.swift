import SwiftUI

/// Main sidebar view with agents, commands, status, and terminal button.
struct SidebarView: View {
    @ObservedObject var sidebarVM: SidebarViewModel
    @ObservedObject var statusVM: StatusViewModel
    @ObservedObject var chatVM: ChatViewModel
    let onOpenTerminal: () -> Void

    @Environment(\.colorScheme) private var colorScheme

    var body: some View {
        VStack(spacing: 0) {
            // Header
            sidebarHeader

            Divider()

            // Search
            searchField

            // Scrollable content
            ScrollView {
                LazyVStack(alignment: .leading, spacing: 16) {
                    // Quick Commands Grid
                    commandsGrid

                    Divider()
                        .padding(.horizontal)

                    // Agents by category
                    agentsList
                }
                .padding(.vertical, 8)
            }

            Divider()

            // Footer: Status + Terminal
            sidebarFooter
        }
        .frame(minWidth: 240, idealWidth: 280, maxWidth: 320)
        .background(colorScheme == .dark ? Nord.nord1 : Nord.nord5)
    }

    // MARK: - Header

    private var sidebarHeader: some View {
        HStack(spacing: 10) {
            Image(systemName: "pawprint.fill")
                .font(.title2)
                .foregroundColor(Nord.nord8)

            VStack(alignment: .leading, spacing: 1) {
                Text("Ulk")
                    .font(.headline)
                    .foregroundColor(colorScheme == .dark ? Nord.nord4 : Nord.nord0)
                Text("AI Toolkit")
                    .font(.caption)
                    .foregroundColor(Nord.nord3)
            }

            Spacer()
        }
        .padding(.horizontal, 16)
        .padding(.vertical, 12)
    }

    // MARK: - Search

    private var searchField: some View {
        HStack(spacing: 6) {
            Image(systemName: "magnifyingglass")
                .foregroundColor(Nord.nord3)
                .font(.caption)

            TextField("Search agents...", text: $sidebarVM.searchText)
                .textFieldStyle(.plain)
                .font(.caption)
        }
        .padding(8)
        .background(colorScheme == .dark ? Nord.nord0 : Nord.nord6)
        .cornerRadius(6)
        .padding(.horizontal, 12)
        .padding(.vertical, 8)
    }

    // MARK: - Commands Grid

    private var commandsGrid: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("Quick Commands")
                .font(.caption)
                .fontWeight(.semibold)
                .foregroundColor(Nord.nord3)
                .textCase(.uppercase)
                .padding(.horizontal, 16)

            LazyVGrid(
                columns: [
                    GridItem(.flexible(), spacing: 8),
                    GridItem(.flexible(), spacing: 8),
                    GridItem(.flexible(), spacing: 8),
                    GridItem(.flexible(), spacing: 8),
                ],
                spacing: 8
            ) {
                ForEach(sidebarVM.quickCommands) { cmd in
                    CommandButton(command: cmd) {
                        chatVM.executeCommand(cmd)
                    }
                }
            }
            .padding(.horizontal, 12)
        }
    }

    // MARK: - Agents List

    private var agentsList: some View {
        ForEach(sidebarVM.groupedAgents, id: \.category) { group in
            AgentListSection(
                category: group.category,
                agents: group.agents,
                selectedAgent: sidebarVM.selectedAgent
            ) { agent in
                sidebarVM.selectedAgent = agent
                chatVM.invokeAgent(agent)
            }
        }
    }

    // MARK: - Footer

    private var sidebarFooter: some View {
        VStack(spacing: 8) {
            // Claude Code Status
            StatusButton(viewModel: statusVM)

            // Open Terminal
            Button(action: onOpenTerminal) {
                HStack(spacing: 6) {
                    Image(systemName: "terminal.fill")
                        .font(.caption)
                    Text("Open Terminal")
                        .font(.caption)
                    Spacer()
                    Image(systemName: "arrow.up.right.square")
                        .font(.caption2)
                        .foregroundColor(Nord.nord3)
                }
                .padding(.horizontal, 12)
                .padding(.vertical, 8)
                .background(colorScheme == .dark ? Nord.nord2 : Nord.nord6)
                .cornerRadius(6)
            }
            .buttonStyle(.plain)
            .foregroundColor(colorScheme == .dark ? Nord.nord4 : Nord.nord1)
        }
        .padding(12)
    }
}

// MARK: - Command Button

struct CommandButton: View {
    let command: QuickCommand
    let action: () -> Void

    @Environment(\.colorScheme) private var colorScheme
    @State private var isHovered = false

    var body: some View {
        Button(action: action) {
            VStack(spacing: 4) {
                Image(systemName: command.iconName)
                    .font(.system(size: 16))
                    .foregroundColor(isHovered ? Nord.nord8 : Nord.nord9)

                Text(command.label)
                    .font(.system(size: 9, weight: .medium))
                    .foregroundColor(colorScheme == .dark ? Nord.nord4 : Nord.nord1)
            }
            .frame(maxWidth: .infinity)
            .padding(.vertical, 8)
            .background(
                RoundedRectangle(cornerRadius: 6)
                    .fill(isHovered
                        ? (colorScheme == .dark ? Nord.nord2 : Nord.nord6)
                        : Color.clear
                    )
            )
        }
        .buttonStyle(.plain)
        .onHover { hovering in
            isHovered = hovering
        }
        .help(command.tooltip)
    }
}
