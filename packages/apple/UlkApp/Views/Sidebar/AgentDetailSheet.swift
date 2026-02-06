import SwiftUI

struct AgentDetailSheet: View {
    let agent: Agent
    let onInvoke: () -> Void

    @Environment(\.dismiss) private var dismiss
    @Environment(\.colorScheme) private var colorScheme

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            // Header
            HStack(spacing: 12) {
                Image(systemName: agent.iconName)
                    .font(.system(size: 28))
                    .foregroundColor(Nord.nord8)
                    .frame(width: 44, height: 44)
                    .background(Nord.nord8.opacity(0.15))
                    .cornerRadius(10)

                VStack(alignment: .leading, spacing: 4) {
                    Text(agent.displayName)
                        .font(.system(size: 16, weight: .semibold))
                        .foregroundColor(colorScheme == .dark ? Nord.nord4 : Nord.nord0)

                    HStack(spacing: 8) {
                        modelBadge
                        categoryBadge
                    }
                }

                Spacer()

                Button { dismiss() } label: {
                    Image(systemName: "xmark.circle.fill")
                        .font(.system(size: 18))
                        .foregroundColor(Nord.nord3)
                }
                .buttonStyle(.plain)
            }
            .padding(20)

            Divider()

            // Description
            ScrollView {
                VStack(alignment: .leading, spacing: 16) {
                    Text(agent.description)
                        .font(.system(size: 13))
                        .foregroundColor(colorScheme == .dark ? Nord.nord4 : Nord.nord1)
                        .fixedSize(horizontal: false, vertical: true)

                    // Slash command
                    VStack(alignment: .leading, spacing: 6) {
                        Text("COMMAND").font(.system(size: 10, weight: .semibold)).foregroundColor(Nord.nord3)
                        Text(agent.slashCommand)
                            .font(.system(size: 12, design: .monospaced))
                            .foregroundColor(Nord.nord8)
                            .padding(8)
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .background(colorScheme == .dark ? Nord.nord0 : Nord.nord5)
                            .cornerRadius(6)
                    }

                    // Source
                    HStack(spacing: 6) {
                        Text("SOURCE").font(.system(size: 10, weight: .semibold)).foregroundColor(Nord.nord3)
                        sourceBadge
                    }
                }
                .padding(20)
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
                    HStack(spacing: 4) {
                        Image(systemName: "play.fill").font(.caption)
                        Text("Invoke Agent")
                    }
                }
                .keyboardShortcut(.return, modifiers: [])
                .buttonStyle(.borderedProminent)
                .tint(Nord.nord10)
            }
            .padding(16)
        }
        .frame(width: 420, height: 320)
        .background(colorScheme == .dark ? Nord.nord1 : Color(.windowBackgroundColor))
    }

    private var modelBadge: some View {
        Text(agent.model.displayName)
            .font(.system(size: 9, weight: .bold, design: .monospaced))
            .foregroundColor(agent.model == .opus ? Nord.nord15 : Nord.nord14)
            .padding(.horizontal, 6)
            .padding(.vertical, 2)
            .background((agent.model == .opus ? Nord.nord15 : Nord.nord14).opacity(0.15))
            .cornerRadius(4)
    }

    private var categoryBadge: some View {
        HStack(spacing: 3) {
            Image(systemName: agent.category.iconName).font(.system(size: 8))
            Text(agent.category.rawValue).font(.system(size: 9, weight: .medium))
        }
        .foregroundColor(Nord.nord3)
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
        return HStack(spacing: 4) {
            Image(systemName: icon).font(.system(size: 9))
            Text(label).font(.system(size: 10))
        }
        .foregroundColor(Nord.nord9)
    }
}
