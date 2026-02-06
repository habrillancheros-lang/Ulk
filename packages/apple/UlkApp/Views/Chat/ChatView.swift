import SwiftUI

/// Main chat interface — displays messages and input field, inspired by Zed's AI panel.
struct ChatView: View {
    @ObservedObject var viewModel: ChatViewModel

    @Environment(\.colorScheme) private var colorScheme

    var body: some View {
        VStack(spacing: 0) {
            // Toolbar
            chatToolbar

            Divider()

            // Messages
            messagesArea

            Divider()

            // Input
            ChatInputView(viewModel: viewModel)
        }
        .background(colorScheme == .dark ? Nord.nord0 : Color.white)
    }

    // MARK: - Toolbar

    private var chatToolbar: some View {
        HStack(spacing: 12) {
            // Working directory
            HStack(spacing: 4) {
                Image(systemName: "folder.fill")
                    .font(.caption2)
                    .foregroundColor(Nord.nord9)

                Text(viewModel.workingDirectory.lastPathComponent)
                    .font(.system(size: 11, design: .monospaced))
                    .foregroundColor(colorScheme == .dark ? Nord.nord4 : Nord.nord1)
                    .lineLimit(1)
            }

            Spacer()

            // Context indicator
            if viewModel.isProcessing {
                HStack(spacing: 4) {
                    ProgressView()
                        .controlSize(.mini)
                    Text("Processing...")
                        .font(.caption2)
                        .foregroundColor(Nord.nord13)
                }
            }

            // Clear button
            Button(action: viewModel.clearChat) {
                Image(systemName: "trash")
                    .font(.caption)
                    .foregroundColor(Nord.nord3)
            }
            .buttonStyle(.plain)
            .help("Clear chat")

            // Cancel button (when processing)
            if viewModel.isProcessing {
                Button(action: viewModel.cancel) {
                    Image(systemName: "stop.circle.fill")
                        .font(.caption)
                        .foregroundColor(Nord.nord11)
                }
                .buttonStyle(.plain)
                .help("Cancel current operation")
            }
        }
        .padding(.horizontal, 16)
        .padding(.vertical, 8)
        .background(colorScheme == .dark ? Nord.nord1 : Nord.nord6)
    }

    // MARK: - Messages

    private var messagesArea: some View {
        ScrollViewReader { proxy in
            ScrollView {
                LazyVStack(alignment: .leading, spacing: 2) {
                    ForEach(viewModel.messages) { message in
                        MessageView(message: message)
                            .id(message.id)
                    }
                }
                .padding(.vertical, 12)
            }
            .onChange(of: viewModel.messages.count) { _ in
                if let lastID = viewModel.messages.last?.id {
                    withAnimation(.easeOut(duration: 0.15)) {
                        proxy.scrollTo(lastID, anchor: .bottom)
                    }
                }
            }
        }
    }
}
