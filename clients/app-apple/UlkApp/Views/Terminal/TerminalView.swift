import SwiftUI

struct TerminalView: View {
    let workingDirectory: URL
    @StateObject private var terminal = TerminalSession()

    var body: some View {
        VStack(spacing: 0) {
            // Header
            HStack(spacing: DS.Spacing.sm) {
                HStack(spacing: DS.Spacing.xs) {
                    Circle().fill(.red).frame(width: DS.Layout.trafficLight, height: DS.Layout.trafficLight)
                    Circle().fill(.yellow).frame(width: DS.Layout.trafficLight, height: DS.Layout.trafficLight)
                    Circle().fill(.green).frame(width: DS.Layout.trafficLight, height: DS.Layout.trafficLight)
                }
                Spacer()
                Text("Terminal").font(.system(size: DS.Font.caption, weight: .medium)).foregroundStyle(.secondary)
                Spacer()
                Button(action: terminal.clear) {
                    Image(systemName: "trash").font(.system(size: DS.Font.caption)).foregroundStyle(.tertiary)
                }
                .buttonStyle(.plain)
            }
            .padding(.horizontal, DS.Spacing.md).padding(.vertical, DS.Spacing.sm)
            .background(.bar)

            // Output
            ScrollViewReader { proxy in
                ScrollView {
                    VStack(alignment: .leading, spacing: 0) {
                        ForEach(Array(terminal.lines.enumerated()), id: \.offset) { index, line in
                            Text(line)
                                .font(.system(size: DS.Font.code, design: .monospaced))
                                .textSelection(.enabled)
                                .id(index)
                        }
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding(DS.Spacing.md)
                }
                .onChange(of: terminal.lines.count) { _, _ in
                    withAnimation(.easeOut(duration: 0.1)) {
                        proxy.scrollTo(terminal.lines.count - 1, anchor: .bottom)
                    }
                }
            }

            // Input
            HStack(spacing: DS.Spacing.xs) {
                Text(terminal.prompt)
                    .font(.system(size: DS.Font.code, weight: .medium, design: .monospaced))
                    .foregroundStyle(Color.accentColor)
                TextField("", text: $terminal.input)
                    .textFieldStyle(.plain)
                    .font(.system(size: DS.Font.code, design: .monospaced))
                    .onSubmit { terminal.execute(at: workingDirectory) }
            }
            .padding(.horizontal, DS.Spacing.md).padding(.vertical, DS.Spacing.sm)
            .background(.quinary)
        }
        .onAppear { terminal.updateDirectory(workingDirectory) }
        .onChange(of: workingDirectory) { _, newDir in terminal.updateDirectory(newDir) }
    }
}

@MainActor
final class TerminalSession: ObservableObject {
    @Published var lines: [String] = ["Welcome to Ulk Terminal.", ""]
    @Published var input: String = ""
    @Published var directoryName: String = "~"

    var prompt: String { "\(directoryName) $" }

    func updateDirectory(_ url: URL) {
        directoryName = url.lastPathComponent
    }

    func execute(at directory: URL) {
        let command = input.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !command.isEmpty else { return }
        lines.append("\(prompt) \(command)")
        input = ""
        Task {
            let result = await ShellExecutor.run(command, at: directory)
            lines.append(contentsOf: result.output.components(separatedBy: "\n"))
            lines.append("")
        }
    }

    func clear() { lines = [""] }
}
