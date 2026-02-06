import SwiftUI

struct ChatView: View {
    @ObservedObject var viewModel: ChatViewModel
    @FocusState private var inputFocused: Bool

    var body: some View {
        VStack(spacing: 0) {
            chatToolbar
            Divider()

            if viewModel.messages.count <= 1 && !viewModel.isProcessing {
                emptyState
            } else {
                messagesArea
            }

            Divider()
            inputBar
        }
    }

    // MARK: - Toolbar

    private var chatToolbar: some View {
        HStack(spacing: 12) {
            // Working directory with picker
            Button { pickDirectory() } label: {
                HStack(spacing: 4) {
                    Image(systemName: "folder.fill").font(.caption2).foregroundStyle(.accent)
                    Text(viewModel.workingDirectory.lastPathComponent)
                        .font(.system(size: 11, design: .monospaced))
                        .lineLimit(1)
                    Image(systemName: "chevron.down").font(.system(size: 8)).foregroundStyle(.tertiary)
                }
            }
            .buttonStyle(.plain)
            .help(viewModel.workingDirectory.path)

            Spacer()

            // Conversation title
            Text(viewModel.conversationTitle)
                .font(.system(size: 11, weight: .medium))
                .foregroundStyle(.secondary)
                .lineLimit(1)

            Spacer()

            if viewModel.isProcessing {
                HStack(spacing: 4) {
                    ProgressView().controlSize(.mini)
                    Text("Processing...").font(.caption2).foregroundStyle(.yellow)
                }
            }

            Button(action: viewModel.clearChat) {
                Image(systemName: "trash").font(.caption).foregroundStyle(.tertiary)
            }
            .buttonStyle(.plain).help("Clear chat (Cmd+K)")

            if viewModel.isProcessing {
                Button(action: viewModel.cancel) {
                    Image(systemName: "stop.circle.fill").font(.caption).foregroundStyle(.red)
                }
                .buttonStyle(.plain).help("Cancel (Cmd+.)")
            }
        }
        .padding(.horizontal, 16).padding(.vertical, 8)
        .background(.bar)
    }

    // MARK: - Empty State

    private var emptyState: some View {
        VStack(spacing: 16) {
            Spacer()

            Image(systemName: "pawprint.fill")
                .font(.system(size: 48))
                .foregroundStyle(.quaternary)

            Text("Welcome to Ulk")
                .font(.system(size: 18, weight: .semibold))

            Text("Select an agent from the sidebar, use a quick command,\nor type a message below to get started.")
                .font(.system(size: 13))
                .foregroundStyle(.secondary)
                .multilineTextAlignment(.center)

            HStack(spacing: 12) {
                shortcutHint("Cmd+N", "New Chat")
                shortcutHint("Cmd+O", "Open Project")
                shortcutHint("Cmd+1/2/3", "Browser/Editor/Terminal")
            }
            .padding(.top, 8)

            Spacer()
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
    }

    private func shortcutHint(_ key: String, _ label: String) -> some View {
        VStack(spacing: 4) {
            Text(key)
                .font(.system(size: 10, weight: .medium, design: .monospaced))
                .foregroundStyle(.accent)
                .padding(.horizontal, 8)
                .padding(.vertical, 3)
                .background(.quaternary)
                .cornerRadius(4)
            Text(label)
                .font(.system(size: 10))
                .foregroundStyle(.secondary)
        }
    }

    // MARK: - Messages

    private var messagesArea: some View {
        ScrollViewReader { proxy in
            ScrollView {
                LazyVStack(alignment: .leading, spacing: 2) {
                    ForEach(viewModel.messages) { message in
                        MessageView(message: message).id(message.id)
                    }
                }
                .padding(.vertical, 12)
            }
            .onChange(of: viewModel.messages.count) { _, _ in
                if let lastID = viewModel.messages.last?.id {
                    withAnimation(.easeOut(duration: 0.15)) {
                        proxy.scrollTo(lastID, anchor: .bottom)
                    }
                }
            }
        }
    }

    // MARK: - Input Bar

    private var inputBar: some View {
        HStack(alignment: .bottom, spacing: 10) {
            ZStack(alignment: .topLeading) {
                if viewModel.inputText.isEmpty {
                    Text("Message Ulk...")
                        .font(.system(size: 13)).foregroundStyle(.tertiary)
                        .padding(.horizontal, 4).padding(.top, 8)
                }
                TextEditor(text: $viewModel.inputText)
                    .font(.system(size: 13))
                    .scrollContentBackground(.hidden)
                    .focused($inputFocused)
                    .frame(minHeight: 36, maxHeight: 120)
                    .fixedSize(horizontal: false, vertical: true)
            }
            .padding(8)
            .background(.quinary)
            .cornerRadius(8)
            .overlay(
                RoundedRectangle(cornerRadius: 8)
                    .stroke(inputFocused ? Color.accentColor : Color.secondary.opacity(0.3), lineWidth: inputFocused ? 1.5 : 1)
            )

            Button(action: viewModel.isProcessing ? viewModel.cancel : viewModel.send) {
                Image(systemName: viewModel.isProcessing ? "stop.fill" : "arrow.up.circle.fill")
                    .font(.system(size: 24))
                    .foregroundStyle(canSend || viewModel.isProcessing ? Color.accentColor : Color.secondary.opacity(0.5))
            }
            .buttonStyle(.plain)
            .disabled(!canSend && !viewModel.isProcessing)
            .keyboardShortcut(.return, modifiers: [])
        }
        .padding(.horizontal, 16).padding(.vertical, 12)
        .onAppear { inputFocused = true }
    }

    private var canSend: Bool {
        !viewModel.inputText.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty && !viewModel.isProcessing
    }

    // MARK: - Actions

    private func pickDirectory() {
        let panel = NSOpenPanel()
        panel.title = "Choose Working Directory"
        panel.canChooseFiles = false
        panel.canChooseDirectories = true
        panel.allowsMultipleSelection = false
        panel.directoryURL = viewModel.workingDirectory
        if panel.runModal() == .OK, let url = panel.url {
            viewModel.changeWorkingDirectory(url)
        }
    }
}
