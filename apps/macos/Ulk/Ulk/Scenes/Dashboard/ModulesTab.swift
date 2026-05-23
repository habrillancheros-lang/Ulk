import SwiftUI

struct ModulesTab: View {
    @EnvironmentObject var systemState: SystemState
    let searchQuery: String

    private var allModules: [(name: String, enabled: Bool)] {
        let flags = systemState.snapshot?.configFlags ?? [:]
        guard !flags.isEmpty else { return [] }
        let sorted = flags
            .map { (name: $0.key, enabled: $0.value) }
            .sorted { $0.name < $1.name }
        guard !searchQuery.isEmpty else { return sorted }
        return sorted.filter { $0.name.localizedCaseInsensitiveContains(searchQuery) }
    }

    private var enabledModules: [(name: String, enabled: Bool)] { allModules.filter(\.enabled) }
    private var disabledModules: [(name: String, enabled: Bool)] { allModules.filter { !$0.enabled } }

    var body: some View {
        Group {
            if allModules.isEmpty {
                EmptyState(
                    icon: "puzzlepiece",
                    title: searchQuery.isEmpty ? "No modules detected" : "No results",
                    detail: searchQuery.isEmpty
                        ? "Modules appear here after ulk is installed. Run ./install.sh to set up."
                        : "No modules match \"\(searchQuery)\"."
                )
            } else {
                List {
                    if !enabledModules.isEmpty {
                        Section("Enabled (\(enabledModules.count))") {
                            ForEach(enabledModules, id: \.name) { moduleRow($0.name, enabled: true) }
                        }
                    }
                    if !disabledModules.isEmpty {
                        Section("Disabled (\(disabledModules.count))") {
                            ForEach(disabledModules, id: \.name) { moduleRow($0.name, enabled: false) }
                        }
                    }
                }
            }
        }
    }

    private func moduleRow(_ name: String, enabled: Bool) -> some View {
        HStack(spacing: 10) {
            Image(systemName: enabled ? "checkmark.circle.fill" : "circle.dashed")
                .foregroundStyle(enabled ? .green : .secondary)
                .frame(width: 18)
            VStack(alignment: .leading, spacing: 2) {
                Text(name).font(.headline)
                Text("./install.sh --with-\(name)")
                    .font(.system(.caption, design: .monospaced))
                    .foregroundStyle(.secondary)
            }
            Spacer()
            if enabled {
                Text("active")
                    .font(.caption2)
                    .padding(.horizontal, 6).padding(.vertical, 2)
                    .background(.green.opacity(0.12), in: Capsule())
                    .foregroundStyle(.green)
            }
        }
        .padding(.vertical, 2)
    }
}
