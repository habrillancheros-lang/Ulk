import SwiftUI

struct ChatView: View {
    @ObservedObject var viewModel: ChatViewModel
    @Environment(\.colorScheme) private var colorScheme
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
        .background(colorScheme == .dark ? Nord.nord0 : Color.white)
    }

    // MARK: - Toolbar

    private var chatToolbar: some View {
        HStack(spacing: 12) {
            // Working directory with picker
            Button { pickDirectory() } label: {
                HStack(spacing: 4) {
                    Image(systemName: "folder.fill").font(.caption2).foregroundColor(Nord.nord9)
                    Text(viewModel.workingDirectory.lastPathComponent)
                        .font(.system(size: 11, design: .monospaced))
                        .foregroundColor(colorScheme == .dark ? Nord.nord4 : Nord.nord1)
                        .lineLimit(1)
                    Image(systemName: "chevron.down").font(.system(size: 8)).foregroundColor(Nord.nord3)
                }
            }
            .buttonStyle(.plain)
            .help(viewModel.workingDirectory.path)

            Spacer()

            // Conversation title
            Text(viewModel.conversationTitle)
                .font(.system(size: 11, weight: .medium))
                .foregroundColor(Nord.nord3)
                .lineLimit(1)

            Spacer()

            if viewModel.isProcessing {
                HStack(spacing: 4) {
                    ProgressView().controlSize(.mini)
                    Text("Processing...").font(.caption2).foregroundColor(Nord.nord13)
                }
            }

            Button(action: viewModel.clearChat) {
                Image(systemName: "trash").font(.caption).foregroundColor(Nord.nord3)
            }
            .buttonStyle(.plain).help("Clear chat (Cmd+K)")

            if viewModel.isProcessing {
                Button(action: viewModel.cancel) {
                    Image(systemName: "stop.circle.fill").font(.caption).foregroundColor(Nord.nord11)
                }
                .buttonStyle(.plain).help("Cancel (Cmd+.)")
            }
        }
        .padding(.horizontal, 16).padding(.vertical, 8)
        .background(colorScheme == .dark ? Nord.nord1 : Nord.nord6)
    }

    // MARK: - Empty State

    private var emptyState: some View {
        VStack(spacing: 16) {
            Spacer()

            Image(systemName: "pawprint.fill")
                .font(.system(size: 48))
                .foregroundColor(Nord.nord8.opacity(0.4))

            Text("Welcome to Ulk")
                .font(.system(size: 18, weight: .semibold))
                .foregroundColor(colorScheme == .dark ? Nord.nord4 : Nord.nord1)

            Text("Select an agent from the sidebar, use a quick command,\nor type a message below to get started.")
                .font(.system(size: 13))
                .foregroundColor(Nord.nord3)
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
                .foregroundColor(Nord.nord8)
                .padding(.horizontal, 8)
                .padding(.vertical, 3)
                .background(colorScheme == .dark ? Nord.nord2 : Nord.nord5)
                .cornerRadius(4)
            Text(label)
                .font(.system(size: 10))
                .foregroundColor(Nord.nord3)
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
                        .font(.system(size: 13)).foregroundColor(Nord.nord3)
                        .padding(.horizontal, 4).padding(.top, 8)
                }
                TextEditor(text: $viewModel.inputText)
                    .font(.system(size: 13))
                    .foregroundColor(colorScheme == .dark ? Nord.nord4 : Nord.nord0)
                    .scrollContentBackground(.hidden)
                    .focused($inputFocused)
                    .frame(minHeight: 36, maxHeight: 120)
                    .fixedSize(horizontal: false, vertical: true)
            }
            .padding(8)
            .background(colorScheme == .dark ? Nord.nord1 : Nord.nord6)
            .cornerRadius(8)
            .overlay(
                RoundedRectangle(cornerRadius: 8)
                    .stroke(inputFocused ? Nord.nord8 : Nord.nord3.opacity(0.3), lineWidth: inputFocused ? 1.5 : 1)
            )

            Button(action: viewModel.isProcessing ? viewModel.cancel : viewModel.send) {
                Image(systemName: viewModel.isProcessing ? "stop.fill" : "arrow.up.circle.fill")
                    .font(.system(size: 24))
                    .foregroundColor(canSend || viewModel.isProcessing ? Nord.nord8 : Nord.nord3.opacity(0.5))
            }
            .buttonStyle(.plain)
            .disabled(!canSend && !viewModel.isProcessing)
            .keyboardShortcut(.return, modifiers: [])
        }
        .padding(.horizontal, 16).padding(.vertical, 12)
        .background(colorScheme == .dark ? Nord.nord0 : Color.white)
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
