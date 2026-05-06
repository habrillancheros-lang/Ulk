import SwiftUI

@main
struct UlkApp: App {
    @StateObject private var systemState = SystemState()

    var body: some Scene {
        WindowGroup("Ulk") {
            RootView()
                .environmentObject(systemState)
                .frame(minWidth: 980, minHeight: 640)
                .task { await systemState.refresh() }
        }
        .windowStyle(.hiddenTitleBar)
        .windowResizability(.contentSize)
        .commands {
            CommandGroup(replacing: .newItem) {}
            CommandGroup(after: .appInfo) {
                Button("Check for Updates…") {
                    Task { await UpdateChecker.shared.checkNow() }
                }
            }
        }
    }
}

struct RootView: View {
    @EnvironmentObject var systemState: SystemState

    var body: some View {
        Group {
            switch systemState.phase {
            case .loading:
                ProgressView("Detecting ulk…")
                    .progressViewStyle(.circular)
            case .needsInstall:
                InstallerFlow()
            case .ready:
                DashboardShell()
            }
        }
        .animation(.default, value: systemState.phase)
    }
}
