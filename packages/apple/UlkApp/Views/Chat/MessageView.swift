import SwiftUI

/// Displays a single chat message with role-appropriate styling.
struct MessageView: View {
    let message: ChatMessage

    @Environment(\.colorScheme) private var colorScheme

    var body: some View {
        switch message.role {
        case .user:
            userMessage
        case .assistant:
            assistantMessage
        case .system:
            systemMessage
        }
    }

    // MARK: - User Message

    private var userMessage: some View {
        HStack(alignment: .top, spacing: 10) {
            // Avatar
            Circle()
                .fill(Nord.nord10)
                .frame(width: 24, height: 24)
                .overlay(
                    Image(systemName: "person.fill")
                        .font(.system(size: 11))
                        .foregroundColor(.white)
                )

            VStack(alignment: .leading, spacing: 4) {
                HStack(spacing: 6) {
                    Text("You")
                        .font(.system(size: 11, weight: .semibold))
                        .foregroundColor(colorScheme == .dark ? Nord.nord4 : Nord.nord1)

                    Text(message.timestamp, style: .time)
                        .font(.system(size: 9))
                        .foregroundColor(Nord.nord3)
                }

                Text(message.content)
                    .font(.system(size: 13))
                    .foregroundColor(colorScheme == .dark ? Nord.nord4 : Nord.nord0)
                    .textSelection(.enabled)
            }

            Spacer(minLength: 40)
        }
        .padding(.horizontal, 16)
        .padding(.vertical, 8)
    }

    // MARK: - Assistant Message

    private var assistantMessage: some View {
        HStack(alignment: .top, spacing: 10) {
            // Avatar
            Circle()
                .fill(Nord.nord8)
                .frame(width: 24, height: 24)
                .overlay(
                    Image(systemName: "pawprint.fill")
                        .font(.system(size: 11))
                        .foregroundColor(Nord.nord0)
                )

            VStack(alignment: .leading, spacing: 4) {
                HStack(spacing: 6) {
                    Text("Ulk")
                        .font(.system(size: 11, weight: .semibold))
                        .foregroundColor(Nord.nord8)

                    if message.isStreaming {
                        streamingIndicator
                    } else {
                        Text(message.timestamp, style: .time)
                            .font(.system(size: 9))
                            .foregroundColor(Nord.nord3)
                    }
                }

                if message.content.isEmpty && message.isStreaming {
                    thinkingDots
                } else {
                    codeAwareText(message.content)
                        .textSelection(.enabled)
                }
            }

            Spacer(minLength: 20)
        }
        .padding(.horizontal, 16)
        .padding(.vertical, 8)
        .background(
            (colorScheme == .dark ? Nord.nord1 : Nord.nord6)
                .opacity(0.4)
        )
    }

    // MARK: - System Message

    private var systemMessage: some View {
        HStack(spacing: 8) {
            Image(systemName: "info.circle.fill")
                .font(.system(size: 10))
                .foregroundColor(Nord.nord9)

            Text(message.content)
                .font(.system(size: 11))
                .foregroundColor(Nord.nord3)
                .italic()
        }
        .padding(.horizontal, 16)
        .padding(.vertical, 6)
    }

    // MARK: - Streaming Indicators

    private var streamingIndicator: some View {
        HStack(spacing: 3) {
            Circle().fill(Nord.nord14).frame(width: 4, height: 4)
            Text("Streaming")
                .font(.system(size: 9))
                .foregroundColor(Nord.nord14)
        }
    }

    private var thinkingDots: some View {
        HStack(spacing: 4) {
            ForEach(0..<3, id: \.self) { i in
                Circle()
                    .fill(Nord.nord8)
                    .frame(width: 6, height: 6)
                    .opacity(0.5)
            }
        }
        .padding(.vertical, 4)
    }

    // MARK: - Code-Aware Text Rendering

    /// Simple rendering that detects inline code blocks and renders them differently.
    @ViewBuilder
    private func codeAwareText(_ text: String) -> some View {
        let parts = splitCodeBlocks(text)

        VStack(alignment: .leading, spacing: 6) {
            ForEach(Array(parts.enumerated()), id: \.offset) { _, part in
                if part.isCode {
                    // Code block
                    ScrollView(.horizontal, showsIndicators: false) {
                        Text(part.content)
                            .font(.system(size: 12, design: .monospaced))
                            .foregroundColor(colorScheme == .dark ? Nord.nord4 : Nord.nord0)
                            .padding(10)
                    }
                    .background(colorScheme == .dark ? Nord.nord0 : Nord.nord5)
                    .cornerRadius(6)
                    .overlay(
                        RoundedRectangle(cornerRadius: 6)
                            .stroke(Nord.nord3.opacity(0.3), lineWidth: 1)
                    )
                } else {
                    Text(part.content)
                        .font(.system(size: 13))
                        .foregroundColor(colorScheme == .dark ? Nord.nord4 : Nord.nord0)
                }
            }
        }
    }

    private struct TextPart {
        let content: String
        let isCode: Bool
    }

    /// Split text into alternating prose/code segments based on ``` fences.
    private func splitCodeBlocks(_ text: String) -> [TextPart] {
        let delimiter = "```"
        let segments = text.components(separatedBy: delimiter)
        var parts: [TextPart] = []

        for (i, segment) in segments.enumerated() {
            let trimmed = segment.trimmingCharacters(in: .whitespacesAndNewlines)
            guard !trimmed.isEmpty else { continue }

            let isCode = i % 2 == 1
            let content: String
            if isCode {
                // Strip optional language tag from first line
                let lines = segment.components(separatedBy: "\n")
                if lines.count > 1 {
                    content = lines.dropFirst().joined(separator: "\n")
                        .trimmingCharacters(in: .whitespacesAndNewlines)
                } else {
                    content = trimmed
                }
            } else {
                content = trimmed
            }

            parts.append(TextPart(content: content, isCode: isCode))
        }

        return parts
    }
}
