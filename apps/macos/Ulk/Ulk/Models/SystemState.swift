import Foundation
import Combine

@MainActor
final class SystemState: ObservableObject {
    enum Phase: Equatable {
        case loading
        case needsInstall
        case ready
    }

    @Published var phase: Phase = .loading
    @Published var snapshot: SystemSnapshot?
    @Published var lastError: String?

    private let bridge = UlkBridge.shared

    func refresh() async {
        phase = .loading
        do {
            let snap = try await bridge.detectInstall()
            self.snapshot = snap
            self.phase = snap.installed ? .ready : .needsInstall
        } catch {
            self.lastError = error.localizedDescription
            self.phase = .needsInstall
        }
    }

    func reload() async { await refresh() }

    /// Removes a skill via UlkBridge and reloads the snapshot.
    /// Returns true if removed, false if absent (no-op).
    func removeSkill(_ skill: InstalledSkill) async throws -> Bool {
        let removed = try await bridge.removeSkill(named: skill.name)
        await refresh()
        if removed {
            await AppNotifications.notify(
                title: "Skill removed",
                body: "\(skill.name) was deleted from ~/.claude/skills/."
            )
        }
        return removed
    }

    /// Removes an MCP server via `claude mcp remove`.
    func removeMCP(_ mcp: InstalledMCP) async throws {
        try await bridge.removeMCP(named: mcp.name)
        await refresh()
        await AppNotifications.notify(
            title: "MCP server removed",
            body: "\(mcp.name) was removed from your Claude config."
        )
    }

    /// Installs a CLI tool via its registered package-manager command.
    /// Streams logs back via the closure so callers can show them.
    func installCLI(named name: String, command: String,
                    onLog: @escaping (String) -> Void) async throws {
        for try await line in await bridge.installCLI(command: command) {
            onLog(line)
        }
        await refresh()
        await AppNotifications.notify(
            title: "CLI installed",
            body: "\(name) is now available."
        )
    }
}

struct SystemSnapshot: Codable, Equatable {
    var installed: Bool
    var ulkBinaryPath: String?
    var version: String?
    var claudeHome: String                 // ~/.claude
    var skillsInstalled: [InstalledSkill]
    var mcpsConfigured: [InstalledMCP]
    var clisDetected: [DetectedCLI]
    var configFlags: [String: Bool]        // --with-* flags from state.json modules map
    var statusReport: StatusReport?        // raw `ulk status --json` payload
    var lastChecked: Date

    static let empty = SystemSnapshot(
        installed: false,
        ulkBinaryPath: nil,
        version: nil,
        claudeHome: NSString(string: "~/.claude").expandingTildeInPath,
        skillsInstalled: [],
        mcpsConfigured: [],
        clisDetected: [],
        configFlags: [:],
        statusReport: nil,
        lastChecked: Date()
    )
}

struct InstalledSkill: Codable, Equatable, Identifiable {
    var id: String { name }
    let name: String
    let path: String
    let bundled: Bool
    let version: String?
}

struct InstalledMCP: Codable, Equatable, Identifiable {
    var id: String { name }
    let name: String
    let scope: String       // "user" | "project"
    let transport: String   // "http" | "stdio" | "sse"
    let enabled: Bool
}

struct DetectedCLI: Codable, Equatable, Identifiable {
    var id: String { name }
    let name: String
    let priority: String    // "required" | "recommended" | "optional"
    let installed: Bool
    let installedVersion: String?
    let latestVersion: String?
    var hasUpdate: Bool {
        guard let installed = installedVersion, let latest = latestVersion else { return false }
        return installed != latest
    }
}
