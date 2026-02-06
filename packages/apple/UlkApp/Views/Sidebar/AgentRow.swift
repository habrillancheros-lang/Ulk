import SwiftUI

/// A single agent row in the sidebar list.
struct AgentRow: View {
    let agent: Agent
    let isSelected: Bool
    let action: () -> Void

    @Environment(\.colorScheme) private var colorScheme
    @State private var isHovered = false

    var body: some View {
        Button(action: action) {
            HStack(spacing: 10) {
                // Agent icon
                Image(systemName: agent.iconName)
                    .font(.system(size: 14))
                    .foregroundColor(isSelected ? Nord.nord8 : Nord.nord9)
                    .frame(width: 22)

                // Name + description
                VStack(alignment: .leading, spacing: 1) {
                    Text(agent.displayName)
                        .font(.system(size: 12, weight: .medium))
                        .foregroundColor(
                            isSelected
                                ? Nord.nord8
                                : (colorScheme == .dark ? Nord.nord4 : Nord.nord1)
                        )
                        .lineLimit(1)

                    Text(agent.description)
                        .font(.system(size: 10))
                        .foregroundColor(Nord.nord3)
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

    // MARK: - Model Badge

    private var modelBadge: some View {
        Text(agent.model.displayName)
            .font(.system(size: 8, weight: .bold, design: .monospaced))
            .foregroundColor(agent.model == .opus ? Nord.nord15 : Nord.nord14)
            .padding(.horizontal, 5)
            .padding(.vertical, 2)
            .background(
                (agent.model == .opus ? Nord.nord15 : Nord.nord14)
                    .opacity(0.15)
            )
            .cornerRadius(3)
    }

    // MARK: - Background

    private var backgroundFill: some View {
        Group {
            if isSelected {
                RoundedRectangle(cornerRadius: 4)
                    .fill(colorScheme == .dark ? Nord.nord2 : Nord.nord6)
            } else if isHovered {
                RoundedRectangle(cornerRadius: 4)
                    .fill((colorScheme == .dark ? Nord.nord2 : Nord.nord6).opacity(0.5))
            } else {
                Color.clear
            }
        }
    }
}
