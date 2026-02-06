import SwiftUI

struct StatusButton: View {
    @ObservedObject var service: ClaudeCodeService
    @Environment(\.colorScheme) private var colorScheme

    var body: some View {
        Button(action: handleTap) {
            HStack(spacing: 8) {
                Circle().fill(statusColor).frame(width: 8, height: 8)

                VStack(alignment: .leading, spacing: 1) {
                    Text("Claude Code")
                        .font(.system(size: 11, weight: .medium))
                        .foregroundColor(colorScheme == .dark ? Nord.nord4 : Nord.nord1)
                    statusDetail
                }

                Spacer()

                if case .checking = service.status.state { ProgressView().controlSize(.small) }
                else if case .updating = service.status.state { ProgressView().controlSize(.small) }
                else if case .updateAvailable = service.status.state {
                    Image(systemName: "arrow.down.circle.fill").font(.caption).foregroundColor(Nord.nord13)
                }
            }
            .padding(.horizontal, 12).padding(.vertical, 8)
            .background(colorScheme == .dark ? Nord.nord2 : Nord.nord6)
            .cornerRadius(6)
        }
        .buttonStyle(.plain)
        .onAppear { Task { await service.checkStatus() } }
    }

    private var statusColor: Color {
        switch service.status.state {
        case .installed: return Nord.nord14
        case .updateAvailable: return Nord.nord13
        case .notInstalled, .error: return Nord.nord11
        case .checking, .unknown, .updating: return Nord.nord3
        }
    }

    @ViewBuilder
    private var statusDetail: some View {
        switch service.status.state {
        case .checking, .updating:
            Text(service.status.state == .checking ? "Checking..." : "Updating...")
                .font(.system(size: 9)).foregroundColor(Nord.nord3)
        case .installed:
            Text("v\(service.status.currentVersion ?? "?")")
                .font(.system(size: 9, design: .monospaced)).foregroundColor(Nord.nord14)
        case .updateAvailable:
            HStack(spacing: 4) {
                Text("v\(service.status.currentVersion ?? "?")").strikethrough()
                Text("->")
                Text("v\(service.status.latestVersion ?? "?")")
            }
            .font(.system(size: 9, design: .monospaced)).foregroundColor(Nord.nord13)
        case .notInstalled:
            Text("Not installed").font(.system(size: 9)).foregroundColor(Nord.nord11)
        case .error(let msg):
            Text(msg).font(.system(size: 9)).foregroundColor(Nord.nord11).lineLimit(1)
        case .unknown:
            Text("Click to check").font(.system(size: 9)).foregroundColor(Nord.nord3)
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
