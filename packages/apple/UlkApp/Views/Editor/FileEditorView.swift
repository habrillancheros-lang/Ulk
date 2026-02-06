import SwiftUI

struct FileEditorView: View {
    @ObservedObject var editorVM: EditorViewModel
    @Environment(\.colorScheme) private var colorScheme

    var body: some View {
        VStack(spacing: 0) {
            if editorVM.tabs.isEmpty {
                emptyState
            } else {
                tabBar
                Divider()
                editorContent
            }
        }
    }

    // MARK: - Empty State

    private var emptyState: some View {
        VStack(spacing: 12) {
            Spacer()
            Image(systemName: "doc.text.magnifyingglass")
                .font(.system(size: 36))
                .foregroundColor(Nord.nord3.opacity(0.4))
            Text("No file open")
                .font(.system(size: 14, weight: .medium))
                .foregroundColor(colorScheme == .dark ? Nord.nord4 : Nord.nord1)
            Text("Select a file from the browser\nor use Cmd+O to open a project")
                .font(.system(size: 12))
                .foregroundColor(Nord.nord3)
                .multilineTextAlignment(.center)
            Spacer()
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
    }

    // MARK: - Tab Bar

    private var tabBar: some View {
        ScrollView(.horizontal, showsIndicators: false) {
            HStack(spacing: 0) {
                ForEach(editorVM.tabs) { tab in
                    tabButton(tab)
                }
            }
        }
        .background(colorScheme == .dark ? Nord.nord1 : Nord.nord5)
    }

    private func tabButton(_ tab: FileTab) -> some View {
        let isActive = editorVM.activeTabID == tab.id
        return HStack(spacing: 6) {
            Image(systemName: tab.iconName)
                .font(.system(size: 10))
                .foregroundColor(isActive ? Nord.nord8 : Nord.nord3)

            Text(tab.filename)
                .font(.system(size: 11, weight: isActive ? .semibold : .regular))
                .foregroundColor(isActive
                    ? (colorScheme == .dark ? Nord.nord4 : Nord.nord0)
                    : Nord.nord3)
                .lineLimit(1)

            if tab.isModified {
                Circle().fill(Nord.nord13).frame(width: 6, height: 6)
            }

            Button {
                editorVM.closeTab(tab.id)
            } label: {
                Image(systemName: "xmark")
                    .font(.system(size: 8, weight: .bold))
                    .foregroundColor(Nord.nord3)
            }
            .buttonStyle(.plain)
        }
        .padding(.horizontal, 12)
        .padding(.vertical, 6)
        .background(isActive
            ? (colorScheme == .dark ? Nord.nord0 : Color.white)
            : Color.clear)
        .onTapGesture { editorVM.activeTabID = tab.id }
    }

    // MARK: - Editor Content

    private var editorContent: some View {
        Group {
            if let index = editorVM.activeTabIndex {
                let tab = editorVM.tabs[index]
                editorBody(for: tab, at: index)
            }
        }
    }

    private func editorBody(for tab: FileTab, at index: Int) -> some View {
        VStack(spacing: 0) {
            // File info bar
            HStack(spacing: 8) {
                Text(tab.languageHint)
                    .font(.system(size: 9, weight: .bold, design: .monospaced))
                    .foregroundColor(Nord.nord8)
                    .padding(.horizontal, 6).padding(.vertical, 2)
                    .background(Nord.nord8.opacity(0.15))
                    .cornerRadius(3)

                Text(tab.url.path)
                    .font(.system(size: 10, design: .monospaced))
                    .foregroundColor(Nord.nord3)
                    .lineLimit(1)
                    .truncationMode(.head)

                Spacer()

                Text("\(tab.content.components(separatedBy: "\n").count) lines")
                    .font(.system(size: 10, design: .monospaced))
                    .foregroundColor(Nord.nord3)

                Button {
                    editorVM.saveActiveTab()
                } label: {
                    HStack(spacing: 3) {
                        Image(systemName: "square.and.arrow.down").font(.system(size: 10))
                        Text("Save").font(.system(size: 10))
                    }
                    .foregroundColor(tab.isModified ? Nord.nord8 : Nord.nord3)
                }
                .buttonStyle(.plain)
                .disabled(!tab.isModified)
                .keyboardShortcut("s", modifiers: .command)
            }
            .padding(.horizontal, 12).padding(.vertical, 6)
            .background(colorScheme == .dark ? Nord.nord1 : Nord.nord5)

            Divider()

            // Text editor with line numbers
            LineNumberedEditor(
                text: Binding(
                    get: { editorVM.tabs[index].content },
                    set: { editorVM.updateContent(tab.id, content: $0) }
                )
            )
        }
    }
}

// MARK: - Line-Numbered Editor

struct LineNumberedEditor: View {
    @Binding var text: String
    @Environment(\.colorScheme) private var colorScheme

    private var lineCount: Int { text.components(separatedBy: "\n").count }

    var body: some View {
        HStack(alignment: .top, spacing: 0) {
            // Line numbers gutter
            ScrollView(.vertical, showsIndicators: false) {
                VStack(alignment: .trailing, spacing: 0) {
                    ForEach(1...max(lineCount, 1), id: \.self) { num in
                        Text("\(num)")
                            .font(.system(size: 12, design: .monospaced))
                            .foregroundColor(Nord.nord3.opacity(0.5))
                            .frame(height: 18)
                    }
                }
                .padding(.top, 8)
                .padding(.horizontal, 8)
            }
            .frame(width: 50)
            .background(colorScheme == .dark ? Nord.nord0.opacity(0.5) : Nord.nord6)

            Divider()

            // Text editor
            TextEditor(text: $text)
                .font(.system(size: 12, design: .monospaced))
                .foregroundColor(colorScheme == .dark ? Nord.nord4 : Nord.nord0)
                .scrollContentBackground(.hidden)
                .background(colorScheme == .dark ? Nord.nord0 : Color.white)
        }
    }
}
