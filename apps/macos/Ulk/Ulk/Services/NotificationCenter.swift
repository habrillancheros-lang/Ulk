import Foundation
import UserNotifications

/// Thin wrapper over UNUserNotificationCenter for end-of-action notifications
/// (install done, update ready, CLI installed, MCP added/removed).
///
/// Authorization is requested lazily on the first `notify(...)` call.
@MainActor
enum AppNotifications {
    static func notify(title: String, body: String, identifier: String = UUID().uuidString) async {
        let center = UNUserNotificationCenter.current()
        let granted = await requestAuthorizationIfNeeded(center: center)
        guard granted else { return }

        let content = UNMutableNotificationContent()
        content.title = title
        content.body = body
        content.sound = .default

        let request = UNNotificationRequest(
            identifier: identifier,
            content: content,
            trigger: nil   // deliver immediately
        )
        try? await center.add(request)
    }

    private static func requestAuthorizationIfNeeded(center: UNUserNotificationCenter) async -> Bool {
        let settings = await center.notificationSettings()
        switch settings.authorizationStatus {
        case .authorized, .provisional:
            return true
        case .denied:
            return false
        case .notDetermined, .ephemeral:
            return (try? await center.requestAuthorization(options: [.alert, .sound])) ?? false
        @unknown default:
            return false
        }
    }
}
