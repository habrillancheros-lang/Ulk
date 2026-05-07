import SwiftUI

struct CLIsTab: View {
    @EnvironmentObject var systemState: SystemState
    let searchQuery: String

    @State private var registry: [CLIRegistryEntry] = []
    @State private var installing: String?      // tool name currently installing
    @State private var installLogs: [String] = []
    @State private var actionError: String?

    private var filtered: [CLIRegistryEntry] {
        guard !searchQuery.isEmpty else { return registry }
        return registry.filter { $0.name.localizedCaseInsensitiveContains(searchQuery) }
    }

    private func grouped(_ priority: String) -> [CLIRegistryEntry] {
        filtered.filter { $0.priority == priority }
    }

    private func isInstalled(_ tool: CLIRegistryEntry) -> Bool {
        // Heuristic: a tool is considered installed if `which <name>` returns
        // a path. We rely on PATH lookup performed by SystemSnapshot.clisDetected
        // when populated; otherwise fall back to a per-row check.
        if let detected = systemState.snapshot?.clisDetected.first(where: { $0.name == tool.name }) {
            return detected.installed
        }
        return FileManager.default.isExecutableFile(atPath: "/opt/homebrew/bin/\(tool.name)")
            || FileManager.default.isExecutableFile(atPath: "/usr/local/bin/\(tool.name)")
    }

    var body: some View {
        VStack(spacing: 0) {
            List {
                ForEach(["required", "recommended", "optional"], id: \.self) { priority in
                    let items = grouped(priority)
                    if !items.isEmpty {
                        Section("\(priority.capitalized) (\(items.count))") {
                            ForEach(items) { tool in
                                row(tool)
                            }
                        }
                    }
                }
            }

            if installing != nil {
                Divider()
                installLogPanel
            }
        }
        .alert("Install failed", isPresented: errorAlertBinding) {
            Button("OK", role: .cancel) {}
        } message: {
            Text(actionError ?? "")
        }
        .task {
            registry = RegistryLoader.shared.loadCLIRegistry()
        }
    }

    private func row(_ tool: CLIRegistryEntry) -> some View {
        HStack(spacing: 10) {
            Image(systemName: icon(for: tool.priority))
                .foregroundStyle(color(for: tool.priority))
            VStack(alignment: .leading, spacing: 2) {
                Text(tool.name).font(.headline)
                if let v = tool.verify {
                    Text(v).font(.system(.caption, design: .monospaced))
                        .foregroundStyle(.secondary)
                }
            }
            Spacer()

            if let src = tool.source, let url = URL(string: src) {
                Link(destination: url) { Image(systemName: "arrow.up.right.square") }
                    .help("Open source repository")
            }

            if isInstalled(tool) {
                Label("installed", systemImage: "checkmark.circle.fill")
                    .labelStyle(.iconOnly)
                    .foregroundStyle(.green)
            } else if installing == tool.name {
                ProgressView().controlSize(.small)
            } else if let cmd = installCommand(for: tool) {
                Button {
                    Task { await performInstall(tool: tool, command: cmd) }
                } label: {
                    Image(systemName: "arrow.down.circle")
                }
                .buttonStyle(.borderless)
                .foregroundStyle(.tint)
                .help("Install via: \(cmd)")
                .disabled(installing != nil)
            }
        }
        .padding(.vertical, 2)
    }

    private var installLogPanel: some View {
        VStack(alignment: .leading, spacing: 4) {
            HStack {
                ProgressView().controlSize(.small)
                Text("Installing \(installing ?? "")…").font(.caption).foregroundStyle(.secondary)
                Spacer()
                Button("Hide") { installLogs = []; installing = nil }
                    .buttonStyle(.borderless)
            }
            ScrollView {
                LazyVStack(alignment: .leading) {
                    ForEach(installLogs.indices, id: \.self) { i in
                        Text(installLogs[i])
                            .font(.system(.caption, design: .monospaced))
                            .frame(maxWidth: .infinity, alignment: .leading)
                    }
                }
                .padding(8)
            }
            .frame(maxHeight: 160)
            .background(Color.black.opacity(0.04))
            .clipShape(RoundedRectangle(cornerRadius: 6))
        }
        .padding(12)
    }

    private func installCommand(for tool: CLIRegistryEntry) -> String? {
        // Prefer macos-specific, fall back to a generic. Our registry file
        // uses keys like "macos" / "linux" / "default".
        guard let install = tool.install else { return nil }
        if let macos = install["macos"] { return macos }
        if let dflt = install["default"] { return dflt }
        return install.values.first
    }

    private var errorAlertBinding: Binding<Bool> {
        Binding(get: { actionError != nil },
                set: { if !$0 { actionError = nil } })
    }

    @MainActor
    private func performInstall(tool: CLIRegistryEntry, command: String) async {
        installing = tool.name
        installLogs = []
        defer { installing = nil }
        do {
            try await systemState.installCLI(named: tool.name, command: command) { line in
                installLogs.append(line)
            }
        } catch {
            actionError = "\(tool.name): \(error.localizedDescription)"
        }
    }

    private func icon(for priority: String) -> String {
        switch priority {
        case "required":    "checkmark.shield.fill"
        case "recommended": "star.fill"
        default:            "circle"
        }
    }

    private func color(for priority: String) -> Color {
        switch priority {
        case "required":    .blue
        case "recommended": .orange
        default:            .secondary
        }
    }
}
