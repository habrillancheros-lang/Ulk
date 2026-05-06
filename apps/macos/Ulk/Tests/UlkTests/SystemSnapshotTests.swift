import XCTest
@testable import UlkCore

final class SystemSnapshotTests: XCTestCase {
    func testEmptySnapshotIsNotInstalled() {
        let snap = SystemSnapshot.empty
        XCTAssertFalse(snap.installed)
        XCTAssertNil(snap.ulkBinaryPath)
        XCTAssertTrue(snap.skillsInstalled.isEmpty)
    }

    func testDetectedCLIUpdateFlag() {
        let same = DetectedCLI(name: "rtk", priority: "required", installed: true,
                               installedVersion: "1.2.0", latestVersion: "1.2.0")
        let drift = DetectedCLI(name: "pandoc", priority: "required", installed: true,
                                installedVersion: "3.1.0", latestVersion: "3.2.0")
        let unknown = DetectedCLI(name: "neonctl", priority: "optional", installed: false,
                                  installedVersion: nil, latestVersion: nil)
        XCTAssertFalse(same.hasUpdate)
        XCTAssertTrue(drift.hasUpdate)
        XCTAssertFalse(unknown.hasUpdate)
    }
}
