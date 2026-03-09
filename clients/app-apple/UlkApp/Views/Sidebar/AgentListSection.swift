import SwiftUI

/// A collapsible section of agents grouped by category.
struct AgentListSection: View {
    let category: AgentCategory
    let agents: [Agent]
    let selectedAgent: Agent?
    let favoriteIDs: Set<String>
    let onSelect: (Agent) -> Void
    let onDetail: (Agent) -> Void
    let onToggleFavorite: (Agent) -> Void

    @State private var isExpanded = true

    var body: some View {
        VStack(alignment: .leading, spacing: DS.Spacing.xxs) {
            // Category header
            Button(action: { withAnimation(.easeInOut(duration: 0.2)) { isExpanded.toggle() } }) {
                HStack(spacing: DS.Spacing.xs) {
                    Image(systemName: isExpanded ? "chevron.down" : "chevron.right")
                        .font(.system(size: DS.Icon.micro, weight: .bold))
                        .foregroundStyle(.tertiary)
                        .frame(width: DS.Icon.tiny)

                    Image(systemName: category.iconName)
                        .font(.system(size: DS.Icon.tiny))
                        .foregroundStyle(Color.accentColor)

                    Text(category.rawValue)
                        .font(.system(size: DS.Font.caption, weight: .semibold))
                        .foregroundStyle(.secondary)
                        .textCase(.uppercase)

                    Spacer()

                    Text("\(agents.count)")
                        .font(.system(size: DS.Font.tiny, weight: .medium, design: .monospaced))
                        .foregroundStyle(.secondary)
                        .padding(.horizontal, DS.Spacing.xs)
                        .padding(.vertical, DS.Spacing.xxs)
                        .background(.quaternary)
                        .cornerRadius(DS.Radius.sm)
                }
                .padding(.horizontal, DS.Spacing.lg)
                .padding(.vertical, DS.Spacing.xs)
            }
            .buttonStyle(.plain)

            // Agent rows
            if isExpanded {
                ForEach(agents) { agent in
                    AgentRow(
                        agent: agent,
                        isSelected: selectedAgent?.id == agent.id
                    ) {
                        onSelect(agent)
                    }
                    .contextMenu {
                        Button {
                            onToggleFavorite(agent)
                        } label: {
                            Label(
                                favoriteIDs.contains(agent.id) ? "Remove from Favorites" : "Add to Favorites",
                                systemImage: favoriteIDs.contains(agent.id) ? "star.slash" : "star.fill"
                            )
                        }

                        Divider()

                        Button {
                            onDetail(agent)
                        } label: {
                            Label("About \(agent.displayName)", systemImage: "info.circle")
                        }

                        Button {
                            onSelect(agent)
                        } label: {
                            Label("Invoke", systemImage: "play.fill")
                        }

                        Divider()

                        Button {
                            NSPasteboard.general.clearContents()
                            NSPasteboard.general.setString(agent.slashCommand, forType: .string)
                        } label: {
                            Label("Copy Command", systemImage: "doc.on.doc")
                        }
                    }
                }
            }
        }
    }
}
