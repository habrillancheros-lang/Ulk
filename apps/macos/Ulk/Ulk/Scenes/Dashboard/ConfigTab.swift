import SwiftUI
import AppKit

struct ConfigTab: View {
    @EnvironmentObject var systemState: SystemState
    @State private var section: Section = .settings

    enum Section: String, CaseIterable, Identifiable {
        case settings = "Settings"
        case activity = "Activity"
        case actions  = "Actions"
        var id: String { rawValue }
    }

    var body: some View {
        VStack(spacing: 0) {
            Picker("", selection: $section) {
                ForEach(Section.allCases) { s in Text(s.rawValue).tag(s) }
            }
            .pickerStyle(.segmented)
            .padding(.horizontal, 20)
            .padding(.top, 12)

            Divider().padding(.top, 12)

            switch section {
            case .settings: SettingsSubsection()
            case .activity: ActivitySubsection()
            case .actions:  ActionsSubsection()
            }
        }
    }
}

// MARK: - Settings (settings.json viewer)

private struct SettingsSubsection: View {
    @EnvironmentObject var systemState: SystemState
    @State private var settingsContent: String = ""
    @State private var settingsPath: String = ""
    @State private var loading = true
    @State private var jsonValid: Bool? = nil

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack {
                Text(settingsPath).font(.system(.callout, design: .monospaced))
                    .foregroundStyle(.secondary)
                    .lineLimit(1).truncationMode(.middle)
                if let valid = jsonValid {
                    Label(valid ? "valid JSON" : "invalid JSON",
                          systemImage: valid ? "checkmark.seal" : "exclamationmark.triangle")
                        .font(.caption)
                        .foregroundStyle(valid ? .green : .red)
                }
                Spacer()
                Button {
                    NSWorkspace.shared.open(URL(fileURLWithPath: settingsPath))
                } label: {
                    Label("Open in editor", systemImage: "arrow.up.forward.app")
                }
                .disabled(settingsPath.isEmpty)
                Button("Reload") { Task { await load() } }
            }
            .padding(.horizontal, 20).padding(.top, 12)

            if loading {
                ProgressView().frame(maxWidth: .infinity, maxHeight: .infinity)
            } else {
                ScrollView {
                    Text(settingsContent.isEmpty ? "(file not found)" : settingsContent)
                        .font(.system(.body, design: .monospaced))
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .textSelection(.enabled)
                        .padding(16)
                }
                .background(Color.black.opacity(0.04))
                .clipShape(RoundedRectangle(cornerRadius: 8))
                .padding(.horizontal, 20)
            }
            Spacer(minLength: 0)
        }
        .task { await load() }
    }

    private func load() async {
        loading = true
        defer { loading = false }
        let home = systemState.snapshot?.claudeHome ?? NSString(string: "~/.claude").expandingTildeInPath
        let path = "\(home)/settings.json"
        settingsPath = path
        if let data = try? String(contentsOfFile: path, encoding: .utf8) {
            settingsContent = data
            jsonValid = (try? JSONSerialization.jsonObject(with: Data(data.utf8))) != nil
        } else {
            settingsContent = ""
            jsonValid = nil
        }
    }
}

// MARK: - Activity (.ulk-reports/accountability.jsonl viewer)

private struct ActivitySubsection: View {
    @EnvironmentObject var systemState: SystemState
    @State private var entries: [AccountabilityEntry] = []
    @State private var logPath: String = ""
    @State private var loading = true

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack {
                Text(logPath).font(.system(.callout, design: .monospaced))
                    .foregroundStyle(.secondary).lineLimit(1).truncationMode(.middle)
                Spacer()
                Button("Reload") { Task { await load() } }
            }
            .padding(.horizontal, 20).padding(.top, 12)

            if loading {
                ProgressView().frame(maxWidth: .infinity, maxHeight: .infinity)
            } else if entries.isEmpty {
                EmptyState(
                    icon: "clock.arrow.circlepath",
                    title: "No activity recorded",
                    detail: "Enable the audit trail with ./install.sh --with-accountability. The PostToolUse hook will then log every Edit/Write/Bash mutation here.")
            } else {
                List(entries) { entry in
                    HStack(alignment: .top, spacing: 10) {
                        Image(systemName: icon(for: entry.tool))
                            .foregroundStyle(color(for: entry.tool))
                            .frame(width: 18)
                        VStack(alignment: .leading, spacing: 2) {
                            HStack(spacing: 6) {
                                Text(entry.tool).font(.headline)
                                if let agent = entry.agent {
                                    Text(agent).font(.caption).foregroundStyle(.secondary)
                                }
                                if let outcome = entry.outcome {
                                    Text(outcome)
                                        .font(.caption2)
                                        .padding(.horizontal, 5).padding(.vertical, 1)
                                        .background(outcome == "success" ? Color.green.opacity(0.15) : Color.red.opacity(0.15),
                                                    in: Capsule())
                                        .foregroundStyle(outcome == "success" ? .green : .red)
                                }
                            }
                            Text(entry.subject)
                                .font(.system(.caption, design: .monospaced))
                                .foregroundStyle(.secondary)
                                .lineLimit(2).truncationMode(.middle)
                            Text(entry.timestamp).font(.caption2).foregroundStyle(.tertiary)
                        }
                        Spacer()
                    }
                    .padding(.vertical, 2)
                }
            }
        }
        .task { await load() }
    }

    private func load() async {
        loading = true
        defer { loading = false }
        let cwd = FileManager.default.currentDirectoryPath
        let path = AccountabilityReader.defaultPath(projectDir: cwd)
        logPath = path
        entries = AccountabilityReader.read(at: path, limit: 200)
    }

    private func icon(for tool: String) -> String {
        switch tool {
        case "Bash":         "terminal"
        case "Write":        "doc.badge.plus"
        case "Edit":         "pencil"
        case "MultiEdit":    "doc.on.doc"
        case "NotebookEdit": "book"
        default:             "circle.dashed"
        }
    }

    private func color(for tool: String) -> Color {
        switch tool {
        case "Bash":  .orange
        case "Write": .blue
        case "Edit":  .purple
        default:      .gray
        }
    }
}

