import SwiftUI

struct CLIsTab: View {
    let searchQuery: String

    @State private var registry: [CLIRegistryEntry] = []

    private var filtered: [CLIRegistryEntry] {
        guard !searchQuery.isEmpty else { return registry }
        return registry.filter { $0.name.localizedCaseInsensitiveContains(searchQuery) }
    }

    private func grouped(_ priority: String) -> [CLIRegistryEntry] {
        filtered.filter { $0.priority == priority }
    }

    var body: some View {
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
            }
        }
        .padding(.vertical, 2)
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
