import SwiftUI

struct TeamLauncherSheet: View {
    @ObservedObject var chatVM: ChatViewModel
    @Environment(\.dismiss) private var dismiss

    @State private var selectedTemplate: TeamTemplate?
    @State private var additionalContext: String = ""

    var body: some View {
        VStack(spacing: 0) {
            sheetHeader
            Divider()

            ScrollView {
                VStack(alignment: .leading, spacing: DS.Spacing.lg) {
                    templatesList
                    if let template = selectedTemplate {
                        templateDetail(template)
                    }
                }
                .padding(DS.Spacing.lg)
            }

            Divider()
            sheetFooter
        }
        .frame(width: DS.Layout.detailSheetWidth, height: DS.Layout.detailSheetHeight + 100)
    }

    // MARK: - Header

    private var sheetHeader: some View {
        HStack {
            Image(systemName: "person.3.fill")
                .font(.system(size: DS.Icon.medium))
                .foregroundStyle(Color.accentColor)
            Text("Launch Agent Team")
                .font(.system(size: DS.Font.title, weight: .semibold))
            Text("Beta")
                .font(.system(size: DS.Font.tiny, weight: .bold))
                .foregroundStyle(.orange)
                .padding(.horizontal, DS.Spacing.xs)
                .padding(.vertical, DS.Spacing.xxs)
                .background(.orange.opacity(0.15))
                .cornerRadius(DS.Radius.sm)
            Spacer()
            Button { dismiss() } label: {
                Image(systemName: "xmark.circle.fill")
                    .font(.system(size: DS.Icon.medium))
                    .foregroundStyle(.secondary)
            }
            .buttonStyle(.plain)
        }
        .padding(DS.Spacing.lg)
    }

    // MARK: - Templates

    private var templatesList: some View {
        VStack(alignment: .leading, spacing: DS.Spacing.sm) {
            Text("Templates")
                .font(.system(size: DS.Font.caption, weight: .semibold))
                .foregroundStyle(.secondary)
                .textCase(.uppercase)

            ForEach(TeamTemplate.templates) { template in
                templateRow(template)
            }
        }
    }

    private func templateRow(_ template: TeamTemplate) -> some View {
        Button {
            withAnimation(.easeInOut(duration: 0.2)) {
                selectedTemplate = template
            }
        } label: {
            HStack(spacing: DS.Spacing.sm) {
                Image(systemName: template.iconName)
                    .font(.system(size: DS.Icon.caption))
                    .foregroundStyle(selectedTemplate == template ? Color.accentColor : .secondary)
                    .frame(width: DS.Layout.agentIconFrame)

                VStack(alignment: .leading, spacing: DS.Spacing.xxxs) {
                    Text(template.name)
                        .font(.system(size: DS.Font.code, weight: .medium))
                        .foregroundStyle(selectedTemplate == template ? Color.accentColor : .primary)
                    Text(template.description)
                        .font(.system(size: DS.Font.small))
                        .foregroundStyle(.secondary)
                        .lineLimit(2)
                }

                Spacer()

                Text("\(template.members.count)")
                    .font(.system(size: DS.Font.tiny, weight: .bold, design: .monospaced))
                    .foregroundStyle(.secondary)
                    .padding(.horizontal, DS.Spacing.xs)
                    .padding(.vertical, DS.Spacing.xxs)
                    .background(.quaternary)
                    .cornerRadius(DS.Radius.sm)
            }
            .padding(DS.Spacing.sm)
            .background(selectedTemplate == template ? Color.accentColor.opacity(0.08) : .clear)
            .cornerRadius(DS.Radius.md)
        }
        .buttonStyle(.plain)
    }

    // MARK: - Detail

    private func templateDetail(_ template: TeamTemplate) -> some View {
        VStack(alignment: .leading, spacing: DS.Spacing.md) {
            Text("Team Members")
                .font(.system(size: DS.Font.caption, weight: .semibold))
                .foregroundStyle(.secondary)
                .textCase(.uppercase)

            ForEach(template.members, id: \.role) { member in
                HStack(spacing: DS.Spacing.sm) {
                    Image(systemName: "person.fill")
                        .font(.system(size: DS.Icon.tiny))
                        .foregroundStyle(Color.accentColor)
                    VStack(alignment: .leading, spacing: DS.Spacing.xxxs) {
                        Text(member.role)
                            .font(.system(size: DS.Font.code, weight: .medium))
                        Text(member.focus)
                            .font(.system(size: DS.Font.small))
                            .foregroundStyle(.secondary)
                    }
                    Spacer()
                }
                .padding(.vertical, DS.Spacing.xxs)
            }

            Text("Additional Context")
                .font(.system(size: DS.Font.caption, weight: .semibold))
                .foregroundStyle(.secondary)
                .textCase(.uppercase)

            TextEditor(text: $additionalContext)
                .font(.system(size: DS.Font.code))
                .frame(minHeight: 60, maxHeight: 80)
                .padding(DS.Spacing.xs)
                .background(.quinary)
                .cornerRadius(DS.Radius.md)
        }
    }

    // MARK: - Footer

    private var sheetFooter: some View {
        VStack(spacing: DS.Spacing.sm) {
            Text("Requires Agent Teams: install.sh --with-teams")
                .font(.system(size: DS.Font.tiny))
                .foregroundStyle(.secondary)

            HStack {
                Button("Cancel") { dismiss() }
                    .keyboardShortcut(.cancelAction)

                Spacer()

                Button {
                guard let template = selectedTemplate else { return }
                launchTeam(template)
                dismiss()
            } label: {
                HStack(spacing: DS.Spacing.xs) {
                    Image(systemName: "play.fill")
                        .font(.system(size: DS.Font.small))
                    Text("Launch Team")
                        .font(.system(size: DS.Font.caption, weight: .semibold))
                }
            }
            .buttonStyle(.borderedProminent)
            .disabled(selectedTemplate == nil)
            .keyboardShortcut(.defaultAction)
            }
        }
        .padding(DS.Spacing.lg)
    }

    // MARK: - Launch

    private func launchTeam(_ template: TeamTemplate) {
        let membersDescription = template.members
            .map { "- \($0.role): \($0.focus)" }
            .joined(separator: "\n")

        let prompt = """
        Create an agent team to \(template.prompt).
        \(additionalContext.isEmpty ? "" : "Context: \(additionalContext)")
        Spawn \(template.members.count) teammates:
        \(membersDescription)
        """

        chatVM.conversationTitle = "Team: \(template.name)"
        chatVM.executeQuickCommand(
            AppConstants.Teams.teamLaunched(template.name),
            command: prompt
        )
    }
}