// MARK: - Actions (Update CLI · Uninstall)

private enum StreamTaskResult { case success, failure(String) }

private struct ActionsSubsection: View {
    @EnvironmentObject var systemState: SystemState
    @State private var activeTask: ActiveTask?
    @State private var logLines: [String] = []
    @State private var running = false
    @State private var result: StreamTaskResult?
    @State private var showUninstallConfirm = false

    enum ActiveTask { case update, uninstall }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 20) {
                updateGroup
                uninstallGroup
                if activeTask != nil {
                    StreamLogView(lines: logLines, running: running, result: result)
                }
            }
            .padding(20)
        }
        .confirmationDialog(
            "Uninstall ulk?",
            isPresented: $showUninstallConfirm,
            titleVisibility: .visible
        ) {
            Button("Uninstall", role: .destructive) { run(.uninstall) }
            Button("Cancel", role: .cancel) {}
        } message: {
            Text("This removes all agents, skills, hooks and config from ~/.claude/. This cannot be undone.")
        }
    }

    private var updateGroup: some View {
        GroupBox {
            VStack(alignment: .leading, spacing: 10) {
                Label("Update ulk CLI", systemImage: "arrow.down.circle")
                    .font(.headline)
                Text("Runs `ulk self-update` to install the latest Go binary. Separate from app updates, which are managed by Sparkle in the sidebar.")
                    .font(.callout)
                    .foregroundStyle(.secondary)
                Button("Update CLI now") { run(.update) }
                    .disabled(running)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(4)
        }
    }

    private var uninstallGroup: some View {
        GroupBox {
            VStack(alignment: .leading, spacing: 10) {
                Label("Uninstall ulk", systemImage: "trash")
                    .font(.headline)
                    .foregroundStyle(.red)
                Text("Removes all agents, skills, MCPs and hooks from `~/.claude/`. The ulk binary and this app are not removed.")
                    .font(.callout)
                    .foregroundStyle(.secondary)
                Button("Uninstall…") { showUninstallConfirm = true }
                    .buttonStyle(.borderedProminent)
                    .tint(.red)
                    .disabled(running)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(4)
        }
    }

    private func run(_ task: ActiveTask) {
        activeTask = task
        logLines = []
        running = true
        result = nil
        Task {
            let stream: AsyncThrowingStream<String, Error>
            switch task {
            case .update:    stream = await UlkBridge.shared.selfUpdate()
            case .uninstall: stream = await UlkBridge.shared.uninstall()
            }
            do {
                for try await line in stream {
                    await MainActor.run { logLines.append(line) }
                }
                await MainActor.run {
                    running = false
                    result = .success
                    if task == .uninstall { Task { await systemState.reload() } }
                }
            } catch {
                await MainActor.run {
                    running = false
                    result = .failure(error.localizedDescription)
                }
            }
        }
    }
}

private struct StreamLogView: View {
    let lines: [String]
    let running: Bool
    let result: StreamTaskResult?

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            statusRow
            ScrollViewReader { proxy in
                ScrollView {
                    LazyVStack(alignment: .leading, spacing: 0) {
                        ForEach(Array(lines.enumerated()), id: \.offset) { idx, line in
                            Text(line)
                                .font(.system(.caption, design: .monospaced))
                                .frame(maxWidth: .infinity, alignment: .leading)
                                .padding(.horizontal, 8).padding(.vertical, 1)
                                .id(idx)
                        }
                    }
                }
                .frame(minHeight: 120, maxHeight: 240)
                .background(Color.black.opacity(0.04))
                .clipShape(RoundedRectangle(cornerRadius: 8))
                .onChange(of: lines.count) { _, count in
                    withAnimation { proxy.scrollTo(count - 1, anchor: .bottom) }
                }
            }
        }
    }

    @ViewBuilder
    private var statusRow: some View {
        if running {
            HStack(spacing: 6) {
                ProgressView().controlSize(.small)
                Text("Running… (\(lines.count) lines)").foregroundStyle(.secondary)
            }
            .font(.callout)
        } else if case .failure(let msg) = result {
            Label(msg, systemImage: "xmark.octagon.fill")
                .foregroundStyle(.red).font(.callout)
        } else if result != nil {
            Label("Completed", systemImage: "checkmark.seal.fill")
                .foregroundStyle(.green).font(.callout)
        }
    }
}

// MARK: - Shared empty state (used by all tabs)

struct EmptyState: View {
    let icon: String
    let title: String
    let detail: String
    var body: some View {
        VStack(spacing: 12) {
            Image(systemName: icon).font(.system(size: 40)).foregroundStyle(.tertiary)
            Text(title).font(.headline)
            Text(detail).font(.callout).foregroundStyle(.secondary)
                .multilineTextAlignment(.center)
                .frame(maxWidth: 380)
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
    }
}
