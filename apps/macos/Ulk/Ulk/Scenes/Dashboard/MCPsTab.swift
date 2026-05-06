import SwiftUI

struct MCPsTab: View {
    @EnvironmentObject var systemState: SystemState
    let searchQuery: String

    @State private var mcpPendingRemoval: InstalledMCP?
    @State private var working = false
    @State private var actionError: String?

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
                    detail: "Use `claude mcp add <name> <transport> <url-or-command>` from the terminal, or run an install with --with-figma-mcp / --with-code-graph.")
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
                        Button {
                            mcpPendingRemoval = mcp
                        } label: {
                            Image(systemName: "minus.circle")
                        }
                        .buttonStyle(.borderless)
                        .foregroundStyle(.red)
                        .help("Remove this MCP server")
                        .disabled(working)
                    }
                    .padding(.vertical, 2)
                }
            }
        }
        .alert(
            "Remove MCP server \(mcpPendingRemoval?.name ?? "")?",
            isPresented: removalAlertBinding,
            presenting: mcpPendingRemoval
        ) { mcp in
            Button("Remove", role: .destructive) {
                Task { await performRemove(mcp) }
            }
            Button("Cancel", role: .cancel) {}
        } message: { mcp in
            Text("This calls `claude mcp remove \(mcp.name) --scope \(mcp.scope)`. You can re-add it from the terminal.")
        }
        .alert("Could not remove MCP", isPresented: errorAlertBinding) {
            Button("OK", role: .cancel) {}
        } message: {
            Text(actionError ?? "")
        }
    }

    private var removalAlertBinding: Binding<Bool> {
        Binding(get: { mcpPendingRemoval != nil },
                set: { if !$0 { mcpPendingRemoval = nil } })
    }

    private var errorAlertBinding: Binding<Bool> {
        Binding(get: { actionError != nil },
                set: { if !$0 { actionError = nil } })
    }

    @MainActor
    private func performRemove(_ mcp: InstalledMCP) async {
        working = true
        defer { working = false }
        do {
            try await systemState.removeMCP(mcp)
        } catch {
            actionError = error.localizedDescription
        }
        mcpPendingRemoval = nil
    }
}
