import SwiftUI

/// Ulk — AI-assisted development toolkit for macOS.
///
/// Main app entry point. Provides a sidebar with agent management
/// and a chat/terminal interface for interacting with Claude Code.
@main
struct UlkApp: App {
    var body: some Scene {
        WindowGroup {
            ContentView()
                .preferredColorScheme(nil) // Respect system setting
        }
        .windowStyle(.titleBar)
        .defaultSize(width: 1100, height: 700)
        .commands {
            // Custom menu items
            CommandGroup(replacing: .newItem) {}

            CommandMenu("Agents") {
                Button("Bruce (Main Entry)") {
                    NotificationCenter.default.post(
                        name: .invokeAgent,
                        object: "bruce"
                    )
                }
                .keyboardShortcut("b", modifiers: [.command, .shift])

                Divider()

                Button("Godspeed Diagnostic") {
                    NotificationCenter.default.post(
                        name: .invokeAgent,
                        object: "godspeed"
                    )
                }
                .keyboardShortcut("g", modifiers: [.command, .shift])

                Button("Robocop Fix") {
                    NotificationCenter.default.post(
                        name: .invokeAgent,
                        object: "robocop"
                    )
                }
                .keyboardShortcut("r", modifiers: [.command, .shift])

                Button("Gandalf Context Check") {
                    NotificationCenter.default.post(
                        name: .invokeAgent,
                        object: "gandalf"
                    )
                }
                .keyboardShortcut("k", modifiers: [.command, .shift])
            }

            CommandMenu("Session") {
                Button("Clear Chat") {
                    NotificationCenter.default.post(
                        name: .clearChat,
                        object: nil
                    )
                }
                .keyboardShortcut("l", modifiers: [.command])

                Button("Switch to Chat") {
                    NotificationCenter.default.post(
                        name: .switchMode,
                        object: "chat"
                    )
                }
                .keyboardShortcut("1", modifiers: [.command])

                Button("Switch to Terminal") {
                    NotificationCenter.default.post(
                        name: .switchMode,
                        object: "terminal"
                    )
                }
                .keyboardShortcut("2", modifiers: [.command])

                Divider()

                Button("Open External Terminal") {
                    NotificationCenter.default.post(
                        name: .openTerminal,
                        object: nil
                    )
                }
                .keyboardShortcut("t", modifiers: [.command, .shift])
            }
        }
    }
}

// MARK: - Notification Names

extension Notification.Name {
    static let invokeAgent = Notification.Name("ulk.invokeAgent")
    static let clearChat = Notification.Name("ulk.clearChat")
    static let switchMode = Notification.Name("ulk.switchMode")
    static let openTerminal = Notification.Name("ulk.openTerminal")
}
