// swift-tools-version: 5.10
// Build the Ulk app sources as a Swift Package — this lets us syntax-check
// the codebase from CI (and from non-macOS dev machines, with limits)
// without committing a full Xcode project. The real Xcode project will be
// generated/maintained side-by-side starting v0.2.
import PackageDescription

let package = Package(
    name: "Ulk",
    platforms: [.macOS(.v14)],
    products: [
        .library(name: "UlkCore", targets: ["UlkCore"]),
    ],
    targets: [
        .target(
            name: "UlkCore",
            path: "Ulk",
            exclude: ["Resources/Info.plist", "Resources/Ulk.entitlements", "Resources/Assets.xcassets"],
            sources: ["Models", "Services", "Scenes", "UlkApp.swift"]
        ),
        .testTarget(
            name: "UlkCoreTests",
            dependencies: ["UlkCore"],
            path: "Tests/UlkTests"
        ),
    ]
)
