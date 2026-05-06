import Foundation

enum BridgeError: LocalizedError {
    case binaryNotFound
    case nonZeroExit(code: Int32, stderr: String)
    case decodingFailed(String)

    var errorDescription: String? {
        switch self {
        case .binaryNotFound:
            return "ulk binary not found. Set ULK_REPO_PATH or run install."
        case .nonZeroExit(let code, let stderr):
            return "ulk exited with code \(code): \(stderr)"
        case .decodingFailed(let msg):
            return "Decoding failed: \(msg)"
        }
    }
}

/// Wraps the Go `ulk` CLI. Single source of truth — no duplication of install logic in Swift.
actor UlkBridge {
    static let shared = UlkBridge()

    private var cachedBinaryPath: String?

    // MARK: - Binary discovery

    func resolveBinary() throws -> String {
        if let cached = cachedBinaryPath, FileManager.default.isExecutableFile(atPath: cached) {
            return cached
        }
        let candidates = [
            (NSString(string: "~/.ulk/bin/ulk").expandingTildeInPath),
            "/usr/local/bin/ulk",
            "/opt/homebrew/bin/ulk",
            ProcessInfo.processInfo.environment["ULK_REPO_PATH"].map { "\($0)/bin/ulk" } ?? "",
        ].filter { !$0.isEmpty }

        for path in candidates where FileManager.default.isExecutableFile(atPath: path) {
            cachedBinaryPath = path
            return path
        }

        if let onPath = which("ulk") {
            cachedBinaryPath = onPath
            return onPath
        }
        throw BridgeError.binaryNotFound
    }

    // MARK: - Detection

    func detectInstall() async throws -> SystemSnapshot {
        var snap = SystemSnapshot.empty
        let claudeHome = NSString(string: "~/.claude").expandingTildeInPath
        snap.claudeHome = claudeHome
        snap.installed = FileManager.default.fileExists(atPath: "\(claudeHome)/agents")

        if let path = try? resolveBinary() {
            snap.ulkBinaryPath = path
            snap.version = (try? await runCapturing(args: ["--version"]))?
                .trimmingCharacters(in: .whitespacesAndNewlines)
        }
        snap.skillsInstalled = scanSkills(claudeHome: claudeHome)
        snap.lastChecked = Date()
        return snap
    }

    // MARK: - Streaming commands

    /// Run ulk install with the chosen options. Streams stdout+stderr line by line.
    func install(options: [InstallOption]) -> AsyncThrowingStream<String, Error> {
        let flags = options.map(\.flag)
        return stream(args: ["install"] + flags)
    }

    func selfUpdate() -> AsyncThrowingStream<String, Error> {
        stream(args: ["self-update"])
    }

    func uninstall() -> AsyncThrowingStream<String, Error> {
        stream(args: ["uninstall"])
    }

    func doctor() -> AsyncThrowingStream<String, Error> {
        stream(args: ["doctor"])
    }

    // MARK: - Internal

    private func stream(args: [String]) -> AsyncThrowingStream<String, Error> {
        AsyncThrowingStream { continuation in
            Task.detached { [weak self] in
                guard let self else {
                    continuation.finish(throwing: BridgeError.binaryNotFound)
                    return
                }
                do {
                    let binary = try await self.resolveBinary()
                    let proc = Process()
                    proc.executableURL = URL(fileURLWithPath: binary)
                    proc.arguments = args

                    let pipe = Pipe()
                    proc.standardOutput = pipe
                    proc.standardError = pipe

                    pipe.fileHandleForReading.readabilityHandler = { handle in
                        let data = handle.availableData
                        guard !data.isEmpty, let text = String(data: data, encoding: .utf8) else { return }
                        text.split(whereSeparator: \.isNewline).forEach {
                            continuation.yield(String($0))
                        }
                    }

                    try proc.run()
                    proc.waitUntilExit()
                    pipe.fileHandleForReading.readabilityHandler = nil

                    if proc.terminationStatus == 0 {
                        continuation.finish()
                    } else {
                        continuation.finish(throwing: BridgeError.nonZeroExit(
                            code: proc.terminationStatus,
                            stderr: ""
                        ))
                    }
                } catch {
                    continuation.finish(throwing: error)
                }
            }
        }
    }

    private func runCapturing(args: [String]) async throws -> String {
        let binary = try resolveBinary()
        let proc = Process()
        proc.executableURL = URL(fileURLWithPath: binary)
        proc.arguments = args
        let out = Pipe()
        let err = Pipe()
        proc.standardOutput = out
        proc.standardError = err
        try proc.run()
        proc.waitUntilExit()
        let data = out.fileHandleForReading.readDataToEndOfFile()
        let stderr = String(data: err.fileHandleForReading.readDataToEndOfFile(), encoding: .utf8) ?? ""
        if proc.terminationStatus != 0 {
            throw BridgeError.nonZeroExit(code: proc.terminationStatus, stderr: stderr)
        }
        return String(data: data, encoding: .utf8) ?? ""
    }

    // MARK: - Filesystem scans (no CLI needed)

    private nonisolated func scanSkills(claudeHome: String) -> [InstalledSkill] {
        let skillsDir = "\(claudeHome)/skills"
        guard let entries = try? FileManager.default.contentsOfDirectory(atPath: skillsDir) else {
            return []
        }
        return entries.sorted().map { name in
            InstalledSkill(
                name: name,
                path: "\(skillsDir)/\(name)",
                bundled: name.hasPrefix("figma-") || name.hasPrefix("swift-")
                    || name.hasPrefix("flutter-") || name.hasPrefix("kepano-")
                    || ["context-audit", "symbols", "architecture-diagram"].contains(name),
                version: nil
            )
        }
    }

    private nonisolated func which(_ tool: String) -> String? {
        let proc = Process()
        proc.executableURL = URL(fileURLWithPath: "/usr/bin/which")
        proc.arguments = [tool]
        let pipe = Pipe()
        proc.standardOutput = pipe
        proc.standardError = Pipe()
        do { try proc.run() } catch { return nil }
        proc.waitUntilExit()
        let data = pipe.fileHandleForReading.readDataToEndOfFile()
        let path = String(data: data, encoding: .utf8)?.trimmingCharacters(in: .whitespacesAndNewlines)
        return (path?.isEmpty ?? true) ? nil : path
    }
}
