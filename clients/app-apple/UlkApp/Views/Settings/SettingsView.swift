import SwiftUI

struct SettingsView: View {
    @AppStorage("workingDirectory") private var workingDirectoryPath: String = ""
    @AppStorage("claudeBinaryPath") private var claudeBinaryPath: String = ""
    @AppStorage("showModelBadges") private var showModelBadges: Bool = true

    var body: some View {
        TabView {
            generalTab.tabItem { Label("General", systemImage: "gear") }
            appearanceTab.tabItem { Label("Appearance", systemImage: "paintbrush") }
        }
        .frame(width: DS.Layout.settingsWidth, height: DS.Layout.settingsHeight)
    }

    // MARK: - General

    private var generalTab: some View {
        Form {
            Section("Working Directory") {
                HStack {
                    TextField("Default project path", text: $workingDirectoryPath)
                        .textFieldStyle(.roundedBorder)
                        .font(.system(size: DS.Font.code, design: .monospaced))

                    Button("Browse...") { pickDirectory() }
                }
                Text("Leave empty to use the current directory. Used as the default when starting new chats.")
                    .font(.caption)
                    .foregroundColor(.secondary)
            }

            Section("Claude Code") {
                HStack {
                    TextField("Auto-detected", text: $claudeBinaryPath)
                        .textFieldStyle(.roundedBorder)
                        .font(.system(size: DS.Font.code, design: .monospaced))

                    Button("Browse...") { pickBinary() }
                }
                Text("Leave empty to auto-detect via PATH. Override if Claude Code is installed in a custom location.")
                    .font(.caption)
                    .foregroundColor(.secondary)
            }
        }
        .formStyle(.grouped)
        .padding()
    }

    // MARK: - Appearance

    private var appearanceTab: some View {
        Form {
            Section("Sidebar") {
                Toggle("Show model badges (Opus/Sonnet)", isOn: $showModelBadges)
            }
        }
        .formStyle(.grouped)
        .padding()
    }

    // MARK: - Pickers

    private func pickDirectory() {
        let panel = NSOpenPanel()
        panel.title = "Choose Working Directory"
        panel.canChooseFiles = false
        panel.canChooseDirectories = true
        panel.allowsMultipleSelection = false
        if panel.runModal() == .OK, let url = panel.url {
            workingDirectoryPath = url.path
        }
    }

    private func pickBinary() {
        let panel = NSOpenPanel()
        panel.title = "Select Claude Code Binary"
        panel.canChooseFiles = true
        panel.canChooseDirectories = false
        panel.allowsMultipleSelection = false
        if panel.runModal() == .OK, let url = panel.url {
            claudeBinaryPath = url.path
        }
    }
}
