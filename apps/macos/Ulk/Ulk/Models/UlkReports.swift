import Foundation

// Mirrors the JSON contract enforced by the Go side
// (framework/cli/cmd/json_contract_test.go).
//
// Any breaking change here MUST be coordinated with the Go test —
// otherwise the Swift app will fail to parse on the next ulk release.

// MARK: - status --json

/// Output of `ulk status --json`.
/// When ulk is not installed, only `installed=false` is populated.
struct StatusReport: Codable, Equatable {
    let installed: Bool
    let version: String?
    let commands: Int?
    let agents: Int?
    let skills: Int?
    let modules: [String: Bool]?

    var enabledModules: [String] {
        (modules ?? [:]).filter { $0.value }.keys.sorted()
    }

    static let notInstalled = StatusReport(
        installed: false, version: nil,
        commands: nil, agents: nil, skills: nil, modules: nil
    )
}

// MARK: - doctor --json

/// Output of `ulk doctor --json`. Exit code is non-zero when `fail > fixed`,
/// but the JSON is always emitted on stdout.
struct DoctorReport: Codable, Equatable {
    let pass: Int
    let fail: Int
    let fixed: Int
    let issues: [DoctorIssue]?

    var unfixed: Int { fail - fixed }
    var isHealthy: Bool { unfixed == 0 }
}

struct DoctorIssue: Codable, Equatable, Identifiable {
    let label: String
    let fixed: Bool?
    let hint: String?

    var id: String { label }
    var wasFixed: Bool { fixed ?? false }
}

// MARK: - check --json

/// Output of `ulk check --json`.
struct CheckReport: Codable, Equatable {
    let found: Int
    let total: Int
    let tools: [CheckTool]

    var missingTools: [CheckTool] { tools.filter { !$0.found } }
}

struct CheckTool: Codable, Equatable, Identifiable {
    let name: String
    let path: String?
    let found: Bool

    var id: String { name }
}
