import SwiftUI
import AppKit

struct ConfigTab: View {
    @EnvironmentObject var systemState: SystemState
    @State private var section: Section = .settings

    enum Section: String, CaseIterable, Identifiable {
        case settings = "Settings"
        case activity = "Activity"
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
