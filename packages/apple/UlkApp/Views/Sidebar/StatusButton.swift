import SwiftUI

/// Button that shows Claude Code installation status and triggers check/update.
struct StatusButton: View {
    @ObservedObject var viewModel: StatusViewModel

    @Environment(\.colorScheme) private var colorScheme

    var body: some View {
        Button(action: handleTap) {
            HStack(spacing: 8) {
                statusIndicator

                VStack(alignment: .leading, spacing: 1) {
                    Text("Claude Code")
                        .font(.system(size: 11, weight: .medium))
                        .foregroundColor(colorScheme == .dark ? Nord.nord4 : Nord.nord1)

                    statusDetail
                }

                Spacer()

                if viewModel.status.state == .checking || viewModel.isUpdating {
                    ProgressView()
                        .controlSize(.small)
                } else if viewModel.status.state == .updateAvailable {
                    Image(systemName: "arrow.down.circle.fill")
                        .font(.caption)
                        .foregroundColor(Nord.nord13)
                }
            }
            .padding(.horizontal, 12)
            .padding(.vertical, 8)
            .background(colorScheme == .dark ? Nord.nord2 : Nord.nord6)
            .cornerRadius(6)
        }
        .buttonStyle(.plain)
        .onAppear {
            viewModel.check()
        }
    }

    // MARK: - Status Indicator

    private var statusIndicator: some View {
        Circle()
            .fill(statusColor)
            .frame(width: 8, height: 8)
    }

    private var statusColor: Color {
        switch viewModel.status.state {
        case .installed: return Nord.nord14
        case .updateAvailable: return Nord.nord13
        case .notInstalled: return Nord.nord11
        case .error: return Nord.nord11
        case .checking, .unknown: return Nord.nord3
        }
    }

    // MARK: - Detail Text

    private var statusDetail: some View {
        Group {
            switch viewModel.status.state {
            case .checking:
                Text("Checking...")
                    .font(.system(size: 9))
                    .foregroundColor(Nord.nord3)
            case .installed:
                Text("v\(viewModel.status.currentVersion ?? "?")")
                    .font(.system(size: 9, design: .monospaced))
                    .foregroundColor(Nord.nord14)
            case .updateAvailable:
                HStack(spacing: 4) {
                    Text("v\(viewModel.status.currentVersion ?? "?")")
                        .strikethrough()
                    Text("→")
                    Text("v\(viewModel.status.latestVersion ?? "?")")
                }
                .font(.system(size: 9, design: .monospaced))
                .foregroundColor(Nord.nord13)
            case .notInstalled:
                Text("Not installed")
                    .font(.system(size: 9))
                    .foregroundColor(Nord.nord11)
            case .error(let msg):
                Text(msg)
                    .font(.system(size: 9))
                    .foregroundColor(Nord.nord11)
                    .lineLimit(1)
            case .unknown:
                Text("Click to check")
                    .font(.system(size: 9))
                    .foregroundColor(Nord.nord3)
            }
        }
    }

    // MARK: - Action

    private func handleTap() {
        switch viewModel.status.state {
        case .updateAvailable:
            viewModel.update()
        default:
            viewModel.check()
        }
    }
}
