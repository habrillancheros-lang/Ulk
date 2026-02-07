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
        VStack(spacing: DS.Spacing.md) {
            Spacer()
            Image(systemName: "doc.text.magnifyingglass")
                .font(.system(size: DS.Icon.hero))
                .foregroundStyle(.quaternary)
            Text("No file open")
                .font(.system(size: DS.Font.subtitle, weight: .medium))
            Text("Select a file from the browser\nor use Cmd+O to open a project")
                .font(.system(size: DS.Font.code))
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
        return HStack(spacing: DS.Spacing.xs) {
            Image(systemName: tab.iconName)
                .font(.system(size: DS.Icon.tiny))
                .foregroundStyle(isActive ? Color.accentColor : .secondary)

            Text(tab.filename)
                .font(.system(size: DS.Font.caption, weight: isActive ? .semibold : .regular))
                .foregroundStyle(isActive ? .primary : .secondary)
                .lineLimit(1)

            if tab.isModified {
                Circle().fill(.yellow).frame(width: DS.Layout.modifiedDot, height: DS.Layout.modifiedDot)
            }

            Button {
                editorVM.closeTab(tab.id)
            } label: {
                Image(systemName: "xmark")
                    .font(.system(size: DS.Icon.micro, weight: .bold))
                    .foregroundStyle(.tertiary)
            }
            .buttonStyle(.plain)
        }
        .padding(.horizontal, DS.Spacing.md)
        .padding(.vertical, DS.Spacing.xs)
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
            HStack(spacing: DS.Spacing.sm) {
                Text(tab.languageHint)
                    .font(.system(size: DS.Font.tiny, weight: .bold, design: .monospaced))
                    .foregroundStyle(.accent)
                    .padding(.horizontal, DS.Spacing.xs).padding(.vertical, DS.Spacing.xxs)
                    .background(Color.accentColor.opacity(0.15))
                    .cornerRadius(DS.Radius.sm)

                Text(tab.url.path)
                    .font(.system(size: DS.Font.small, design: .monospaced))
                    .foregroundStyle(.secondary)
                    .lineLimit(1)
                    .truncationMode(.head)

                Spacer()

                Text("\(tab.content.components(separatedBy: "\n").count) lines")
                    .font(.system(size: DS.Font.small, design: .monospaced))
                    .foregroundStyle(.secondary)

                Button {
                    editorVM.saveActiveTab()
                } label: {
                    HStack(spacing: DS.Spacing.xxs) {
                        Image(systemName: "square.and.arrow.down").font(.system(size: DS.Icon.tiny))
                        Text("Save").font(.system(size: DS.Font.small))
                    }
                    .foregroundStyle(tab.isModified ? Color.accentColor : .secondary)
                }
                .buttonStyle(.plain)
                .disabled(!tab.isModified)
                .keyboardShortcut("s", modifiers: .command)
            }
            .padding(.horizontal, DS.Spacing.md).padding(.vertical, DS.Spacing.xs)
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
                            .font(.system(size: DS.Font.code, design: .monospaced))
                            .foregroundStyle(.tertiary)
                            .frame(height: DS.Layout.lineHeight)
                    }
                }
                .padding(.top, DS.Spacing.sm)
                .padding(.horizontal, DS.Spacing.sm)
            }
            .frame(width: DS.Layout.gutterWidth)
            .background(.quinary)

            Divider()

            // Text editor
            TextEditor(text: $text)
                .font(.system(size: DS.Font.code, design: .monospaced))
                .scrollContentBackground(.hidden)
        }
    }
}
