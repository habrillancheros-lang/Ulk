import SwiftUI

struct AgentDetailSheet: View {
    let agent: Agent
    let onInvoke: () -> Void

    @Environment(\.dismiss) private var dismiss

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            // Header
            HStack(spacing: DS.Spacing.md) {
                Image(systemName: agent.iconName)
                    .font(.system(size: DS.Icon.accent))
                    .foregroundStyle(.accent)
                    .frame(width: DS.Layout.detailIconSize, height: DS.Layout.detailIconSize)
                    .background(Color.accentColor.opacity(0.15))
                    .cornerRadius(DS.Radius.xl)

                VStack(alignment: .leading, spacing: DS.Spacing.xs) {
                    Text(agent.displayName)
                        .font(.system(size: DS.Font.title, weight: .semibold))

                    HStack(spacing: DS.Spacing.sm) {
                        ModelBadge(model: agent.model, size: DS.Font.tiny)
                        categoryBadge
                    }
                }

                Spacer()

                Button { dismiss() } label: {
                    Image(systemName: "xmark.circle.fill")
                        .font(.system(size: DS.Font.heading))
                        .foregroundStyle(.tertiary)
                }
                .buttonStyle(.plain)
            }
            .padding(DS.Spacing.xl)

            Divider()

            // Description
            ScrollView {
                VStack(alignment: .leading, spacing: DS.Spacing.lg) {
                    Text(agent.description)
                        .font(.system(size: DS.Font.body))
                        .fixedSize(horizontal: false, vertical: true)

                    // Slash command
                    VStack(alignment: .leading, spacing: DS.Spacing.xs) {
                        Text("COMMAND")
                            .font(.system(size: DS.Font.small, weight: .semibold))
                            .foregroundStyle(.secondary)
                        Text(agent.slashCommand)
                            .font(.system(size: DS.Font.code, design: .monospaced))
                            .foregroundStyle(.accent)
                            .padding(DS.Spacing.sm)
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .background(.quinary)
                            .cornerRadius(DS.Radius.md)
                    }

                    // Source
                    HStack(spacing: DS.Spacing.xs) {
                        Text("SOURCE")
                            .font(.system(size: DS.Font.small, weight: .semibold))
                            .foregroundStyle(.secondary)
                        sourceBadge
                    }
                }
                .padding(DS.Spacing.xl)
            }

            Divider()

            // Actions
            HStack {
                Spacer()

                Button("Cancel") { dismiss() }
                    .keyboardShortcut(.escape, modifiers: [])

                Button(action: {
                    dismiss()
                    onInvoke()
                }) {
                    HStack(spacing: DS.Spacing.xs) {
                        Image(systemName: "play.fill").font(.system(size: DS.Font.caption))
                        Text("Invoke Agent")
                    }
                }
                .keyboardShortcut(.return, modifiers: [])
                .buttonStyle(.borderedProminent)
            }
            .padding(DS.Spacing.lg)
        }
        .frame(width: DS.Layout.detailSheetWidth, height: DS.Layout.detailSheetHeight)
    }

    private var categoryBadge: some View {
        HStack(spacing: DS.Spacing.xs) {
            Image(systemName: agent.category.iconName).font(.system(size: DS.Icon.micro))
            Text(agent.category.rawValue).font(.system(size: DS.Font.tiny, weight: .medium))
        }
        .foregroundStyle(.secondary)
    }

    private var sourceBadge: some View {
        let (label, icon): (String, String) = {
            switch agent.source {
            case .repository: return ("Repository", "folder.fill")
            case .installed: return ("Installed (~/.claude/commands/ulk)", "checkmark.circle.fill")
            case .custom: return ("Custom Command", "person.fill")
            case .bundled: return ("Built-in", "cube.fill")
            }
        }()
        return HStack(spacing: DS.Spacing.xs) {
            Image(systemName: icon).font(.system(size: DS.Font.tiny))
            Text(label).font(.system(size: DS.Font.small))
        }
        .foregroundStyle(.accent)
    }
}
