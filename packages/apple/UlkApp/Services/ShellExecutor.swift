import Foundation

/// Shared shell execution. Used by ClaudeCodeService, GitHubBar, TerminalView.
enum ShellExecutor {

    /// Run a shell command and return output + exit code.
    static func run(_ command: String, at directory: URL? = nil) async -> (output: String, exitCode: Int32) {
        await withCheckedContinuation { continuation in
            let proc = Process()
            proc.executableURL = URL(fileURLWithPath: "/bin/zsh")
            proc.arguments = ["-c", command]
            proc.currentDirectoryURL = directory
            proc.environment = configuredEnvironment()
            let pipe = Pipe()
            proc.standardOutput = pipe
            proc.standardError = pipe
            proc.terminationHandler = { _ in
                let data = pipe.fileHandleForReading.readDataToEndOfFile()
                let output = (String(data: data, encoding: .utf8) ?? "").trimmingCharacters(in: .newlines)
                continuation.resume(returning: (output, proc.terminationStatus))
            }
            do { try proc.run() }
            catch { continuation.resume(returning: (error.localizedDescription, -1)) }
        }
    }

    /// Standard environment with Homebrew/npm paths added.
    static func configuredEnvironment() -> [String: String] {
        var env = ProcessInfo.processInfo.environment
        let home = env["HOME"] ?? FileManager.default.homeDirectoryForCurrentUser.path
        let extra = ["/usr/local/bin", "/opt/homebrew/bin", "\(home)/.npm-global/bin"]
        env["PATH"] = (extra + [env["PATH"] ?? "/usr/bin:/bin"]).joined(separator: ":")
        return env
    }
}
