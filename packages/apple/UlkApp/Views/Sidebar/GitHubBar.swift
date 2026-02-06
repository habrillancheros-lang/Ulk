import SwiftUI

struct GitHubBar: View {
    let workingDirectory: URL
    @StateObject private var git = GitStatusModel()
    @Environment(\.colorScheme) private var colorScheme

    var body: some View {
        VStack(spacing: 6) {
            // Branch + status
            HStack(spacing: 6) {
                Image(systemName: "arrow.triangle.branch")
                    .font(.system(size: 10))
                    .foregroundColor(Nord.nord14)
                Text(git.branch.isEmpty ? "—" : git.branch)
                    .font(.system(size: 10, weight: .semibold, design: .monospaced))
                    .foregroundColor(colorScheme == .dark ? Nord.nord4 : Nord.nord0)
                    .lineLimit(1)
                Spacer()
                if git.isLoading {
                    ProgressView().controlSize(.mini)
                } else {
                    Button { git.refresh(workingDirectory) } label: {
                        Image(systemName: "arrow.clockwise").font(.system(size: 9)).foregroundColor(Nord.nord3)
                    }
                    .buttonStyle(.plain)
                }
            }

            // Stats row
            if git.hasStats {
                HStack(spacing: 10) {
                    if git.ahead > 0 {
                        statBadge("↑\(git.ahead)", color: Nord.nord14)
                    }
                    if git.behind > 0 {
                        statBadge("↓\(git.behind)", color: Nord.nord13)
                    }
                    if git.modified > 0 {
                        statBadge("M \(git.modified)", color: Nord.nord13)
                    }
                    if git.untracked > 0 {
                        statBadge("? \(git.untracked)", color: Nord.nord3)
                    }
                    Spacer()
                }
            }

            // Quick actions
            HStack(spacing: 6) {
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
        .padding(10)
        .background(colorScheme == .dark ? Nord.nord2 : Nord.nord6)
        .cornerRadius(8)
        .onAppear { git.refresh(workingDirectory) }
        .onChange(of: workingDirectory) { _, newURL in git.refresh(newURL) }
    }

    private func statBadge(_ text: String, color: Color) -> some View {
        Text(text)
            .font(.system(size: 9, weight: .medium, design: .monospaced))
            .foregroundColor(color)
    }

    private func ghButton(_ label: String, icon: String, action: @escaping () -> Void) -> some View {
        Button(action: action) {
            HStack(spacing: 3) {
                Image(systemName: icon).font(.system(size: 9))
                Text(label).font(.system(size: 9, weight: .medium))
            }
            .foregroundColor(Nord.nord9)
            .padding(.horizontal, 8).padding(.vertical, 4)
            .background(colorScheme == .dark ? Nord.nord1 : Nord.nord5)
            .cornerRadius(4)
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
            // Get current branch
            branch = await shell("git rev-parse --abbrev-ref HEAD", at: dir)
                .trimmingCharacters(in: .whitespacesAndNewlines)

            // Ahead/behind
            let ab = await shell("git rev-list --left-right --count HEAD...@{u} 2>/dev/null", at: dir)
                .trimmingCharacters(in: .whitespacesAndNewlines)
            let parts = ab.split(separator: "\t")
            ahead = parts.count >= 1 ? Int(parts[0]) ?? 0 : 0
            behind = parts.count >= 2 ? Int(parts[1]) ?? 0 : 0

            // Status counts
            let status = await shell("git status --porcelain 2>/dev/null", at: dir)
            let lines = status.components(separatedBy: "\n").filter { !$0.isEmpty }
            modified = lines.filter { $0.hasPrefix(" M") || $0.hasPrefix("M ") || $0.hasPrefix("MM") }.count
            untracked = lines.filter { $0.hasPrefix("??") }.count

            isLoading = false
        }
    }

    func runGH(_ command: String, at dir: URL) {
        Task {
            lastOutput = await shell("gh \(command)", at: dir)
        }
    }

    private func shell(_ command: String, at dir: URL) async -> String {
        await withCheckedContinuation { continuation in
            let proc = Process()
            proc.executableURL = URL(fileURLWithPath: "/bin/zsh")
            proc.arguments = ["-c", command]
            proc.currentDirectoryURL = dir
            var env = ProcessInfo.processInfo.environment
            let home = env["HOME"] ?? ""
            let extra = ["/usr/local/bin", "/opt/homebrew/bin", "\(home)/.npm-global/bin"]
            env["PATH"] = (extra + [env["PATH"] ?? "/usr/bin:/bin"]).joined(separator: ":")
            proc.environment = env
            let pipe = Pipe()
            proc.standardOutput = pipe
            proc.standardError = pipe
            proc.terminationHandler = { _ in
                let data = pipe.fileHandleForReading.readDataToEndOfFile()
                continuation.resume(returning: String(data: data, encoding: .utf8) ?? "")
            }
            do { try proc.run() }
            catch { continuation.resume(returning: "") }
        }
    }
}
