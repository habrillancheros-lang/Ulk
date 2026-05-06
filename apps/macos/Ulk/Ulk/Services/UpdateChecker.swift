import Foundation
import Sparkle

/// Wraps Sparkle 2.x with a SwiftUI-friendly facade. Exposes a `Status` enum
/// that the Dashboard sidebar binds to.
///
/// Sparkle plumbing:
/// - `SPUStandardUpdaterController` owns the lifecycle (started in `init`).
/// - `SPUUpdater` is reachable via `controller.updater` for ad-hoc checks.
/// - We act as `SPUUpdaterDelegate` to surface state changes to the UI.
///
/// The release pipeline is documented in:
///   apps/macos/Ulk/scripts/sign-and-notarize.sh
///   .github/workflows/macos-release.yml
@MainActor
final class UpdateChecker: NSObject, ObservableObject, SPUUpdaterDelegate {
    static let shared = UpdateChecker()

    @Published private(set) var status: Status = .idle

    enum Status: Equatable {
        case idle
        case checking
        case upToDate(currentVersion: String)
        case updateAvailable(currentVersion: String, latestVersion: String)
        case downloading(progress: Double)
        case readyToInstall(version: String)
        case failed(String)
    }

    private var controller: SPUStandardUpdaterController!

    override init() {
        super.init()
        // startingUpdater: true → Sparkle starts on init and does its scheduled
        // background checks. We pass self as updater delegate to receive events.
        self.controller = SPUStandardUpdaterController(
            startingUpdater: true,
            updaterDelegate: self,
            userDriverDelegate: nil
        )
    }

    /// Triggers a user-visible "Check for Updates…" — this is what the menu bar
    /// item should call.
    func checkNow() async {
        status = .checking
        controller.checkForUpdates(nil)
    }

    /// Pure background poll, no UI. Used at app launch.
    func checkInBackground() {
        controller.updater.checkForUpdatesInBackground()
    }

    /// Thread-safe — Bundle.main reads are thread-safe for the info dictionary.
    private nonisolated static func bundleVersion() -> String {
        Bundle.main.infoDictionary?["CFBundleShortVersionString"] as? String ?? "0.0.0"
    }

    // MARK: - SPUUpdaterDelegate
    // Sparkle invokes these from arbitrary threads — keep them nonisolated and
    // hop to MainActor before mutating @Published state.

    nonisolated func updater(_ updater: SPUUpdater, didFindValidUpdate item: SUAppcastItem) {
        let current = Self.bundleVersion()
        let latest = item.displayVersionString
        Task { @MainActor in
            self.status = .updateAvailable(currentVersion: current, latestVersion: latest)
        }
    }

    nonisolated func updaterDidNotFindUpdate(_ updater: SPUUpdater) {
        let current = Self.bundleVersion()
        Task { @MainActor in
            self.status = .upToDate(currentVersion: current)
        }
    }

    nonisolated func updater(_ updater: SPUUpdater, didAbortWithError error: Error) {
        let message = error.localizedDescription
        Task { @MainActor in
            self.status = .failed(message)
        }
    }

    nonisolated func updater(_ updater: SPUUpdater,
                             willInstallUpdate item: SUAppcastItem) {
        let v = item.displayVersionString
        Task { @MainActor in
            self.status = .readyToInstall(version: v)
        }
    }
}
