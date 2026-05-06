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

        // Prefer typed status report when CLI is available — falls back to a
        // plain filesystem check if ulk binary isn't on disk yet (first run).
        if let path = try? resolveBinary() {
            snap.ulkBinaryPath = path
            if let report = try? await self.status() {
                snap.installed = report.installed
                snap.version = report.version
                snap.statusReport = report
                snap.configFlags = report.modules ?? [:]
            } else {
                snap.installed = FileManager.default.fileExists(atPath: "\(claudeHome)/agents")
            }
        } else {
            snap.installed = FileManager.default.fileExists(atPath: "\(claudeHome)/agents")
        }

        snap.skillsInstalled = scanSkills(claudeHome: claudeHome)
        snap.mcpsConfigured = await listMCPs()
        snap.lastChecked = Date()
        return snap
    }

    // MARK: - Typed JSON queries
    //
    // Contract enforced by framework/cli/cmd/json_contract_test.go.

    /// `ulk status --json` → typed `StatusReport`.
    func status() async throws -> StatusReport {
        let raw = try await runCapturing(args: ["status", "--json"])
        return try decodeJSON(raw, as: StatusReport.self, source: "status --json")
    }

    /// `ulk doctor --json` → typed `DoctorReport`. Note: doctor exits non-zero
    /// when issues exist, but stdout JSON is still emitted — we treat that as
    /// a *valid* result, not an error.
    func doctorReport() async throws -> DoctorReport {
        let raw = try await runCapturing(args: ["doctor", "--json"], allowNonZeroExit: true)
        return try decodeJSON(raw, as: DoctorReport.self, source: "doctor --json")
    }

    /// `ulk check --json` → typed `CheckReport`.
    func check() async throws -> CheckReport {
        let raw = try await runCapturing(args: ["check", "--json"])
        return try decodeJSON(raw, as: CheckReport.self, source: "check --json")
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

    /// Streaming `ulk doctor` (text output). Use `doctorReport()` for typed access.
    func doctor() -> AsyncThrowingStream<String, Error> {
        stream(args: ["doctor"])
    }

    // MARK: - MCP servers (claude CLI)

    /// `claude mcp list` parses the human output of the official Claude CLI.
    /// Each non-empty line is a server entry: "<name>: <command-or-url>".
    /// Returns an empty list if `claude` is not installed or no MCPs configured.
    func listMCPs() async -> [InstalledMCP] {
        guard let claude = claudeBinary() else { return [] }
        let proc = Process()
        proc.executableURL = URL(fileURLWithPath: claude)
        proc.arguments = ["mcp", "list"]
        let out = Pipe()
        proc.standardOutput = out
        proc.standardError = Pipe()
        do { try proc.run() } catch { return [] }
        proc.waitUntilExit()
        guard proc.terminationStatus == 0,
              let raw = String(data: out.fileHandleForReading.readDataToEndOfFile(), encoding: .utf8)
        else { return [] }

        var servers: [InstalledMCP] = []
        for line in raw.split(whereSeparator: \.isNewline) {
            let s = String(line).trimmingCharacters(in: .whitespaces)
            guard !s.isEmpty, !s.hasPrefix("Configured MCP"), !s.hasPrefix("No MCP") else { continue }
            let parts = s.split(separator: ":", maxSplits: 1)
            let name = String(parts[0]).trimmingCharacters(in: .whitespaces)
            let detail = parts.count > 1 ? String(parts[1]).trimmingCharacters(in: .whitespaces) : ""
            servers.append(InstalledMCP(
                name: name,
                scope: "user",
                transport: detail.hasPrefix("http") ? "http" : "stdio",
                enabled: true
            ))
        }
        return servers
    }

    /// `claude mcp remove <name> --scope user`. Returns true on success.
    func removeMCP(named name: String) async throws {
        guard let claude = claudeBinary() else {
            throw BridgeError.binaryNotFound
        }
        let proc = Process()
        proc.executableURL = URL(fileURLWithPath: claude)
        proc.arguments = ["mcp", "remove", name, "--scope", "user"]
        let err = Pipe()
        proc.standardOutput = Pipe()
        proc.standardError = err
        try proc.run()
        proc.waitUntilExit()
        if proc.terminationStatus != 0 {
            let stderr = String(data: err.fileHandleForReading.readDataToEndOfFile(), encoding: .utf8) ?? ""
            throw BridgeError.nonZeroExit(code: proc.terminationStatus, stderr: stderr)
        }
    }

    // MARK: - CLI install (homebrew / npm / pip dispatch)

    /// Installs a CLI via the appropriate package manager based on a hint
    /// (e.g. "brew install rtk" → spawns brew). Streams package manager logs.
    func installCLI(command: String) -> AsyncThrowingStream<String, Error> {
        AsyncThrowingStream { continuation in
            let parts = command.split(separator: " ").map(String.init)
            guard let head = parts.first,
                  let exe = self.whichBinary(head)
            else {
                continuation.finish(throwing: BridgeError.binaryNotFound)
                return
            }
            let args = Array(parts.dropFirst())
            Task.detached {
                let proc = Process()
                proc.executableURL = URL(fileURLWithPath: exe)
                proc.arguments = args
                let pipe = Pipe()
                proc.standardOutput = pipe
                proc.standardError = pipe
                pipe.fileHandleForReading.readabilityHandler = { handle in
                    guard let text = String(data: handle.availableData, encoding: .utf8),
                          !text.isEmpty else { return }
                    text.split(whereSeparator: \.isNewline).forEach {
                        continuation.yield(String($0))
                    }
                }
                do {
                    try proc.run()
                    proc.waitUntilExit()
                    pipe.fileHandleForReading.readabilityHandler = nil
                    if proc.terminationStatus == 0 {
                        continuation.finish()
                    } else {
                        continuation.finish(throwing: BridgeError.nonZeroExit(
                            code: proc.terminationStatus, stderr: ""))
                    }
                } catch {
                    continuation.finish(throwing: error)
                }
            }
        }
    }

    private nonisolated func claudeBinary() -> String? {
        let candidates = [
            "/usr/local/bin/claude",
            "/opt/homebrew/bin/claude",
            NSString(string: "~/.claude/local/bin/claude").expandingTildeInPath,
        ]
        for path in candidates where FileManager.default.isExecutableFile(atPath: path) {
            return path
        }
        return which("claude")
    }

    private nonisolated func whichBinary(_ name: String) -> String? {
        if FileManager.default.isExecutableFile(atPath: "/opt/homebrew/bin/\(name)") {
            return "/opt/homebrew/bin/\(name)"
        }
        if FileManager.default.isExecutableFile(atPath: "/usr/local/bin/\(name)") {
            return "/usr/local/bin/\(name)"
        }
        return which(name)
    }

    // MARK: - Filesystem actions (no CLI needed)

    /// Removes a skill directory under `~/.claude/skills/<name>`.
    /// Returns true if the directory existed and was removed; false if absent.
    /// Throws on permission / IO failure.
    func removeSkill(named name: String) throws -> Bool {
        let safe = name.replacingOccurrences(of: "/", with: "")
        guard !safe.isEmpty, safe == name else {
            throw BridgeError.decodingFailed("invalid skill name: \(name)")
        }
        let path = NSString(string: "~/.claude/skills/\(safe)").expandingTildeInPath
        var isDir: ObjCBool = false
        guard FileManager.default.fileExists(atPath: path, isDirectory: &isDir), isDir.boolValue else {
            return false
        }
        try FileManager.default.removeItem(atPath: path)
        return true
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

    private func runCapturing(args: [String], allowNonZeroExit: Bool = false) async throws -> String {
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
        if proc.terminationStatus != 0 && !allowNonZeroExit {
            throw BridgeError.nonZeroExit(code: proc.terminationStatus, stderr: stderr)
        }
        return String(data: data, encoding: .utf8) ?? ""
    }

    private func decodeJSON<T: Decodable>(_ raw: String, as type: T.Type, source: String) throws -> T {
        guard let data = raw.data(using: .utf8) else {
            throw BridgeError.decodingFailed("\(source): empty stdout")
        }
        do {
            return try JSONDecoder().decode(T.self, from: data)
        } catch {
            throw BridgeError.decodingFailed("\(source): \(error.localizedDescription)")
        }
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
