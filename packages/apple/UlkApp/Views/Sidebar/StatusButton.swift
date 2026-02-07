import SwiftUI

struct StatusButton: View {
    @ObservedObject var service: ClaudeCodeService

    var body: some View {
        Button(action: handleTap) {
            HStack(spacing: DS.Spacing.sm) {
                Circle().fill(statusColor)
                    .frame(width: DS.Layout.statusDot, height: DS.Layout.statusDot)

                VStack(alignment: .leading, spacing: DS.Spacing.xxxs) {
                    Text("Claude Code")
                        .font(.system(size: DS.Font.caption, weight: .medium))
                    statusDetail
                }

                Spacer()

                if case .checking = service.status.state { ProgressView().controlSize(.small) }
                else if case .updating = service.status.state { ProgressView().controlSize(.small) }
                else if case .updateAvailable = service.status.state {
                    Image(systemName: "arrow.down.circle.fill")
                        .font(.system(size: DS.Font.caption))
                        .foregroundStyle(.yellow)
                }
            }
            .padding(.horizontal, DS.Spacing.md)
            .padding(.vertical, DS.Spacing.sm)
            .background(.quinary)
            .cornerRadius(DS.Radius.md)
        }
        .buttonStyle(.plain)
        .onAppear { Task { await service.checkStatus() } }
    }

    private var statusColor: Color {
        switch service.status.state {
        case .installed: return .green
        case .updateAvailable: return .yellow
        case .notInstalled, .error: return .red
        case .checking, .unknown, .updating: return .secondary
        }
    }

    @ViewBuilder
    private var statusDetail: some View {
        switch service.status.state {
        case .checking, .updating:
            Text(service.status.state == .checking ? "Checking..." : "Updating...")
                .font(.system(size: DS.Font.tiny)).foregroundStyle(.secondary)
        case .installed:
            Text("v\(service.status.currentVersion ?? "?")")
                .font(.system(size: DS.Font.tiny, design: .monospaced)).foregroundStyle(.green)
        case .updateAvailable:
            HStack(spacing: DS.Spacing.xs) {
                Text("v\(service.status.currentVersion ?? "?")").strikethrough()
                Text("->")
                Text("v\(service.status.latestVersion ?? "?")")
            }
            .font(.system(size: DS.Font.tiny, design: .monospaced)).foregroundStyle(.yellow)
        case .notInstalled:
            Text("Not installed").font(.system(size: DS.Font.tiny)).foregroundStyle(.red)
        case .error(let msg):
            Text(msg).font(.system(size: DS.Font.tiny)).foregroundStyle(.red).lineLimit(1)
        case .unknown:
            Text("Click to check").font(.system(size: DS.Font.tiny)).foregroundStyle(.secondary)
        }
    }

    private func handleTap() {
        Task {
            if case .updateAvailable = service.status.state {
                await service.updateClaudeCode()
            } else {
                await service.checkStatus()
            }
        }
    }
}
