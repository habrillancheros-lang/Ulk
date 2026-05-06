import SwiftUI

struct MCPsTab: View {
    @EnvironmentObject var systemState: SystemState
    let searchQuery: String

    private var mcps: [InstalledMCP] {
        let all = systemState.snapshot?.mcpsConfigured ?? []
        guard !searchQuery.isEmpty else { return all }
        return all.filter { $0.name.localizedCaseInsensitiveContains(searchQuery) }
    }

    var body: some View {
        Group {
            if mcps.isEmpty {
                EmptyState(
                    icon: "network",
                    title: "No MCP servers configured",
                    detail: "Use Claude Code's `claude mcp add …` or run an install with --with-figma-mcp / --with-code-graph.")
            } else {
                List(mcps) { mcp in
                    HStack(spacing: 10) {
                        Circle()
                            .fill(mcp.enabled ? Color.green : Color.gray)
                            .frame(width: 8, height: 8)
                        VStack(alignment: .leading, spacing: 2) {
                            Text(mcp.name).font(.headline)
                            Text("\(mcp.scope) · \(mcp.transport)")
                                .font(.caption).foregroundStyle(.secondary)
                        }
                        Spacer()
                        Toggle("", isOn: .constant(mcp.enabled))
                            .toggleStyle(.switch).labelsHidden()
                            .disabled(true)   // v0.2 will wire the toggle
                    }
                    .padding(.vertical, 2)
                }
            }
        }
    }
}
