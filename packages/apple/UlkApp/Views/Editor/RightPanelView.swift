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
    @Environment(\.colorScheme) private var colorScheme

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
                TerminalView()
            }
        }
        .background(colorScheme == .dark ? Nord.nord0 : Color.white)
    }

    private var panelTabs: some View {
        HStack(spacing: 0) {
            ForEach(RightPanelTab.allCases, id: \.self) { tab in
                Button { activeTab = tab } label: {
                    HStack(spacing: 4) {
                        Image(systemName: tab.icon).font(.system(size: 10))
                        Text(tab.rawValue).font(.system(size: 11, weight: .medium))
                    }
                    .padding(.horizontal, 14)
                    .padding(.vertical, 6)
                    .background(activeTab == tab
                        ? (colorScheme == .dark ? Nord.nord2 : Nord.nord6)
                        : Color.clear)
                    .foregroundColor(activeTab == tab ? Nord.nord8 : Nord.nord3)
                    .cornerRadius(4)
                }
                .buttonStyle(.plain)
            }

            Spacer()

            // Badge: open tabs count
            if !editorVM.tabs.isEmpty {
                Text("\(editorVM.tabs.count)")
                    .font(.system(size: 9, weight: .bold, design: .monospaced))
                    .foregroundColor(Nord.nord8)
                    .padding(.horizontal, 6).padding(.vertical, 2)
                    .background(Nord.nord8.opacity(0.15))
                    .cornerRadius(8)
            }
        }
        .padding(.horizontal, 8)
        .padding(.vertical, 4)
        .background(colorScheme == .dark ? Nord.nord1 : Nord.nord5)
    }
}
