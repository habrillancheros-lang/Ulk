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
        HStack(alignment: .top, spacing: 10) {
            avatar(icon: "person.fill", bg: .blue, fg: .white)
            VStack(alignment: .leading, spacing: 4) {
                header("You")
                Text(message.content)
                    .font(.system(size: 13))
                    .textSelection(.enabled)
            }
            Spacer(minLength: 40)
        }
        .padding(.horizontal, 16).padding(.vertical, 8)
    }

    private var assistantMessage: some View {
        HStack(alignment: .top, spacing: 10) {
            avatar(icon: "pawprint.fill", bg: Color.accentColor, fg: .white)
            VStack(alignment: .leading, spacing: 4) {
                HStack(spacing: 6) {
                    Text("Ulk").font(.system(size: 11, weight: .semibold)).foregroundStyle(.accent)
                    if message.isStreaming {
                        Circle().fill(.green).frame(width: 4, height: 4)
                        Text("Streaming").font(.system(size: 9)).foregroundStyle(.green)
                    } else {
                        Text(message.timestamp, style: .time).font(.system(size: 9)).foregroundStyle(.secondary)
                    }
                }

                if message.content.isEmpty && message.isStreaming {
                    thinkingDots
                } else {
                    richMarkdown(message.content).textSelection(.enabled)
                }
            }
            Spacer(minLength: 20)
        }
        .padding(.horizontal, 16).padding(.vertical, 8)
        .background(.quinary.opacity(0.5))
    }

    private var systemMessage: some View {
        HStack(spacing: 8) {
            Image(systemName: "info.circle.fill").font(.system(size: 10)).foregroundStyle(.accent)
            Text(message.content).font(.system(size: 11)).foregroundStyle(.secondary).italic()
        }
        .padding(.horizontal, 16).padding(.vertical, 6)
    }

    // MARK: - Components

    private func avatar(icon: String, bg: Color, fg: Color) -> some View {
        Circle().fill(bg).frame(width: 24, height: 24)
            .overlay(Image(systemName: icon).font(.system(size: 11)).foregroundStyle(fg))
    }

    private func header(_ name: String) -> some View {
        HStack(spacing: 6) {
            Text(name).font(.system(size: 11, weight: .semibold))
            Text(message.timestamp, style: .time).font(.system(size: 9)).foregroundStyle(.secondary)
        }
    }

    private var thinkingDots: some View {
        HStack(spacing: 4) {
            ForEach(0..<3, id: \.self) { i in
                Circle().fill(Color.accentColor).frame(width: 6, height: 6)
                    .opacity(0.4)
                    .animation(
                        .easeInOut(duration: 0.6).repeatForever().delay(Double(i) * 0.2),
                        value: message.isStreaming
                    )
            }
        }
        .padding(.vertical, 4)
    }

    // MARK: - Rich Markdown Rendering

    @ViewBuilder
    private func richMarkdown(_ text: String) -> some View {
        let blocks = parseBlocks(text)
        VStack(alignment: .leading, spacing: 6) {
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
                    Divider().padding(.vertical, 4)
                }
            }
        }
    }

    private func codeBlock(language: String, content: String) -> some View {
        VStack(alignment: .leading, spacing: 0) {
            if !language.isEmpty {
                Text(language)
                    .font(.system(size: 9, weight: .medium, design: .monospaced))
                    .foregroundStyle(.secondary)
                    .padding(.horizontal, 10)
                    .padding(.top, 6)
                    .padding(.bottom, 2)
            }
            ScrollView(.horizontal, showsIndicators: false) {
                Text(content)
                    .font(.system(size: 12, design: .monospaced))
                    .padding(.horizontal, 10)
                    .padding(.vertical, language.isEmpty ? 10 : 6)
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(.quinary)
        .cornerRadius(6)
        .overlay(RoundedRectangle(cornerRadius: 6).stroke(.quaternary, lineWidth: 1))
    }

    private func headingView(level: Int, content: String) -> some View {
        let fontSize: CGFloat = level == 1 ? 18 : level == 2 ? 16 : 14
        return inlineMarkdown(content)
            .font(.system(size: fontSize, weight: .bold))
            .padding(.top, level == 1 ? 8 : 4)
    }

    private func listItemView(content: String) -> some View {
        HStack(alignment: .firstTextBaseline, spacing: 6) {
            Text("\u{2022}")
                .font(.system(size: 13))
                .foregroundStyle(.accent)
            inlineMarkdown(content)
                .font(.system(size: 13))
        }
        .padding(.leading, 8)
    }

    private func paragraphView(content: String) -> some View {
        inlineMarkdown(content)
            .font(.system(size: 13))
    }

    /// Uses SwiftUI's built-in Markdown support for inline formatting (**bold**, *italic*, `code`, [links])
    private func inlineMarkdown(_ text: String) -> Text {
        // SwiftUI Text supports Markdown natively since macOS 12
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

            // Code block
            if trimmed.hasPrefix("```") {
                let lang = String(trimmed.dropFirst(3)).trimmingCharacters(in: .whitespaces)
                var codeLines: [String] = []
                i += 1
                while i < lines.count {
                    let cl = lines[i]
                    if cl.trimmingCharacters(in: .whitespaces).hasPrefix("```") {
                        i += 1
                        break
                    }
                    codeLines.append(cl)
                    i += 1
                }
                let code = codeLines.joined(separator: "\n").trimmingCharacters(in: .newlines)
                if !code.isEmpty {
                    blocks.append(.code(language: lang, content: code))
                }
                continue
            }

            // Heading
            if trimmed.hasPrefix("#") {
                let hashes = trimmed.prefix(while: { $0 == "#" })
                let level = min(hashes.count, 3)
                let content = String(trimmed.dropFirst(level)).trimmingCharacters(in: .whitespaces)
                if !content.isEmpty {
                    blocks.append(.heading(level: level, content: content))
                }
                i += 1
                continue
            }

            // Divider
            if trimmed == "---" || trimmed == "***" || trimmed == "___" {
                blocks.append(.divider)
                i += 1
                continue
            }

            // List item
            if trimmed.hasPrefix("- ") || trimmed.hasPrefix("* ") || trimmed.hasPrefix("+ ") {
                let content = String(trimmed.dropFirst(2))
                blocks.append(.listItem(content: content))
                i += 1
                continue
            }

            // Numbered list
            if let range = trimmed.range(of: #"^\d+\.\s"#, options: .regularExpression) {
                let content = String(trimmed[range.upperBound...])
                blocks.append(.listItem(content: content))
                i += 1
                continue
            }

            // Empty line — skip
            if trimmed.isEmpty {
                i += 1
                continue
            }

            // Paragraph — collect consecutive non-empty lines
            var paraLines: [String] = [trimmed]
            i += 1
            while i < lines.count {
                let next = lines[i].trimmingCharacters(in: .whitespaces)
                if next.isEmpty || next.hasPrefix("#") || next.hasPrefix("```") ||
                   next.hasPrefix("- ") || next.hasPrefix("* ") || next.hasPrefix("+ ") ||
                   next == "---" || next == "***" || next == "___" ||
                   next.range(of: #"^\d+\.\s"#, options: .regularExpression) != nil {
                    break
                }
                paraLines.append(next)
                i += 1
            }
            blocks.append(.paragraph(content: paraLines.joined(separator: " ")))
        }

        return blocks
    }
}
