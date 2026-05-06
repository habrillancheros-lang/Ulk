import SwiftUI

struct InstallProgressView: View {
    let lines: [String]
    let running: Bool
    let failure: String?

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack {
                if running {
                    ProgressView().controlSize(.small)
                    Text("Installing… (\(lines.count) lines)").foregroundStyle(.secondary)
                } else if let failure {
                    Label(failure, systemImage: "xmark.octagon.fill")
                        .foregroundStyle(.red)
                } else {
                    Label("Install completed", systemImage: "checkmark.seal.fill")
                        .foregroundStyle(.green)
                }
            }
            ScrollViewReader { proxy in
                ScrollView {
                    LazyVStack(alignment: .leading, spacing: 0) {
                        ForEach(Array(lines.enumerated()), id: \.offset) { idx, line in
                            Text(line)
                                .font(.system(.caption, design: .monospaced))
                                .frame(maxWidth: .infinity, alignment: .leading)
                                .padding(.horizontal, 8).padding(.vertical, 1)
                                .id(idx)
                        }
                    }
                }
                .background(Color.black.opacity(0.04))
                .clipShape(RoundedRectangle(cornerRadius: 8))
                .onChange(of: lines.count) { _, count in
                    withAnimation { proxy.scrollTo(count - 1, anchor: .bottom) }
                }
            }
        }
    }
}

struct DoneView: View {
    var body: some View {
        VStack(spacing: 16) {
            Image(systemName: "checkmark.seal.fill")
                .font(.system(size: 48))
                .foregroundStyle(.green)
            Text("Ulk is installed").font(.title2).bold()
            Text("Open the dashboard to manage your skills, MCPs, CLIs and configuration.")
                .multilineTextAlignment(.center)
                .foregroundStyle(.secondary)
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
    }
}
