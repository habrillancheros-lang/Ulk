import SwiftUI

/// A single agent row in the sidebar list.
struct AgentRow: View {
    let agent: Agent
    let isSelected: Bool
    let action: () -> Void

    @AppStorage("showModelBadges") private var showModelBadges = true
    @State private var isHovered = false

    var body: some View {
        Button(action: action) {
            HStack(spacing: DS.Spacing.sm) {
                // Agent icon
                Image(systemName: agent.iconName)
                    .font(.system(size: DS.Icon.caption))
                    .foregroundStyle(isSelected ? Color.accentColor : .secondary)
                    .frame(width: DS.Layout.agentIconFrame)

                // Name + description
                VStack(alignment: .leading, spacing: DS.Spacing.xxxs) {
                    Text(agent.displayName)
                        .font(.system(size: DS.Font.code, weight: .medium))
                        .foregroundStyle(isSelected ? Color.accentColor : .primary)
                        .lineLimit(1)

                    Text(agent.description)
                        .font(.system(size: DS.Font.small))
                        .foregroundStyle(.secondary)
                        .lineLimit(1)
                }

                Spacer()

                // Model badge
                if showModelBadges {
                    ModelBadge(model: agent.model)
                }
            }
            .padding(.horizontal, DS.Spacing.lg)
            .padding(.vertical, DS.Spacing.xs)
            .background(backgroundFill)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .onHover { isHovered = $0 }
    }

    // MARK: - Background

    private var backgroundFill: some View {
        Group {
            if isSelected {
                RoundedRectangle(cornerRadius: DS.Radius.sm)
                    .fill(.quaternary)
            } else if isHovered {
                RoundedRectangle(cornerRadius: DS.Radius.sm)
                    .fill(.quinary)
            } else {
                Color.clear
            }
        }
    }
}
