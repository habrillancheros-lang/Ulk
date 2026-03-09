import SwiftUI

struct GitHubBar: View {
    let workingDirectory: URL
    @StateObject private var git = GitStatusModel()

    var body: some View {
        VStack(spacing: DS.Spacing.xs) {
            // Branch + status
            HStack(spacing: DS.Spacing.xs) {
                Image(systemName: "arrow.triangle.branch")
                    .font(.system(size: DS.Icon.tiny))
                    .foregroundStyle(.green)
                Text(git.branch.isEmpty ? "\u{2014}" : git.branch)
                    .font(.system(size: DS.Font.small, weight: .semibold, design: .monospaced))
                    .lineLimit(1)
                Spacer()
                if git.isLoading {
                    ProgressView().controlSize(.mini)
                } else {
                    Button { git.refresh(workingDirectory) } label: {
                        Image(systemName: "arrow.clockwise")
                            .font(.system(size: DS.Font.tiny))
                            .foregroundStyle(.tertiary)
                    }
                    .buttonStyle(.plain)
                }
            }

            // Stats row
            if git.hasStats {
                HStack(spacing: DS.Spacing.sm) {
                    if git.ahead > 0 { statBadge("\u{2191}\(git.ahead)", color: .green) }
                    if git.behind > 0 { statBadge("\u{2193}\(git.behind)", color: .yellow) }
                    if git.modified > 0 { statBadge("M \(git.modified)", color: .yellow) }
                    if git.untracked > 0 { statBadge("? \(git.untracked)", color: .secondary) }
                    Spacer()
                }
            }

            // Quick actions
            HStack(spacing: DS.Spacing.xs) {
                ghButton("Issues", icon: "exclamationmark.circle") {
                    git.runGH("issue list", at: workingDirectory)
                }
                ghButton("PRs", icon: "arrow.triangle.pull") {
                    git.runGH("pr list", at: workingDirectory)
                }
                ghButton("PR", icon: "plus.circle") {
                    git.runGH("pr create --web", at: workingDirectory)
                }
                Spacer()
            }
        }
        .padding(DS.Spacing.sm)
        .background(.quinary)
        .cornerRadius(DS.Radius.lg)
        .onAppear { git.refresh(workingDirectory) }
        .onChange(of: workingDirectory) { _, newURL in git.refresh(newURL) }
    }

    private func statBadge(_ text: String, color: Color) -> some View {
        Text(text)
            .font(.system(size: DS.Font.tiny, weight: .medium, design: .monospaced))
            .foregroundStyle(color)
    }

    private func ghButton(_ label: String, icon: String, action: @escaping () -> Void) -> some View {
        Button(action: action) {
            HStack(spacing: DS.Spacing.xs) {
                Image(systemName: icon).font(.system(size: DS.Font.tiny))
                Text(label).font(.system(size: DS.Font.tiny, weight: .medium))
            }
            .foregroundStyle(Color.accentColor)
            .padding(.horizontal, DS.Spacing.sm)
            .padding(.vertical, DS.Spacing.xs)
            .background(.quaternary)
            .cornerRadius(DS.Radius.sm)
        }
        .buttonStyle(.plain)
    }
}

// MARK: - Git Status Model

@MainActor
final class GitStatusModel: ObservableObject {
    @Published var branch: String = ""
    @Published var ahead: Int = 0
    @Published var behind: Int = 0
    @Published var modified: Int = 0
    @Published var untracked: Int = 0
    @Published var isLoading: Bool = false
    @Published var lastOutput: String = ""

    var hasStats: Bool { ahead > 0 || behind > 0 || modified > 0 || untracked > 0 }

    func refresh(_ dir: URL) {
        isLoading = true
        Task {
            branch = await shell("git rev-parse --abbrev-ref HEAD", at: dir)
                .trimmingCharacters(in: .whitespacesAndNewlines)

            let ab = await shell("git rev-list --left-right --count HEAD...@{u} 2>/dev/null", at: dir)
                .trimmingCharacters(in: .whitespacesAndNewlines)
            let parts = ab.split(separator: "\t")
            ahead = parts.count >= 1 ? Int(parts[0]) ?? 0 : 0
            behind = parts.count >= 2 ? Int(parts[1]) ?? 0 : 0

            let status = await shell("git status --porcelain 2>/dev/null", at: dir)
            let lines = status.components(separatedBy: "\n").filter { !$0.isEmpty }
            modified = lines.filter { $0.hasPrefix(" M") || $0.hasPrefix("M ") || $0.hasPrefix("MM") }.count
            untracked = lines.filter { $0.hasPrefix("??") }.count

            isLoading = false
        }
    }

    func runGH(_ command: String, at dir: URL) {
        let args = command.split(separator: " ").map(String.init)
        Task {
            lastOutput = (await ShellExecutor.runDirect(
                AppConstants.Process.envPath,
                arguments: ["gh"] + args,
                at: dir
            )).output
        }
    }

    private func shell(_ command: String, at dir: URL) async -> String {
        (await ShellExecutor.run(command, at: dir)).output
    }
}
