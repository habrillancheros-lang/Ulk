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
}

struct SystemSnapshot: Codable, Equatable {
    var installed: Bool
    var ulkBinaryPath: String?
    var version: String?
    var claudeHome: String                 // ~/.claude
    var skillsInstalled: [InstalledSkill]
    var mcpsConfigured: [InstalledMCP]
    var clisDetected: [DetectedCLI]
    var configFlags: [String: Bool]        // --with-* flags inferred from settings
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
