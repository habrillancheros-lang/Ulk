import SwiftUI

struct WelcomeView: View {
    var body: some View {
        VStack(alignment: .leading, spacing: 24) {
            Text("Ulk is an AI-assisted development toolkit — a monorepo of 85 specialized agents for Claude Code, plus the CLIs, MCPs and skills they need.")
                .font(.title3)
                .foregroundStyle(.secondary)

            Grid(alignment: .leading, horizontalSpacing: 24, verticalSpacing: 16) {
                GridRow {
                    Feature(icon: "brain.head.profile", title: "85 agents",
                            text: "From Bruce (orchestrator) to ED-209 (security audit). One CLI: ulk:bruce.")
                    Feature(icon: "checklist", title: "Pre-vetted toolchain",
                            text: "Required CLIs (rtk, pandoc, defuddle, …) and skills installed and kept in sync.")
                }
                GridRow {
                    Feature(icon: "shield.lefthalf.filled", title: "Audit trail",
                            text: "Optional accountability log of every Edit/Write/Bash mutation.")
                    Feature(icon: "arrow.triangle.2.circlepath", title: "Auto-update",
                            text: "Framework, skills and CLIs stay current — you stay in flow.")
                }
            }
            Spacer()
            Text("This installer wraps the same `ulk install` you'd run in the terminal — all changes happen in `~/.claude` and `~/.ulk`.")
                .font(.footnote)
                .foregroundStyle(.tertiary)
        }
    }
}

private struct Feature: View {
    let icon: String
    let title: String
    let text: String
    var body: some View {
        HStack(alignment: .top, spacing: 12) {
            Image(systemName: icon)
                .font(.title2)
                .foregroundStyle(.tint)
                .frame(width: 28)
            VStack(alignment: .leading, spacing: 2) {
                Text(title).font(.headline)
                Text(text).font(.callout).foregroundStyle(.secondary)
            }
        }
    }
}
