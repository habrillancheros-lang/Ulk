import SwiftUI

/// Embedded terminal-like view for displaying raw CLI output.
/// Used as an alternative to the chat view for direct terminal interaction.
struct TerminalView: View {
    @StateObject private var terminal = TerminalSession()

    @Environment(\.colorScheme) private var colorScheme

    var body: some View {
        VStack(spacing: 0) {
            // Terminal header
            HStack(spacing: 8) {
                // Traffic light dots (decorative)
                HStack(spacing: 6) {
                    Circle().fill(Nord.nord11).frame(width: 10, height: 10)
                    Circle().fill(Nord.nord13).frame(width: 10, height: 10)
                    Circle().fill(Nord.nord14).frame(width: 10, height: 10)
                }

                Spacer()

                Text("Terminal")
                    .font(.system(size: 11, weight: .medium))
                    .foregroundColor(Nord.nord4)

                Spacer()

                Button(action: terminal.clear) {
                    Image(systemName: "trash")
                        .font(.caption)
                        .foregroundColor(Nord.nord3)
                }
                .buttonStyle(.plain)
            }
            .padding(.horizontal, 12)
            .padding(.vertical, 8)
            .background(Nord.nord1)

            // Terminal output
            ScrollViewReader { proxy in
                ScrollView {
                    VStack(alignment: .leading, spacing: 0) {
                        ForEach(Array(terminal.lines.enumerated()), id: \.offset) { index, line in
                            Text(line)
                                .font(.system(size: 12, design: .monospaced))
                                .foregroundColor(Nord.nord4)
                                .textSelection(.enabled)
                                .id(index)
                        }
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding(12)
                }
                .background(Nord.nord0)
                .onChange(of: terminal.lines.count) { _ in
                    withAnimation(.easeOut(duration: 0.1)) {
                        proxy.scrollTo(terminal.lines.count - 1, anchor: .bottom)
                    }
                }
            }

            // Input line
            HStack(spacing: 6) {
                Text(terminal.prompt)
                    .font(.system(size: 12, weight: .medium, design: .monospaced))
                    .foregroundColor(Nord.nord8)

                TextField("", text: $terminal.input)
                    .textFieldStyle(.plain)
                    .font(.system(size: 12, design: .monospaced))
                    .foregroundColor(Nord.nord4)
                    .onSubmit {
                        terminal.execute()
                    }
            }
            .padding(.horizontal, 12)
            .padding(.vertical, 8)
            .background(Nord.nord0)
        }
    }
}

// MARK: - Terminal Session

@MainActor
final class TerminalSession: ObservableObject {
    @Published var lines: [String] = ["Welcome to Ulk Terminal.", ""]
    @Published var input: String = ""

    var prompt: String {
        let dir = FileManager.default.currentDirectoryPath
        let short = (dir as NSString).lastPathComponent
        return "\(short) $"
    }

    func execute() {
        let command = input.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !command.isEmpty else { return }

        lines.append("\(prompt) \(command)")
        input = ""

        // Execute command asynchronously
        Task {
            let result = await runShell(command)
            let outputLines = result.components(separatedBy: "\n")
            lines.append(contentsOf: outputLines)
            lines.append("")
        }
    }

    func clear() {
        lines = [""]
    }

    private func runShell(_ command: String) async -> String {
        await withCheckedContinuation { continuation in
            let proc = Process()
            proc.executableURL = URL(fileURLWithPath: "/bin/zsh")
            proc.arguments = ["-c", command]

            let pipe = Pipe()
            proc.standardOutput = pipe
            proc.standardError = pipe

            proc.terminationHandler = { _ in
                let data = pipe.fileHandleForReading.readDataToEndOfFile()
                let output = String(data: data, encoding: .utf8) ?? ""
                continuation.resume(returning: output.trimmingCharacters(in: .newlines))
            }

            do {
                try proc.run()
            } catch {
                continuation.resume(returning: "Error: \(error.localizedDescription)")
            }
        }
    }
}
