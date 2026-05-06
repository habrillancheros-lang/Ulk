import SwiftUI

struct ConfigTab: View {
    @EnvironmentObject var systemState: SystemState
    @State private var settingsContent: String = ""
    @State private var settingsPath: String = ""
    @State private var loading = true

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack {
                Text(settingsPath).font(.system(.callout, design: .monospaced))
                    .foregroundStyle(.secondary)
                    .lineLimit(1).truncationMode(.middle)
                Spacer()
                Button {
                    NSWorkspace.shared.open(URL(fileURLWithPath: settingsPath))
                } label: {
                    Label("Open", systemImage: "arrow.up.forward.app")
                }
                .disabled(settingsPath.isEmpty)
            }
            .padding(.horizontal, 20).padding(.top, 16)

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
            Text("Editing settings.json from the app — coming v0.2. For now use your editor and click Refresh in the sidebar.")
                .font(.footnote).foregroundStyle(.tertiary)
                .padding(.horizontal, 20).padding(.bottom, 16)
        }
        .task { await load() }
    }

    private func load() async {
        loading = true
        let home = systemState.snapshot?.claudeHome ?? NSString(string: "~/.claude").expandingTildeInPath
        let path = "\(home)/settings.json"
        settingsPath = path
        if let data = try? String(contentsOfFile: path, encoding: .utf8) {
            settingsContent = data
        } else {
            settingsContent = ""
        }
        loading = false
    }
}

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
