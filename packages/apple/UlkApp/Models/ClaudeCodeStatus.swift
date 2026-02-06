import Foundation

/// Represents the installation and version status of Claude Code CLI.
struct ClaudeCodeStatus: Equatable {
    var state: State
    var currentVersion: String?
    var latestVersion: String?
    var binaryPath: String?

    enum State: Equatable {
        case unknown
        case checking
        case installed
        case notInstalled
        case updateAvailable
        case error(String)
    }

    var isInstalled: Bool {
        switch state {
        case .installed, .updateAvailable:
            return true
        default:
            return false
        }
    }

    var statusLabel: String {
        switch state {
        case .unknown: return "Unknown"
        case .checking: return "Checking..."
        case .installed: return "Up to date"
        case .notInstalled: return "Not installed"
        case .updateAvailable: return "Update available"
        case .error(let msg): return "Error: \(msg)"
        }
    }

    var statusIcon: String {
        switch state {
        case .unknown: return "questionmark.circle"
        case .checking: return "arrow.clockwise"
        case .installed: return "checkmark.circle.fill"
        case .notInstalled: return "xmark.circle.fill"
        case .updateAvailable: return "arrow.up.circle.fill"
        case .error: return "exclamationmark.triangle.fill"
        }
    }

    static let initial = ClaudeCodeStatus(state: .unknown)
}
