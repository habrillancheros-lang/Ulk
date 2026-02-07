import SwiftUI

enum RightPanelTab: String, CaseIterable {
    case browser = "Browser"
    case editor = "Editor"
    case terminal = "Terminal"

    var icon: String {
        switch self {
        case .browser: return "folder"
        case .editor: return "doc.text"
        case .terminal: return "terminal"
        }
    }
}

struct RightPanelView: View {
    @Binding var activeTab: RightPanelTab
    let rootURL: URL
    @ObservedObject var editorVM: EditorViewModel

    var body: some View {
        VStack(spacing: 0) {
            panelTabs
            Divider()

            switch activeTab {
            case .browser:
                RepoBrowserView(rootURL: rootURL) { url in
                    editorVM.openFile(url)
                    activeTab = .editor
                }
            case .editor:
                FileEditorView(editorVM: editorVM)
            case .terminal:
                TerminalView(workingDirectory: rootURL)
            }
        }
    }

    private var panelTabs: some View {
        HStack(spacing: 0) {
            ForEach(RightPanelTab.allCases, id: \.self) { tab in
                Button { activeTab = tab } label: {
                    HStack(spacing: DS.Spacing.xs) {
                        Image(systemName: tab.icon).font(.system(size: DS.Icon.tiny))
                        Text(tab.rawValue).font(.system(size: DS.Font.caption, weight: .medium))
                    }
                    .padding(.horizontal, DS.Spacing.md)
                    .padding(.vertical, DS.Spacing.xs)
                    .background(activeTab == tab ? .quaternary : .clear)
                    .foregroundStyle(activeTab == tab ? Color.accentColor : .secondary)
                    .cornerRadius(DS.Radius.sm)
                }
                .buttonStyle(.plain)
            }

            Spacer()

            // Badge: open tabs count
            if !editorVM.tabs.isEmpty {
                Text("\(editorVM.tabs.count)")
                    .font(.system(size: DS.Font.tiny, weight: .bold, design: .monospaced))
                    .foregroundStyle(.accent)
                    .padding(.horizontal, DS.Spacing.xs).padding(.vertical, DS.Spacing.xxs)
                    .background(Color.accentColor.opacity(0.15))
                    .cornerRadius(DS.Radius.lg)
            }
        }
        .padding(.horizontal, DS.Spacing.sm)
        .padding(.vertical, DS.Spacing.xs)
        .background(.bar)
    }
}
