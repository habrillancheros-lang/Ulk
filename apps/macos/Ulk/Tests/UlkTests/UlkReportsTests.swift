import XCTest
@testable import UlkCore

final class UlkReportsTests: XCTestCase {

    // MARK: - status --json

    func testStatusReportNotInstalled() throws {
        let json = #"{"installed": false}"#.data(using: .utf8)!
        let report = try JSONDecoder().decode(StatusReport.self, from: json)
        XCTAssertFalse(report.installed)
        XCTAssertNil(report.version)
        XCTAssertNil(report.modules)
        XCTAssertEqual(report.enabledModules, [])
    }

    func testStatusReportFullPayload() throws {
        let json = """
        {
          "installed": true,
          "version": "6.4.2",
          "commands": 12,
          "agents": 85,
          "skills": 21,
          "modules": {"vps": true, "memory-loop": false, "statusline": true}
        }
        """.data(using: .utf8)!
        let report = try JSONDecoder().decode(StatusReport.self, from: json)
        XCTAssertTrue(report.installed)
        XCTAssertEqual(report.version, "6.4.2")
        XCTAssertEqual(report.commands, 12)
        XCTAssertEqual(report.agents, 85)
        XCTAssertEqual(report.skills, 21)
        XCTAssertEqual(report.enabledModules, ["statusline", "vps"])
    }

    // MARK: - doctor --json

    func testDoctorReportHealthy() throws {
        let json = #"{"pass": 11, "fail": 0, "fixed": 0}"#.data(using: .utf8)!
        let report = try JSONDecoder().decode(DoctorReport.self, from: json)
        XCTAssertEqual(report.pass, 11)
        XCTAssertEqual(report.fail, 0)
        XCTAssertEqual(report.unfixed, 0)
        XCTAssertTrue(report.isHealthy)
        XCTAssertNil(report.issues)
    }

    func testDoctorReportWithIssues() throws {
        let json = """
        {
          "pass": 8,
          "fail": 3,
          "fixed": 1,
          "issues": [
            {"label": "rtk (required CLI)", "hint": "brew install rtk"},
            {"label": "schemaVersion 2 (current 3)", "fixed": true, "hint": "run `ulk migrate`"},
            {"label": "claude present", "hint": "install claude"}
          ]
        }
        """.data(using: .utf8)!
        let report = try JSONDecoder().decode(DoctorReport.self, from: json)
        XCTAssertEqual(report.pass, 8)
        XCTAssertEqual(report.fail, 3)
        XCTAssertEqual(report.fixed, 1)
        XCTAssertEqual(report.unfixed, 2)
        XCTAssertFalse(report.isHealthy)
        XCTAssertEqual(report.issues?.count, 3)
        XCTAssertEqual(report.issues?[1].wasFixed, true)
        XCTAssertEqual(report.issues?[0].wasFixed, false) // missing key → false
    }

    // MARK: - check --json

    func testCheckReportParsesAllShapes() throws {
        let json = """
        {
          "found": 2,
          "total": 4,
          "tools": [
            {"name": "gh", "path": "/usr/local/bin/gh", "found": true},
            {"name": "node", "path": "/opt/homebrew/bin/node", "found": true},
            {"name": "vercel", "found": false},
            {"name": "ollama", "found": false}
          ]
        }
        """.data(using: .utf8)!
        let report = try JSONDecoder().decode(CheckReport.self, from: json)
        XCTAssertEqual(report.found, 2)
        XCTAssertEqual(report.total, 4)
        XCTAssertEqual(report.tools.count, 4)
        XCTAssertEqual(report.missingTools.map(\.name), ["vercel", "ollama"])
        XCTAssertEqual(report.tools[0].path, "/usr/local/bin/gh")
        XCTAssertNil(report.tools[2].path)
    }
}
