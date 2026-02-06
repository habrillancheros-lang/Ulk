import SwiftUI

/// A collapsible section of agents grouped by category.
struct AgentListSection: View {
    let category: AgentCategory
    let agents: [Agent]
    let selectedAgent: Agent?
    let onSelect: (Agent) -> Void
    let onDetail: (Agent) -> Void

    @State private var isExpanded = true

    var body: some View {
        VStack(alignment: .leading, spacing: 2) {
            // Category header
            Button(action: { withAnimation(.easeInOut(duration: 0.2)) { isExpanded.toggle() } }) {
                HStack(spacing: 6) {
                    Image(systemName: isExpanded ? "chevron.down" : "chevron.right")
                        .font(.system(size: 8, weight: .bold))
                        .foregroundColor(Nord.nord3)
                        .frame(width: 10)

                    Image(systemName: category.iconName)
                        .font(.caption2)
                        .foregroundColor(Nord.nord9)

                    Text(category.rawValue)
                        .font(.caption)
                        .fontWeight(.semibold)
                        .foregroundColor(Nord.nord3)
                        .textCase(.uppercase)

                    Spacer()

                    Text("\(agents.count)")
                        .font(.system(size: 9, weight: .medium, design: .monospaced))
                        .foregroundColor(Nord.nord3)
                        .padding(.horizontal, 6)
                        .padding(.vertical, 2)
                        .background(Nord.nord2.opacity(0.5))
                        .cornerRadius(4)
                }
                .padding(.horizontal, 16)
                .padding(.vertical, 4)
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
