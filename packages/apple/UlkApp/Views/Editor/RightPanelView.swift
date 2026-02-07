import SwiftUI

enum RightPanelTab: String, CaseIterable {
    case browser = "Browser"
    case editor = "Editor"
    case project = "Project"
    case terminal = "Terminal"

    var icon: String {
        switch self {
        case .browser: return "folder"
        case .editor: return "doc.text"
        case .project: return "checklist"
        case .terminal: return "terminal"
        }
    }
}

struct RightPanelView: View {
    @Binding var activeTab: RightPanelTab
    let rootURL: URL
    @ObservedObject var editorVM: EditorViewModel
    @ObservedObject var projectVM: ProjectViewModel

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
            case .project:
                ProjectDataView(viewModel: projectVM)
            case .terminal:
                TerminalView(workingDirectory: rootURL)
            }
        }
    }

    private func tabButton(_ tab: RightPanelTab) -> some View {
        let isActive = activeTab == tab
        return Button { activeTab = tab } label: {
            HStack(spacing: DS.Spacing.xs) {
                Image(systemName: tab.icon).font(.system(size: DS.Icon.tiny))
                Text(tab.rawValue).font(.system(size: DS.Font.caption, weight: .medium))
            }
            .padding(.horizontal, DS.Spacing.md)
            .padding(.vertical, DS.Spacing.xs)
            .background(isActive ? AnyShapeStyle(.quaternary) : AnyShapeStyle(.clear))
            .foregroundStyle(isActive ? Color.accentColor : .secondary)
            .cornerRadius(DS.Radius.sm)
        }
        .buttonStyle(.plain)
    }

    private var panelTabs: some View {
        HStack(spacing: 0) {
            ForEach(RightPanelTab.allCases, id: \.self) { tab in
                tabButton(tab)
            }

            Spacer()

            // Badge: open tabs count
            if !editorVM.tabs.isEmpty {
                Text("\(editorVM.tabs.count)")
                    .font(.system(size: DS.Font.tiny, weight: .bold, design: .monospaced))
                    .foregroundStyle(Color.accentColor)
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
