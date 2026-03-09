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
        .background(isActive ? AnyShapeStyle(.quinary) : AnyShapeStyle(.clear))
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
                    .foregroundStyle(Color.accentColor)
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

struct LineNumberedEditor: NSViewRepresentable {
    @Binding var text: String

    func makeCoordinator() -> Coordinator { Coordinator(self) }

    func makeNSView(context: Context) -> NSScrollView {
        let scrollView = NSScrollView()
        scrollView.hasVerticalScroller = true
        scrollView.hasHorizontalScroller = false
        scrollView.borderType = .noBorder

        let textView = LineNumberTextView()
        textView.isEditable = true
        textView.isSelectable = true
        textView.allowsUndo = true
        textView.isRichText = false
        textView.font = NSFont.monospacedSystemFont(ofSize: DS.Font.code, weight: .regular)
        textView.textColor = .labelColor
        textView.backgroundColor = .clear
        textView.isVerticallyResizable = true
        textView.isHorizontallyResizable = false
        textView.autoresizingMask = [.width]
        textView.textContainerInset = NSSize(width: DS.Spacing.sm, height: DS.Spacing.sm)
        textView.textContainer?.widthTracksTextView = true
        textView.delegate = context.coordinator
        textView.string = text

        scrollView.documentView = textView

        // Line number ruler
        let ruler = LineNumberRulerView(textView: textView)
        scrollView.verticalRulerView = ruler
        scrollView.hasVerticalRuler = true
        scrollView.rulersVisible = true

        return scrollView
    }

    func updateNSView(_ scrollView: NSScrollView, context: Context) {
        guard let textView = scrollView.documentView as? NSTextView else { return }
        if textView.string != text {
            let selection = textView.selectedRanges
            textView.string = text
            textView.selectedRanges = selection
        }
    }

    final class Coordinator: NSObject, NSTextViewDelegate {
        let parent: LineNumberedEditor

        init(_ parent: LineNumberedEditor) { self.parent = parent }

        func textDidChange(_ notification: Notification) {
            guard let textView = notification.object as? NSTextView else { return }
            parent.text = textView.string
        }
    }
}

// MARK: - NSTextView subclass that notifies ruler on layout

final class LineNumberTextView: NSTextView {
    override func didChangeText() {
        super.didChangeText()
        enclosingScrollView?.verticalRulerView?.needsDisplay = true
    }

    override func setFrameSize(_ newSize: NSSize) {
        super.setFrameSize(newSize)
        enclosingScrollView?.verticalRulerView?.needsDisplay = true
    }
}

// MARK: - Line Number Ruler

final class LineNumberRulerView: NSRulerView {
    private weak var textView: NSTextView?

    init(textView: NSTextView) {
        self.textView = textView
        super.init(scrollView: textView.enclosingScrollView, orientation: .verticalRuler)
        self.ruleThickness = DS.Layout.gutterWidth
        self.clientView = textView

        NotificationCenter.default.addObserver(
            self, selector: #selector(textDidChange), name: NSView.boundsDidChangeNotification,
            object: textView.enclosingScrollView?.contentView
        )
    }

    @available(*, unavailable)
    required init(coder: NSCoder) { fatalError() }

    @objc private func textDidChange(_ notification: Notification) { needsDisplay = true }

    override func drawHashMarksAndLabels(in rect: NSRect) {
        guard let textView,
              let layoutManager = textView.layoutManager,
              let container = textView.textContainer else { return }

        let visibleRect = scrollView?.contentView.bounds ?? .zero
        let attrs: [NSAttributedString.Key: Any] = [
            .font: NSFont.monospacedSystemFont(ofSize: DS.Font.code, weight: .regular),
            .foregroundColor: NSColor.tertiaryLabelColor,
        ]

        let text = textView.string as NSString
        let glyphRange = layoutManager.glyphRange(forBoundingRect: visibleRect, in: container)
        let charRange = layoutManager.characterRange(forGlyphRange: glyphRange, actualGlyphRange: nil)

        var lineNumber = 1
        // Count newlines before visible range
        text.substring(to: charRange.location).enumerateLines { _, _ in lineNumber += 1 }

        var index = charRange.location
        while index < NSMaxRange(charRange) {
            let lineRange = text.lineRange(for: NSRange(location: index, length: 0))
            let glyphRange = layoutManager.glyphRange(forCharacterRange: lineRange, actualCharacterRange: nil)
            var lineRect = layoutManager.boundingRect(forGlyphRange: glyphRange, in: container)
            lineRect.origin.y += textView.textContainerInset.height - visibleRect.origin.y

            let numStr = "\(lineNumber)" as NSString
            let strSize = numStr.size(withAttributes: attrs)
            let drawPoint = NSPoint(
                x: ruleThickness - strSize.width - DS.Spacing.sm,
                y: lineRect.origin.y + (lineRect.height - strSize.height) / 2
            )
            numStr.draw(at: drawPoint, withAttributes: attrs)

            lineNumber += 1
            index = NSMaxRange(lineRange)
        }
    }
}
