import SwiftUI

/// Text input field at the bottom of the chat interface.
struct ChatInputView: View {
    @ObservedObject var viewModel: ChatViewModel

    @Environment(\.colorScheme) private var colorScheme
    @FocusState private var isFocused: Bool

    var body: some View {
        HStack(alignment: .bottom, spacing: 10) {
            // Text editor
            ZStack(alignment: .topLeading) {
                if viewModel.inputText.isEmpty {
                    Text("Message Ulk... (Enter to send, Shift+Enter for newline)")
                        .font(.system(size: 13))
                        .foregroundColor(Nord.nord3)
                        .padding(.horizontal, 4)
                        .padding(.top, 8)
                }

                TextEditor(text: $viewModel.inputText)
                    .font(.system(size: 13))
                    .foregroundColor(colorScheme == .dark ? Nord.nord4 : Nord.nord0)
                    .scrollContentBackground(.hidden)
                    .focused($isFocused)
                    .frame(minHeight: 36, maxHeight: 120)
                    .fixedSize(horizontal: false, vertical: true)
            }
            .padding(8)
            .background(colorScheme == .dark ? Nord.nord1 : Nord.nord6)
            .cornerRadius(8)
            .overlay(
                RoundedRectangle(cornerRadius: 8)
                    .stroke(
                        isFocused ? Nord.nord8 : Nord.nord3.opacity(0.3),
                        lineWidth: isFocused ? 1.5 : 1
                    )
            )

            // Send button
            Button(action: viewModel.send) {
                Image(systemName: viewModel.isProcessing ? "stop.fill" : "arrow.up.circle.fill")
                    .font(.system(size: 24))
                    .foregroundColor(
                        canSend ? Nord.nord8 : Nord.nord3.opacity(0.5)
                    )
            }
            .buttonStyle(.plain)
            .disabled(!canSend && !viewModel.isProcessing)
            .keyboardShortcut(.return, modifiers: [])
        }
        .padding(.horizontal, 16)
        .padding(.vertical, 12)
        .background(colorScheme == .dark ? Nord.nord0 : Color.white)
        .onAppear { isFocused = true }
    }

    private var canSend: Bool {
        !viewModel.inputText.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
            && !viewModel.isProcessing
    }
}
