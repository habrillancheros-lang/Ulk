import XCTest
@testable import UlkCore

final class AccountabilityReaderTests: XCTestCase {

    private func writeFixture(_ lines: [String]) throws -> String {
        let dir = NSTemporaryDirectory().appending("ulk-acct-\(UUID().uuidString)")
        try FileManager.default.createDirectory(atPath: dir, withIntermediateDirectories: true)
        let path = "\(dir)/accountability.jsonl"
        try lines.joined(separator: "\n").write(toFile: path, atomically: true, encoding: .utf8)
        return path
    }

    func testReadEmptyMissingFile() {
        let entries = AccountabilityReader.read(at: "/tmp/this-file-does-not-exist.jsonl")
        XCTAssertEqual(entries, [])
    }

    func testReadParsesValidEntries() throws {
        let path = try writeFixture([
            #"{"ts":"2026-05-06T10:00:00Z","tool":"Edit","file":"src/main.swift","agent":"task-runner","outcome":"success"}"#,
            #"{"ts":"2026-05-06T10:01:00Z","tool":"Bash","cmd":"npm test","agent":"ci-guard","outcome":"failure"}"#,
            #"{"ts":"2026-05-06T10:02:00Z","tool":"Write","file":"docs/spec.md"}"#,
        ])
        defer { try? FileManager.default.removeItem(atPath: path) }

        let entries = AccountabilityReader.read(at: path)
        XCTAssertEqual(entries.count, 3)

        // Reverse-chronological (newest first).
        XCTAssertEqual(entries[0].tool, "Write")
        XCTAssertEqual(entries[1].tool, "Bash")
        XCTAssertEqual(entries[2].tool, "Edit")

        XCTAssertEqual(entries[2].agent, "task-runner")
        XCTAssertEqual(entries[2].subject, "src/main.swift")
        XCTAssertEqual(entries[2].outcome, "success")

        XCTAssertEqual(entries[1].subject, "npm test")
        XCTAssertEqual(entries[1].outcome, "failure")

        XCTAssertNil(entries[0].agent)
        XCTAssertNil(entries[0].outcome)
    }

    func testReadSkipsCorruptLines() throws {
        let path = try writeFixture([
            "this is not json",
            #"{"ts":"2026-05-06T10:00:00Z","tool":"Edit","file":"src/main.swift"}"#,
            "",
            #"{"missing-required-fields": true}"#,
            #"{"ts":"2026-05-06T10:01:00Z","tool":"Bash","cmd":"ls"}"#,
        ])
        defer { try? FileManager.default.removeItem(atPath: path) }

        let entries = AccountabilityReader.read(at: path)
        XCTAssertEqual(entries.count, 2, "must skip non-JSON and missing-field lines")
        XCTAssertEqual(entries.map(\.tool), ["Bash", "Edit"])
    }

    func testReadRespectsLimit() throws {
        let lines = (0..<300).map { i in
            #"{"ts":"2026-05-06T10:00:\#(String(format: "%02d", i % 60))Z","tool":"Edit","file":"f\#(i)"}"#
        }
        let path = try writeFixture(lines)
        defer { try? FileManager.default.removeItem(atPath: path) }

        let entries = AccountabilityReader.read(at: path, limit: 50)
        XCTAssertEqual(entries.count, 50, "must cap at limit")
        // First entry must be the LAST written line (newest).
        XCTAssertEqual(entries[0].subject, "f299")
    }

    func testDefaultPathHelper() {
        XCTAssertEqual(
            AccountabilityReader.defaultPath(projectDir: "/tmp/proj"),
            "/tmp/proj/.ulk-reports/accountability.jsonl"
        )
    }
}
