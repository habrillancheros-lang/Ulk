import SwiftUI

struct TerminalView: View {
    @StateObject private var terminal = TerminalSession()

    var body: some View {
        VStack(spacing: 0) {
            // Header
            HStack(spacing: 8) {
                HStack(spacing: 6) {
                    Circle().fill(Nord.nord11).frame(width: 10, height: 10)
                    Circle().fill(Nord.nord13).frame(width: 10, height: 10)
                    Circle().fill(Nord.nord14).frame(width: 10, height: 10)
                }
                Spacer()
                Text("Terminal").font(.system(size: 11, weight: .medium)).foregroundColor(Nord.nord4)
                Spacer()
                Button(action: terminal.clear) {
                    Image(systemName: "trash").font(.caption).foregroundColor(Nord.nord3)
                }
                .buttonStyle(.plain)
            }
            .padding(.horizontal, 12).padding(.vertical, 8)
            .background(Nord.nord1)

            // Output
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
                    .foregroundColor(Nord.nord8)
                TextField("", text: $terminal.input)
                    .textFieldStyle(.plain)
                    .font(.system(size: 12, design: .monospaced))
                    .foregroundColor(Nord.nord4)
                    .onSubmit { terminal.execute() }
            }
            .padding(.horizontal, 12).padding(.vertical, 8)
            .background(Nord.nord0)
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
        await withCheckedContinuation { continuation in
            let proc = Process()
            proc.executableURL = URL(fileURLWithPath: "/bin/zsh")
            proc.arguments = ["-c", command]
            let pipe = Pipe()
            proc.standardOutput = pipe
            proc.standardError = pipe
            proc.terminationHandler = { _ in
                let data = pipe.fileHandleForReading.readDataToEndOfFile()
                continuation.resume(returning: (String(data: data, encoding: .utf8) ?? "").trimmingCharacters(in: .newlines))
            }
            do { try proc.run() }
            catch { continuation.resume(returning: "Error: \(error.localizedDescription)") }
        }
    }
}
