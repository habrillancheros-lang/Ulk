import SwiftUI

struct MessageView: View {
    let message: ChatMessage

    var body: some View {
        switch message.role {
        case .user: userMessage
        case .assistant: assistantMessage
        case .system: systemMessage
        }
    }

    private var userMessage: some View {
        HStack(alignment: .top, spacing: DS.Spacing.sm) {
            avatar(icon: "person.fill", bg: .blue, fg: .white)
            VStack(alignment: .leading, spacing: DS.Spacing.xs) {
                header("You")
                Text(message.content)
                    .font(.system(size: DS.Font.body))
                    .textSelection(.enabled)
            }
            Spacer(minLength: 40)
        }
        .padding(.horizontal, DS.Spacing.lg)
        .padding(.vertical, DS.Spacing.sm)
    }

    private var assistantMessage: some View {
        HStack(alignment: .top, spacing: DS.Spacing.sm) {
            avatar(icon: "pawprint.fill", bg: Color.accentColor, fg: .white)
            VStack(alignment: .leading, spacing: DS.Spacing.xs) {
                HStack(spacing: DS.Spacing.xs) {
                    Text("Ulk")
                        .font(.system(size: DS.Font.caption, weight: .semibold))
                        .foregroundStyle(Color.accentColor)
                    if message.isStreaming {
                        Circle().fill(.green)
                            .frame(width: DS.Layout.streamingDot, height: DS.Layout.streamingDot)
                        Text("Streaming")
                            .font(.system(size: DS.Font.tiny))
                            .foregroundStyle(.green)
                    } else {
                        Text(message.timestamp, style: .time)
                            .font(.system(size: DS.Font.tiny))
                            .foregroundStyle(.secondary)
                    }
                }

                if message.content.isEmpty && message.isStreaming {
                    thinkingDots
                } else {
                    richMarkdown(message.content).textSelection(.enabled)
                }
            }
            Spacer(minLength: DS.Spacing.xl)
        }
        .padding(.horizontal, DS.Spacing.lg)
        .padding(.vertical, DS.Spacing.sm)
        .background(.quinary.opacity(0.5))
    }

    private var systemMessage: some View {
        HStack(spacing: DS.Spacing.sm) {
            Image(systemName: "info.circle.fill")
                .font(.system(size: DS.Icon.tiny))
                .foregroundStyle(Color.accentColor)
            Text(message.content)
                .font(.system(size: DS.Font.caption))
                .foregroundStyle(.secondary)
                .italic()
        }
        .padding(.horizontal, DS.Spacing.lg)
        .padding(.vertical, DS.Spacing.xs)
    }

    // MARK: - Components

    private func avatar(icon: String, bg: Color, fg: Color) -> some View {
        Circle().fill(bg)
            .frame(width: DS.Layout.avatarSize, height: DS.Layout.avatarSize)
            .overlay(
                Image(systemName: icon)
                    .font(.system(size: DS.Icon.small))
                    .foregroundStyle(fg)
            )
    }

    private func header(_ name: String) -> some View {
        HStack(spacing: DS.Spacing.xs) {
            Text(name).font(.system(size: DS.Font.caption, weight: .semibold))
            Text(message.timestamp, style: .time)
                .font(.system(size: DS.Font.tiny))
                .foregroundStyle(.secondary)
        }
    }

    private var thinkingDots: some View {
        ThinkingDotsView()
            .padding(.vertical, DS.Spacing.xs)
    }

    // MARK: - Rich Markdown Rendering

    @ViewBuilder
    private func richMarkdown(_ text: String) -> some View {
        let blocks = parseBlocks(text)
        VStack(alignment: .leading, spacing: DS.Spacing.xs) {
            ForEach(Array(blocks.enumerated()), id: \.offset) { _, block in
                switch block {
                case .code(let lang, let content):
                    codeBlock(language: lang, content: content)
                case .heading(let level, let content):
                    headingView(level: level, content: content)
                case .listItem(let content):
                    listItemView(content: content)
                case .paragraph(let content):
                    paragraphView(content: content)
                case .divider:
                    Divider().padding(.vertical, DS.Spacing.xs)
                }
            }
        }
    }

