import Foundation

/// Quick command buttons displayed in the sidebar command grid.
struct QuickCommand: Identifiable, Hashable {
    let id: String
    let label: String
    let iconName: String
    let command: String
    let tooltip: String

    /// Built-in quick commands for the sidebar grid.
    static let builtIn: [QuickCommand] = [
        QuickCommand(
            id: "go",
            label: "Go",
            iconName: "play.fill",
            command: "go",
            tooltip: "Launch most logical action"
        ),
        QuickCommand(
            id: "status",
            label: "Status",
            iconName: "chart.bar.fill",
            command: "status",
            tooltip: "Run Godspeed diagnostic"
        ),
        QuickCommand(
            id: "next",
            label: "Next",
            iconName: "forward.fill",
            command: "next",
            tooltip: "Next task"
        ),
        QuickCommand(
            id: "fix",
            label: "Fix",
            iconName: "wrench.fill",
            command: "fix",
            tooltip: "Run Robocop fixer"
        ),
        QuickCommand(
            id: "audit",
            label: "Audit",
            iconName: "magnifyingglass",
            command: "audit",
            tooltip: "Run code auditor"
        ),
        QuickCommand(
            id: "ship",
            label: "Ship",
            iconName: "shippingbox.fill",
            command: "ship",
            tooltip: "BlackEmperor ship mode"
        ),
        QuickCommand(
            id: "sync",
            label: "Sync",
            iconName: "arrow.triangle.2.circlepath",
            command: "sync",
            tooltip: "Brigitte sync (Notion/Linear)"
        ),
        QuickCommand(
            id: "plan",
            label: "Plan",
            iconName: "map.fill",
            command: "plan",
            tooltip: "Activate plan mode"
        ),
    ]
}
