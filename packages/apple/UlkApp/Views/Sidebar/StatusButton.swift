import SwiftUI

struct StatusButton: View {
    @ObservedObject var service: ClaudeCodeService

    var body: some View {
        Button(action: handleTap) {
            HStack(spacing: 8) {
                Circle().fill(statusColor).frame(width: 8, height: 8)

                VStack(alignment: .leading, spacing: 1) {
                    Text("Claude Code")
                        .font(.system(size: 11, weight: .medium))
                    statusDetail
                }

                Spacer()

                if case .checking = service.status.state { ProgressView().controlSize(.small) }
                else if case .updating = service.status.state { ProgressView().controlSize(.small) }
                else if case .updateAvailable = service.status.state {
                    Image(systemName: "arrow.down.circle.fill").font(.caption).foregroundStyle(.yellow)
                }
            }
            .padding(.horizontal, 12).padding(.vertical, 8)
            .background(.quinary)
            .cornerRadius(6)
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
                .font(.system(size: 9)).foregroundStyle(.secondary)
        case .installed:
            Text("v\(service.status.currentVersion ?? "?")")
                .font(.system(size: 9, design: .monospaced)).foregroundStyle(.green)
        case .updateAvailable:
            HStack(spacing: 4) {
                Text("v\(service.status.currentVersion ?? "?")").strikethrough()
                Text("->")
                Text("v\(service.status.latestVersion ?? "?")")
            }
            .font(.system(size: 9, design: .monospaced)).foregroundStyle(.yellow)
        case .notInstalled:
            Text("Not installed").font(.system(size: 9)).foregroundStyle(.red)
        case .error(let msg):
            Text(msg).font(.system(size: 9)).foregroundStyle(.red).lineLimit(1)
        case .unknown:
            Text("Click to check").font(.system(size: 9)).foregroundStyle(.secondary)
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