    private func codeBlock(language: String, content: String) -> some View {
        VStack(alignment: .leading, spacing: 0) {
            if !language.isEmpty {
                Text(language)
                    .font(.system(size: DS.Font.tiny, weight: .medium, design: .monospaced))
                    .foregroundStyle(.secondary)
                    .padding(.horizontal, DS.Spacing.sm)
                    .padding(.top, DS.Spacing.xs)
                    .padding(.bottom, DS.Spacing.xxs)
            }
            ScrollView(.horizontal, showsIndicators: false) {
                Text(content)
                    .font(.system(size: DS.Font.code, design: .monospaced))
                    .padding(.horizontal, DS.Spacing.sm)
                    .padding(.vertical, language.isEmpty ? DS.Spacing.sm : DS.Spacing.xs)
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(.quinary)
        .cornerRadius(DS.Radius.md)
        .overlay(RoundedRectangle(cornerRadius: DS.Radius.md).stroke(.quaternary, lineWidth: 1))
    }

    private func headingView(level: Int, content: String) -> some View {
        let fontSize: CGFloat = level == 1 ? DS.Font.heading : level == 2 ? DS.Font.title : DS.Font.subtitle
        return inlineMarkdown(content)
            .font(.system(size: fontSize, weight: .bold))
            .padding(.top, level == 1 ? DS.Spacing.sm : DS.Spacing.xs)
    }

    private func listItemView(content: String) -> some View {
        HStack(alignment: .firstTextBaseline, spacing: DS.Spacing.xs) {
            Text("\u{2022}")
                .font(.system(size: DS.Font.body))
                .foregroundStyle(Color.accentColor)
            inlineMarkdown(content)
                .font(.system(size: DS.Font.body))
        }
        .padding(.leading, DS.Spacing.sm)
    }

    private func paragraphView(content: String) -> some View {
        inlineMarkdown(content)
            .font(.system(size: DS.Font.body))
    }

    private func inlineMarkdown(_ text: String) -> Text {
        if let attributed = try? AttributedString(markdown: text, options: .init(interpretedSyntax: .inlineOnlyPreservingWhitespace)) {
            return Text(attributed)
        }
        return Text(text)
    }

    // MARK: - Block Parser

    private enum Block {
        case code(language: String, content: String)
        case heading(level: Int, content: String)
        case listItem(content: String)
        case paragraph(content: String)
        case divider
    }

    private func parseBlocks(_ text: String) -> [Block] {
        var blocks: [Block] = []
        let lines = text.components(separatedBy: "\n")
        var i = 0

        while i < lines.count {
            let line = lines[i]
            let trimmed = line.trimmingCharacters(in: .whitespaces)

            if trimmed.hasPrefix("```") {
                let lang = String(trimmed.dropFirst(3)).trimmingCharacters(in: .whitespaces)
                var codeLines: [String] = []
                i += 1
                while i < lines.count {
                    let cl = lines[i]
                    if cl.trimmingCharacters(in: .whitespaces).hasPrefix("```") { i += 1; break }
                    codeLines.append(cl)
                    i += 1
                }
                let code = codeLines.joined(separator: "\n").trimmingCharacters(in: .newlines)
                if !code.isEmpty { blocks.append(.code(language: lang, content: code)) }
                continue
            }

            if trimmed.hasPrefix("#") {
                let hashes = trimmed.prefix(while: { $0 == "#" })
                let level = min(hashes.count, 3)
                let content = String(trimmed.dropFirst(level)).trimmingCharacters(in: .whitespaces)
                if !content.isEmpty { blocks.append(.heading(level: level, content: content)) }
                i += 1; continue
            }

            if trimmed == "---" || trimmed == "***" || trimmed == "___" {
                blocks.append(.divider); i += 1; continue
            }

            if trimmed.hasPrefix("- ") || trimmed.hasPrefix("* ") || trimmed.hasPrefix("+ ") {
                blocks.append(.listItem(content: String(trimmed.dropFirst(2)))); i += 1; continue
            }

            if let range = trimmed.range(of: #"^\d+\.\s"#, options: .regularExpression) {
                blocks.append(.listItem(content: String(trimmed[range.upperBound...]))); i += 1; continue
            }

            if trimmed.isEmpty { i += 1; continue }

            var paraLines: [String] = [trimmed]
            i += 1
            while i < lines.count {
                let next = lines[i].trimmingCharacters(in: .whitespaces)
                if next.isEmpty || next.hasPrefix("#") || next.hasPrefix("```") ||
                   next.hasPrefix("- ") || next.hasPrefix("* ") || next.hasPrefix("+ ") ||
                   next == "---" || next == "***" || next == "___" ||
                   next.range(of: #"^\d+\.\s"#, options: .regularExpression) != nil { break }
                paraLines.append(next)
                i += 1
            }
            blocks.append(.paragraph(content: paraLines.joined(separator: " ")))
        }

        return blocks
    }
}

// MARK: - Thinking Dots (pulsating animation)

private struct ThinkingDotsView: View {
    @State private var isAnimating = false

    var body: some View {
        HStack(spacing: DS.Spacing.xs) {
            ForEach(0..<3, id: \.self) { i in
                Circle().fill(Color.accentColor)
                    .frame(width: DS.Layout.modifiedDot, height: DS.Layout.modifiedDot)
                    .opacity(isAnimating ? 1.0 : 0.3)
                    .animation(
                        .easeInOut(duration: 0.6).repeatForever(autoreverses: true).delay(Double(i) * 0.2),
                        value: isAnimating
                    )
            }
        }
        .onAppear { isAnimating = true }
    }
}
