import SwiftUI

struct MessageView: View {
    let message: ChatMessage
    @Environment(\.colorScheme) private var colorScheme

    var body: some View {
        switch message.role {
        case .user: userMessage
        case .assistant: assistantMessage
        case .system: systemMessage
        }
    }

    private var userMessage: some View {
        HStack(alignment: .top, spacing: 10) {
            avatar(icon: "person.fill", bg: Nord.nord10, fg: .white)
            VStack(alignment: .leading, spacing: 4) {
                header("You", color: colorScheme == .dark ? Nord.nord4 : Nord.nord1)
                Text(message.content)
                    .font(.system(size: 13))
                    .foregroundColor(colorScheme == .dark ? Nord.nord4 : Nord.nord0)
                    .textSelection(.enabled)
            }
            Spacer(minLength: 40)
        }
        .padding(.horizontal, 16).padding(.vertical, 8)
    }

    private var assistantMessage: some View {
        HStack(alignment: .top, spacing: 10) {
            avatar(icon: "pawprint.fill", bg: Nord.nord8, fg: Nord.nord0)
            VStack(alignment: .leading, spacing: 4) {
                HStack(spacing: 6) {
                    Text("Ulk").font(.system(size: 11, weight: .semibold)).foregroundColor(Nord.nord8)
                    if message.isStreaming {
                        Circle().fill(Nord.nord14).frame(width: 4, height: 4)
                        Text("Streaming").font(.system(size: 9)).foregroundColor(Nord.nord14)
                    } else {
                        Text(message.timestamp, style: .time).font(.system(size: 9)).foregroundColor(Nord.nord3)
                    }
                }

                if message.content.isEmpty && message.isStreaming {
                    thinkingDots
                } else {
                    codeAwareText(message.content).textSelection(.enabled)
                }
            }
            Spacer(minLength: 20)
        }
        .padding(.horizontal, 16).padding(.vertical, 8)
        .background((colorScheme == .dark ? Nord.nord1 : Nord.nord6).opacity(0.4))
    }

    private var systemMessage: some View {
        HStack(spacing: 8) {
            Image(systemName: "info.circle.fill").font(.system(size: 10)).foregroundColor(Nord.nord9)
            Text(message.content).font(.system(size: 11)).foregroundColor(Nord.nord3).italic()
        }
        .padding(.horizontal, 16).padding(.vertical, 6)
    }

    // MARK: - Components

    private func avatar(icon: String, bg: Color, fg: Color) -> some View {
        Circle().fill(bg).frame(width: 24, height: 24)
            .overlay(Image(systemName: icon).font(.system(size: 11)).foregroundColor(fg))
    }

    private func header(_ name: String, color: Color) -> some View {
        HStack(spacing: 6) {
            Text(name).font(.system(size: 11, weight: .semibold)).foregroundColor(color)
            Text(message.timestamp, style: .time).font(.system(size: 9)).foregroundColor(Nord.nord3)
        }
    }

    private var thinkingDots: some View {
        HStack(spacing: 4) {
            ForEach(0..<3, id: \.self) { i in
                Circle().fill(Nord.nord8).frame(width: 6, height: 6)
                    .opacity(0.4)
                    .animation(
                        .easeInOut(duration: 0.6).repeatForever().delay(Double(i) * 0.2),
                        value: message.isStreaming
                    )
            }
        }
        .padding(.vertical, 4)
    }

    // MARK: - Code blocks

    @ViewBuilder
    private func codeAwareText(_ text: String) -> some View {
        let parts = splitCodeBlocks(text)
        VStack(alignment: .leading, spacing: 6) {
            ForEach(Array(parts.enumerated()), id: \.offset) { _, part in
                if part.isCode {
                    ScrollView(.horizontal, showsIndicators: false) {
                        Text(part.content)
                            .font(.system(size: 12, design: .monospaced))
                            .foregroundColor(colorScheme == .dark ? Nord.nord4 : Nord.nord0)
                            .padding(10)
                    }
                    .background(colorScheme == .dark ? Nord.nord0 : Nord.nord5)
                    .cornerRadius(6)
                    .overlay(RoundedRectangle(cornerRadius: 6).stroke(Nord.nord3.opacity(0.3), lineWidth: 1))
                } else {
                    Text(part.content)
                        .font(.system(size: 13))
                        .foregroundColor(colorScheme == .dark ? Nord.nord4 : Nord.nord0)
                }
            }
        }
    }

    private func splitCodeBlocks(_ text: String) -> [(content: String, isCode: Bool)] {
        let segments = text.components(separatedBy: "```")
        return segments.enumerated().compactMap { i, segment in
            let trimmed = segment.trimmingCharacters(in: .whitespacesAndNewlines)
            guard !trimmed.isEmpty else { return nil }
            let isCode = i % 2 == 1
            if isCode {
                let lines = segment.components(separatedBy: "\n")
                let content = (lines.count > 1 ? lines.dropFirst().joined(separator: "\n") : segment)
                    .trimmingCharacters(in: .whitespacesAndNewlines)
                return (content, true)
            }
            return (trimmed, false)
        }
    }
}
