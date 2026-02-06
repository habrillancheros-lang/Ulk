import SwiftUI

/// A single agent row in the sidebar list.
struct AgentRow: View {
    let agent: Agent
    let isSelected: Bool
    let action: () -> Void

    @State private var isHovered = false

    var body: some View {
        Button(action: action) {
            HStack(spacing: 10) {
                // Agent icon
                Image(systemName: agent.iconName)
                    .font(.system(size: 14))
                    .foregroundStyle(isSelected ? Color.accentColor : .secondary)
                    .frame(width: 22)

                // Name + description
                VStack(alignment: .leading, spacing: 1) {
                    Text(agent.displayName)
                        .font(.system(size: 12, weight: .medium))
                        .foregroundStyle(isSelected ? Color.accentColor : .primary)
                        .lineLimit(1)

                    Text(agent.description)
                        .font(.system(size: 10))
                        .foregroundStyle(.secondary)
                        .lineLimit(1)
                }

                Spacer()

                // Model badge
                modelBadge
            }
            .padding(.horizontal, 16)
            .padding(.vertical, 6)
            .background(backgroundFill)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .onHover { hovering in
            isHovered = hovering
        }
    }

    private var modelBadge: some View { ModelBadge(model: agent.model) }

    // MARK: - Background

    private var backgroundFill: some View {
        Group {
            if isSelected {
                RoundedRectangle(cornerRadius: 4)
                    .fill(.quaternary)
            } else if isHovered {
                RoundedRectangle(cornerRadius: 4)
                    .fill(.quinary)
            } else {
                Color.clear
            }
        }
    }
}
