import SwiftUI

struct FileEditorView: View {
    @ObservedObject var editorVM: EditorViewModel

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
                .foregroundStyle(.quaternary)
            Text("No file open")
                .font(.system(size: 14, weight: .medium))
            Text("Select a file from the browser\nor use Cmd+O to open a project")
                .font(.system(size: 12))
                .foregroundStyle(.secondary)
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
        .background(.bar)
    }

    private func tabButton(_ tab: FileTab) -> some View {
        let isActive = editorVM.activeTabID == tab.id
        return HStack(spacing: 6) {
            Image(systemName: tab.iconName)
                .font(.system(size: 10))
                .foregroundStyle(isActive ? Color.accentColor : .secondary)

            Text(tab.filename)
                .font(.system(size: 11, weight: isActive ? .semibold : .regular))
                .foregroundStyle(isActive ? .primary : .secondary)
                .lineLimit(1)

            if tab.isModified {
                Circle().fill(.yellow).frame(width: 6, height: 6)
            }

            Button {
                editorVM.closeTab(tab.id)
            } label: {
                Image(systemName: "xmark")
                    .font(.system(size: 8, weight: .bold))
                    .foregroundStyle(.tertiary)
            }
            .buttonStyle(.plain)
        }
        .padding(.horizontal, 12)
        .padding(.vertical, 6)
        .background(isActive ? .quinary : .clear)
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
                    .foregroundStyle(.accent)
                    .padding(.horizontal, 6).padding(.vertical, 2)
                    .background(Color.accentColor.opacity(0.15))
                    .cornerRadius(3)

                Text(tab.url.path)
                    .font(.system(size: 10, design: .monospaced))
                    .foregroundStyle(.secondary)
                    .lineLimit(1)
                    .truncationMode(.head)

                Spacer()

                Text("\(tab.content.components(separatedBy: "\n").count) lines")
                    .font(.system(size: 10, design: .monospaced))
                    .foregroundStyle(.secondary)

                Button {
                    editorVM.saveActiveTab()
                } label: {
                    HStack(spacing: 3) {
                        Image(systemName: "square.and.arrow.down").font(.system(size: 10))
                        Text("Save").font(.system(size: 10))
                    }
                    .foregroundStyle(tab.isModified ? Color.accentColor : .secondary)
                }
                .buttonStyle(.plain)
                .disabled(!tab.isModified)
                .keyboardShortcut("s", modifiers: .command)
            }
            .padding(.horizontal, 12).padding(.vertical, 6)
            .background(.bar)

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

    private var lineCount: Int { text.components(separatedBy: "\n").count }

    var body: some View {
        HStack(alignment: .top, spacing: 0) {
            // Line numbers gutter
            ScrollView(.vertical, showsIndicators: false) {
                VStack(alignment: .trailing, spacing: 0) {
                    ForEach(1...max(lineCount, 1), id: \.self) { num in
                        Text("\(num)")
                            .font(.system(size: 12, design: .monospaced))
                            .foregroundStyle(.tertiary)
                            .frame(height: 18)
                    }
                }
                .padding(.top, 8)
                .padding(.horizontal, 8)
            }
            .frame(width: 50)
            .background(.quinary)

            Divider()

            // Text editor
            TextEditor(text: $text)
                .font(.system(size: 12, design: .monospaced))
                .scrollContentBackground(.hidden)
        }
    }
}
