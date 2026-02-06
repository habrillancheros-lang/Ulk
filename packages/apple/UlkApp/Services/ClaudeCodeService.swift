import Foundation
import Combine

/// Service for interacting with the Claude Code CLI (`claude`).
@MainActor
final class ClaudeCodeService: ObservableObject {

    @Published var status: ClaudeCodeStatus = .initial
    @Published var isSessionActive: Bool = false

    private var process: Process?
    private var outputPipe: Pipe?

    // MARK: - Status & Updates

    /// Check if Claude Code CLI is installed and get version info.
    func checkStatus() async {
        status.state = .checking

        // Locate binary
        if let path = await findBinary() {
            status.binaryPath = path

            // Get current version
            if let version = await getVersion(binaryPath: path) {
                status.currentVersion = version
                status.state = .installed
            } else {
                status.state = .error("Could not determine version")
            }

            // Check for updates (npm registry)
            if let latest = await fetchLatestVersion() {
                status.latestVersion = latest
                if let current = status.currentVersion, current != latest {
                    status.state = .updateAvailable
                }
            }
        } else {
            status.state = .notInstalled
        }
    }

    /// Attempt to update Claude Code via npm.
    func updateClaudeCode() async -> Bool {
        let result = await runCommand("/usr/bin/env", arguments: ["npm", "install", "-g", "@anthropic-ai/claude-code"])
        if result.exitCode == 0 {
            await checkStatus()
            return true
        }
        return false
    }

    // MARK: - Chat Session

    /// Send a message to Claude Code in interactive mode and stream the response.
    func sendMessage(
        _ message: String,
        workingDirectory: URL,
        onOutput: @escaping (String) -> Void
    ) async -> Int32 {
        let result = await runCommand(
            status.binaryPath ?? "claude",
            arguments: ["--print", message],
            workingDirectory: workingDirectory,
            onOutput: onOutput
        )
        return result.exitCode
    }

    /// Send a slash command (agent invocation).
    func invokeAgent(
        _ agent: Agent,
        workingDirectory: URL,
        onOutput: @escaping (String) -> Void
    ) async -> Int32 {
        let prompt = agent.slashCommand
        return await sendMessage(prompt, workingDirectory: workingDirectory, onOutput: onOutput)
    }

    /// Cancel the current running process.
    func cancelCurrentProcess() {
        process?.terminate()
        process = nil
        isSessionActive = false
    }

    // MARK: - Terminal

    /// Launch a new Terminal.app window at the given directory.
    func openTerminal(at directory: URL) {
        let script = """
        tell application "Terminal"
            do script "cd \(directory.path.shellEscaped)"
            activate
        end tell
        """
        let proc = Process()
        proc.executableURL = URL(fileURLWithPath: "/usr/bin/osascript")
        proc.arguments = ["-e", script]
        try? proc.run()
    }

    // MARK: - Private Helpers

    private func findBinary() async -> String? {
        let result = await runCommand("/usr/bin/which", arguments: ["claude"])
        let path = result.output.trimmingCharacters(in: .whitespacesAndNewlines)
        return result.exitCode == 0 && !path.isEmpty ? path : nil
    }

    private func getVersion(binaryPath: String) async -> String? {
        let result = await runCommand(binaryPath, arguments: ["--version"])
        let version = result.output.trimmingCharacters(in: .whitespacesAndNewlines)
        return result.exitCode == 0 && !version.isEmpty ? version : nil
    }

    private func fetchLatestVersion() async -> String? {
        let result = await runCommand("/usr/bin/env", arguments: ["npm", "view", "@anthropic-ai/claude-code", "version"])
        let version = result.output.trimmingCharacters(in: .whitespacesAndNewlines)
        return result.exitCode == 0 && !version.isEmpty ? version : nil
    }

    private struct CommandResult {
        let output: String
        let exitCode: Int32
    }

    private func runCommand(
        _ executable: String,
        arguments: [String],
        workingDirectory: URL? = nil,
        onOutput: ((String) -> Void)? = nil
    ) async -> CommandResult {
        await withCheckedContinuation { continuation in
            let proc = Process()
            proc.executableURL = URL(fileURLWithPath: executable)
            proc.arguments = arguments
            if let dir = workingDirectory {
                proc.currentDirectoryURL = dir
            }

            // Inherit user environment for PATH, etc.
            var env = ProcessInfo.processInfo.environment
            // Ensure common paths are included
            let extraPaths = ["/usr/local/bin", "/opt/homebrew/bin", "\(env["HOME"] ?? "")/bin", "\(env["HOME"] ?? "")/.npm-global/bin"]
            let existingPath = env["PATH"] ?? "/usr/bin:/bin"
            env["PATH"] = (extraPaths + [existingPath]).joined(separator: ":")
            proc.environment = env

            let pipe = Pipe()
            proc.standardOutput = pipe
            proc.standardError = pipe

            var output = ""

            pipe.fileHandleForReading.readabilityHandler = { handle in
                let data = handle.availableData
                guard !data.isEmpty, let str = String(data: data, encoding: .utf8) else { return }
                output += str
                onOutput?(str)
            }

            proc.terminationHandler = { _ in
                pipe.fileHandleForReading.readabilityHandler = nil
                // Read any remaining data
                let remaining = pipe.fileHandleForReading.readDataToEndOfFile()
                if let str = String(data: remaining, encoding: .utf8), !str.isEmpty {
                    output += str
                    onOutput?(str)
                }
                continuation.resume(returning: CommandResult(output: output, exitCode: proc.terminationStatus))
            }

            do {
                try proc.run()
                self.process = proc
                self.isSessionActive = true
            } catch {
                continuation.resume(returning: CommandResult(output: error.localizedDescription, exitCode: -1))
            }
        }
    }
}

// MARK: - String Extension

private extension String {
    /// Shell-escape a string for use in AppleScript/shell commands.
    var shellEscaped: String {
        "'" + replacingOccurrences(of: "'", with: "'\\''") + "'"
    }
}
