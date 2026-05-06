import XCTest
@testable import UlkCore

final class InstallOptionTests: XCTestCase {
    func testCatalogIsNonEmpty() {
        XCTAssertGreaterThan(InstallOption.catalog.count, 20)
    }

    func testEveryOptionHasFlagPrefix() {
        for opt in InstallOption.catalog {
            XCTAssertTrue(opt.flag.hasPrefix("--"), "\(opt.id) flag should start with --")
            XCTAssertFalse(opt.title.isEmpty)
            XCTAssertFalse(opt.summary.isEmpty)
        }
    }

    func testGroupedCoversAllCategories() {
        let grouped = InstallOption.grouped()
        XCTAssertEqual(grouped.count, InstallOption.Category.allCases.count)
        let total = grouped.reduce(0) { $0 + $1.1.count }
        XCTAssertEqual(total, InstallOption.catalog.count)
    }

    func testRecommendedSubsetIsReasonable() {
        let recommended = InstallOption.catalog.filter(\.recommended)
        XCTAssertGreaterThan(recommended.count, 2)
        XCTAssertLessThan(recommended.count, 12)
    }
}
