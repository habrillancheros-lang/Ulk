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
        HStack(spacing: DS.Spacing.md) {
            Button { pickDirectory() } label: {
                HStack(spacing: DS.Spacing.xs) {
                    Image(systemName: "folder.fill")
                        .font(.system(size: DS.Icon.tiny))
                        .foregroundStyle(Color.accentColor)
                    Text(viewModel.workingDirectory.lastPathComponent)
                        .font(.system(size: DS.Font.caption, design: .monospaced))
                        .lineLimit(1)
                    Image(systemName: "chevron.down")
                        .font(.system(size: DS.Icon.micro))
                        .foregroundStyle(.tertiary)
                }
            }
            .buttonStyle(.plain)
            .help(viewModel.workingDirectory.path)

            Spacer()

            Text(viewModel.conversationTitle)
                .font(.system(size: DS.Font.caption, weight: .medium))
                .foregroundStyle(.secondary)
                .lineLimit(1)

            Spacer()

            if viewModel.isProcessing {
                HStack(spacing: DS.Spacing.xs) {
                    ProgressView().controlSize(.mini)
                    Text("Processing...")
                        .font(.system(size: DS.Font.small))
                        .foregroundStyle(.yellow)
                }
            }

            Button(action: viewModel.clearChat) {
                Image(systemName: "trash")
                    .font(.system(size: DS.Font.caption))
                    .foregroundStyle(.tertiary)
            }
            .buttonStyle(.plain).help("Clear chat (Cmd+K)")

            if viewModel.isProcessing {
                Button(action: viewModel.cancel) {
                    Image(systemName: "stop.circle.fill")
                        .font(.system(size: DS.Font.caption))
                        .foregroundStyle(.red)
                }
                .buttonStyle(.plain).help("Cancel (Cmd+.)")
            }
        }
        .padding(.horizontal, DS.Spacing.lg)
        .padding(.vertical, DS.Spacing.sm)
        .background(.bar)
    }

    // MARK: - Empty State

    private var emptyState: some View {
        VStack(spacing: DS.Spacing.lg) {
            Spacer()

            Image(systemName: "pawprint.fill")
                .font(.system(size: DS.Icon.hero))
                .foregroundStyle(.quaternary)

            Text("Welcome to Ulk")
                .font(.system(size: DS.Font.heading, weight: .semibold))

            Text("Select an agent from the sidebar, use a quick command,\nor type a message below to get started.")
                .font(.system(size: DS.Font.body))
                .foregroundStyle(.secondary)
                .multilineTextAlignment(.center)

            HStack(spacing: DS.Spacing.md) {
                shortcutHint("Cmd+N", "New Chat")
                shortcutHint("Cmd+O", "Open Project")
                shortcutHint("Cmd+1/2/3", "Browser/Editor/Terminal")
            }
            .padding(.top, DS.Spacing.sm)

            Spacer()
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
    }

    private func shortcutHint(_ key: String, _ label: String) -> some View {
        VStack(spacing: DS.Spacing.xs) {
            Text(key)
                .font(.system(size: DS.Font.small, weight: .medium, design: .monospaced))
                .foregroundStyle(Color.accentColor)
                .padding(.horizontal, DS.Spacing.sm)
                .padding(.vertical, DS.Spacing.xs)
                .background(.quaternary)
                .cornerRadius(DS.Radius.sm)
            Text(label)
                .font(.system(size: DS.Font.small))
                .foregroundStyle(.secondary)
        }
    }

    // MARK: - Messages

    private var messagesArea: some View {
        ScrollViewReader { proxy in
            ScrollView {
                LazyVStack(alignment: .leading, spacing: DS.Spacing.xxs) {
                    ForEach(viewModel.messages) { message in
                        MessageView(message: message).id(message.id)
                    }
                }
                .padding(.vertical, DS.Spacing.md)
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
        HStack(alignment: .bottom, spacing: DS.Spacing.sm) {
            ZStack(alignment: .topLeading) {
                if viewModel.inputText.isEmpty {
                    Text("Message Ulk...")
                        .font(.system(size: DS.Font.body))
                        .foregroundStyle(.tertiary)
                        .padding(.horizontal, DS.Spacing.xs)
                        .padding(.top, DS.Spacing.sm)
                }
                TextEditor(text: $viewModel.inputText)
                    .font(.system(size: DS.Font.body))
                    .scrollContentBackground(.hidden)
                    .focused($inputFocused)
                    .frame(minHeight: DS.Layout.inputMinHeight, maxHeight: DS.Layout.inputMaxHeight)
                    .fixedSize(horizontal: false, vertical: true)
            }
            .padding(DS.Spacing.sm)
            .background(.quinary)
            .cornerRadius(DS.Radius.lg)
            .overlay(
                RoundedRectangle(cornerRadius: DS.Radius.lg)
                    .stroke(inputFocused ? Color.accentColor : Color.secondary.opacity(0.3), lineWidth: inputFocused ? 1.5 : 1)
            )

            Button(action: viewModel.isProcessing ? viewModel.cancel : viewModel.send) {
                Image(systemName: viewModel.isProcessing ? "stop.fill" : "arrow.up.circle.fill")
                    .font(.system(size: DS.Icon.large))
                    .foregroundStyle(canSend || viewModel.isProcessing ? Color.accentColor : Color.secondary.opacity(0.5))
            }
            .buttonStyle(.plain)
            .disabled(!canSend && !viewModel.isProcessing)
            .keyboardShortcut(.return, modifiers: [])
        }
        .padding(.horizontal, DS.Spacing.lg)
        .padding(.vertical, DS.Spacing.md)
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
