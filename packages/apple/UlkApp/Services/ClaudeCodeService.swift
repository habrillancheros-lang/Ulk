import Foundation

/// Service for interacting with the Claude Code CLI.
@MainActor
final class ClaudeCodeService: ObservableObject {

    // MARK: - Status

    struct Status: Equatable {
        var state: State = .unknown
        var currentVersion: String?
        var latestVersion: String?
        var binaryPath: String?

        enum State: Equatable {
            case unknown, checking, installed, notInstalled, updateAvailable, updating
            case error(String)
        }
    }

    @Published var status = Status()

    private var process: Process?

    // MARK: - Status & Updates

    func checkStatus() async {
        status.state = .checking

        // Check custom binary path from Settings first
        let customPath = UserDefaults.standard.string(forKey: "claudeBinaryPath") ?? ""
        if let path = !customPath.isEmpty ? customPath : await findBinary() {
            status.binaryPath = path
            if let version = await getVersion(binaryPath: path) {
                status.currentVersion = version
                status.state = .installed
            } else {
                status.state = .error("Could not determine version")
            }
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

    func updateClaudeCode() async {
        status.state = .updating
        let result = await runBatch("/usr/bin/env", arguments: ["npm", "install", "-g", "@anthropic-ai/claude-code"])
        if result.exitCode == 0 {
            await checkStatus()
        } else {
            status.state = .error("Update failed")
        }
    }

    // MARK: - Chat Session

    func sendMessage(
        _ message: String,
        workingDirectory: URL,
        onOutput: @escaping @Sendable (String) -> Void
    ) async -> Int32 {
        let binary = status.binaryPath ?? "claude"
        return await runStreaming(binary, arguments: ["--print", message], workingDirectory: workingDirectory, onOutput: onOutput)
    }

    func cancelCurrentProcess() {
        process?.terminate()
        process = nil
    }

    // MARK: - Terminal

    func openTerminal(at directory: URL) {
        let escaped = directory.path.replacingOccurrences(of: "'", with: "'\\''")
        let script = "tell application \"Terminal\"\ndo script \"cd '\(escaped)'\"\nactivate\nend tell"
        let proc = Process()
        proc.executableURL = URL(fileURLWithPath: "/usr/bin/osascript")
        proc.arguments = ["-e", script]
        try? proc.run()
    }

    // MARK: - Private

    private func findBinary() async -> String? {
        let r = await runBatch("/usr/bin/which", arguments: ["claude"])
        let path = r.output.trimmingCharacters(in: .whitespacesAndNewlines)
        return r.exitCode == 0 && !path.isEmpty ? path : nil
    }

    private func getVersion(binaryPath: String) async -> String? {
        let r = await runBatch(binaryPath, arguments: ["--version"])
        let v = r.output.trimmingCharacters(in: .whitespacesAndNewlines)
        return r.exitCode == 0 && !v.isEmpty ? v : nil
    }

    private func fetchLatestVersion() async -> String? {
        let r = await runBatch("/usr/bin/env", arguments: ["npm", "view", "@anthropic-ai/claude-code", "version"])
        let v = r.output.trimmingCharacters(in: .whitespacesAndNewlines)
        return r.exitCode == 0 && !v.isEmpty ? v : nil
    }

    private func makeProcess(_ executable: String, arguments: [String], workingDirectory: URL? = nil) -> Process {
        let proc = Process()
        proc.executableURL = URL(fileURLWithPath: executable)
        proc.arguments = arguments
        proc.currentDirectoryURL = workingDirectory
        var env = ProcessInfo.processInfo.environment
        let home = env["HOME"] ?? ""
        let extra = ["/usr/local/bin", "/opt/homebrew/bin", "\(home)/.npm-global/bin"]
        env["PATH"] = (extra + [env["PATH"] ?? "/usr/bin:/bin"]).joined(separator: ":")
        proc.environment = env
        return proc
    }

    /// Batch mode: collect all output at termination (no data race).
    private func runBatch(_ executable: String, arguments: [String]) async -> (output: String, exitCode: Int32) {
        await withCheckedContinuation { continuation in
            let proc = makeProcess(executable, arguments: arguments)
            let pipe = Pipe()
            proc.standardOutput = pipe
            proc.standardError = pipe
            proc.terminationHandler = { _ in
                let data = pipe.fileHandleForReading.readDataToEndOfFile()
                let output = String(data: data, encoding: .utf8) ?? ""
                continuation.resume(returning: (output, proc.terminationStatus))
            }
            do { try proc.run() }
            catch { continuation.resume(returning: (error.localizedDescription, -1)) }
        }
    }

    /// Streaming mode: forward chunks via callback, don't track output internally.
    private func runStreaming(
        _ executable: String,
        arguments: [String],
        workingDirectory: URL,
        onOutput: @escaping @Sendable (String) -> Void
    ) async -> Int32 {
        await withCheckedContinuation { continuation in
            let proc = makeProcess(executable, arguments: arguments, workingDirectory: workingDirectory)
            let pipe = Pipe()
            proc.standardOutput = pipe
            proc.standardError = pipe

            pipe.fileHandleForReading.readabilityHandler = { handle in
                let data = handle.availableData
                guard !data.isEmpty, let str = String(data: data, encoding: .utf8) else { return }
                onOutput(str)
            }

            proc.terminationHandler = { _ in
                pipe.fileHandleForReading.readabilityHandler = nil
                continuation.resume(returning: proc.terminationStatus)
            }

            do {
                try proc.run()
                self.process = proc
            } catch {
                continuation.resume(returning: -1)
            }
        }
    }
}
