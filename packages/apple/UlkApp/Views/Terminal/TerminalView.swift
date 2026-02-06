import SwiftUI

struct TerminalView: View {
    @StateObject private var terminal = TerminalSession()

    var body: some View {
        VStack(spacing: 0) {
            // Header
            HStack(spacing: 8) {
                HStack(spacing: 6) {
                    Circle().fill(.red).frame(width: 10, height: 10)
                    Circle().fill(.yellow).frame(width: 10, height: 10)
                    Circle().fill(.green).frame(width: 10, height: 10)
                }
                Spacer()
                Text("Terminal").font(.system(size: 11, weight: .medium)).foregroundStyle(.secondary)
                Spacer()
                Button(action: terminal.clear) {
                    Image(systemName: "trash").font(.caption).foregroundStyle(.tertiary)
                }
                .buttonStyle(.plain)
            }
            .padding(.horizontal, 12).padding(.vertical, 8)
            .background(.bar)

            // Output
            ScrollViewReader { proxy in
                ScrollView {
                    VStack(alignment: .leading, spacing: 0) {
                        ForEach(Array(terminal.lines.enumerated()), id: \.offset) { index, line in
                            Text(line)
                                .font(.system(size: 12, design: .monospaced))
                                .textSelection(.enabled)
                                .id(index)
                        }
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding(12)
                }
                .onChange(of: terminal.lines.count) { _, _ in
                    withAnimation(.easeOut(duration: 0.1)) {
                        proxy.scrollTo(terminal.lines.count - 1, anchor: .bottom)
                    }
                }
            }

            // Input
            HStack(spacing: 6) {
                Text(terminal.prompt)
                    .font(.system(size: 12, weight: .medium, design: .monospaced))
                    .foregroundStyle(.accent)
                TextField("", text: $terminal.input)
                    .textFieldStyle(.plain)
                    .font(.system(size: 12, design: .monospaced))
                    .onSubmit { terminal.execute() }
            }
            .padding(.horizontal, 12).padding(.vertical, 8)
            .background(.quinary)
        }
    }
}

@MainActor
final class TerminalSession: ObservableObject {
    @Published var lines: [String] = ["Welcome to Ulk Terminal.", ""]
    @Published var input: String = ""

    var prompt: String {
        "\((FileManager.default.currentDirectoryPath as NSString).lastPathComponent) $"
    }

    func execute() {
        let command = input.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !command.isEmpty else { return }
        lines.append("\(prompt) \(command)")
        input = ""
        Task {
            let result = await runShell(command)
            lines.append(contentsOf: result.components(separatedBy: "\n"))
            lines.append("")
        }
    }

    func clear() { lines = [""] }

    private func runShell(_ command: String) async -> String {
        (await ShellExecutor.run(command)).output
    }
}
