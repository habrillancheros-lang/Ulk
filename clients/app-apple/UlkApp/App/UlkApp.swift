import SwiftUI

@main
struct UlkApp: App {
    var body: some Scene {
        WindowGroup {
            ContentView()
        }
        .windowStyle(.titleBar)
        .defaultSize(width: AppConstants.defaultWindowWidth, height: AppConstants.defaultWindowHeight)
        .commands {
            CommandGroup(replacing: .newItem) {
                Button("New Chat") {
                    NotificationCenter.default.post(name: .newChat, object: nil)
                }
                .keyboardShortcut("n", modifiers: .command)

                Button("Open Project...") {
                    NotificationCenter.default.post(name: .openProject, object: nil)
                }
                .keyboardShortcut("o", modifiers: .command)
            }

            CommandMenu("Chat") {
                Button("Clear Chat") {
                    NotificationCenter.default.post(name: .clearChat, object: nil)
                }
                .keyboardShortcut("k", modifiers: .command)

                Divider()

                Button("Cancel Process") {
                    NotificationCenter.default.post(name: .cancelProcess, object: nil)
                }
                .keyboardShortcut(".", modifiers: .command)

                Divider()

                Button("Launch Agent Team...") {
                    NotificationCenter.default.post(name: .showTeams, object: nil)
                }
                .keyboardShortcut("t", modifiers: [.command, .shift])
            }

            CommandGroup(after: .sidebar) {
                Divider()

                Button("Show Browser") {
                    NotificationCenter.default.post(name: .showBrowser, object: nil)
                }
                .keyboardShortcut("1", modifiers: .command)

                Button("Show Editor") {
                    NotificationCenter.default.post(name: .showEditor, object: nil)
                }
                .keyboardShortcut("2", modifiers: .command)

                Button("Show Project") {
                    NotificationCenter.default.post(name: .showProject, object: nil)
                }
                .keyboardShortcut("3", modifiers: .command)

                Button("Show Terminal") {
                    NotificationCenter.default.post(name: .showTerminal, object: nil)
                }
                .keyboardShortcut("4", modifiers: .command)
            }
        }

        Settings {
            SettingsView()
        }
    }
}

// MARK: - Menu Notifications

extension Notification.Name {
    static let newChat = Notification.Name("ulk.newChat")
    static let openProject = Notification.Name("ulk.openProject")
    static let clearChat = Notification.Name("ulk.clearChat")
    static let cancelProcess = Notification.Name("ulk.cancelProcess")
    static let showBrowser = Notification.Name("ulk.showBrowser")
    static let showEditor = Notification.Name("ulk.showEditor")
    static let showProject = Notification.Name("ulk.showProject")
    static let showTerminal = Notification.Name("ulk.showTerminal")
    static let showTeams = Notification.Name("ulk.showTeams")
}
