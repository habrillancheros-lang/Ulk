import SwiftUI

struct InstallerFlow: View {
    @EnvironmentObject var systemState: SystemState
    @State private var step: Step = .welcome
    @State private var selectedOptions: Set<String> = Set(
        InstallOption.catalog.filter(\.defaultOn).map(\.id)
    )
    @State private var logLines: [String] = []
    @State private var running = false
    @State private var failure: String?

    enum Step { case welcome, options, install, done }

    var body: some View {
        VStack(spacing: 0) {
            header
            Divider()
            content
                .frame(maxWidth: .infinity, maxHeight: .infinity)
                .padding(24)
            Divider()
            footer
        }
    }

    private var header: some View {
        HStack(spacing: 16) {
            Image(systemName: "wand.and.stars")
                .font(.system(size: 28, weight: .light))
                .foregroundStyle(.tint)
            VStack(alignment: .leading) {
                Text("Welcome to Ulk").font(.title2).bold()
                Text(stepSubtitle).font(.callout).foregroundStyle(.secondary)
            }
            Spacer()
            ProgressDots(current: stepIndex, total: 4)
        }
        .padding(.horizontal, 24).padding(.vertical, 16)
    }

    @ViewBuilder
    private var content: some View {
        switch step {
        case .welcome:    WelcomeView()
        case .options:    OptionsView(selected: $selectedOptions)
        case .install:    InstallProgressView(lines: logLines, running: running, failure: failure)
        case .done:       DoneView()
        }
    }

    private var footer: some View {
        HStack {
            if step != .welcome && step != .install {
                Button("Back") { goBack() }
                    .keyboardShortcut(.cancelAction)
            }
            Spacer()
            Button(primaryButtonTitle) { primaryAction() }
                .keyboardShortcut(.defaultAction)
                .buttonStyle(.borderedProminent)
                .disabled(running)
        }
        .padding(.horizontal, 24).padding(.vertical, 14)
    }

    // MARK: - Step plumbing

    private var stepIndex: Int {
        switch step { case .welcome: 0; case .options: 1; case .install: 2; case .done: 3 }
    }

    private var stepSubtitle: String {
        switch step {
        case .welcome: "Let's set up your AI-assisted development toolkit."
        case .options: "Pick what you want — you can change anything later from the Dashboard."
        case .install: "Running ulk install. This usually takes 1–3 minutes."
        case .done:    "All set. Open the Dashboard to manage your install."
        }
    }

    private var primaryButtonTitle: String {
        switch step {
        case .welcome: "Get Started"
        case .options: "Install"
        case .install: running ? "Installing…" : (failure == nil ? "Continue" : "Retry")
        case .done:    "Open Dashboard"
        }
    }

    private func primaryAction() {
        switch step {
        case .welcome:
            step = .options
        case .options:
            step = .install
            Task { await runInstall() }
        case .install:
            if failure != nil { Task { await runInstall() } }
            else if !running { step = .done }
        case .done:
            Task { await systemState.reload() }
        }
    }

    private func goBack() {
        switch step {
        case .options: step = .welcome
        case .done:    step = .install
        default:       break
        }
    }

    private func runInstall() async {
        running = true
        failure = nil
        logLines = []
        let chosen = InstallOption.catalog.filter { selectedOptions.contains($0.id) }
        do {
            for try await line in await UlkBridge.shared.install(options: chosen) {
                await MainActor.run { logLines.append(line) }
            }
            await MainActor.run {
                running = false
                step = .done
            }
            await AppNotifications.notify(
                title: "Ulk install completed",
                body: "\(chosen.count) option(s) applied. Open the dashboard to manage."
            )
        } catch {
            await MainActor.run {
                running = false
                failure = error.localizedDescription
            }
            await AppNotifications.notify(
                title: "Ulk install failed",
                body: error.localizedDescription
            )
        }
    }
}

private struct ProgressDots: View {
    let current: Int
    let total: Int
    var body: some View {
        HStack(spacing: 6) {
            ForEach(0..<total, id: \.self) { i in
                Circle()
                    .fill(i <= current ? Color.accentColor : Color.secondary.opacity(0.3))
                    .frame(width: 8, height: 8)
            }
        }
    }
}
