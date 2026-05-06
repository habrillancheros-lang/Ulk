import SwiftUI

struct OptionsView: View {
    @Binding var selected: Set<String>

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 20) {
                ForEach(InstallOption.grouped(), id: \.0) { (category, options) in
                    Section {
                        VStack(alignment: .leading, spacing: 8) {
                            ForEach(options) { opt in
                                row(for: opt)
                            }
                        }
                    } header: {
                        Text(category.rawValue.uppercased())
                            .font(.caption).bold()
                            .foregroundStyle(.secondary)
                            .padding(.top, 8)
                    }
                }
            }
        }
    }

    private func row(for opt: InstallOption) -> some View {
        Toggle(isOn: binding(for: opt.id)) {
            HStack(spacing: 8) {
                VStack(alignment: .leading, spacing: 2) {
                    HStack(spacing: 6) {
                        Text(opt.title).font(.body)
                        if opt.recommended {
                            Text("recommended")
                                .font(.caption2)
                                .padding(.horizontal, 6).padding(.vertical, 2)
                                .background(Color.accentColor.opacity(0.15), in: Capsule())
                                .foregroundStyle(Color.accentColor)
                        }
                    }
                    Text(opt.summary).font(.callout).foregroundStyle(.secondary)
                    Text(opt.flag).font(.system(.caption, design: .monospaced))
                        .foregroundStyle(.tertiary)
                }
                Spacer()
            }
            .padding(.vertical, 6)
        }
        .toggleStyle(.switch)
    }

    private func binding(for id: String) -> Binding<Bool> {
        Binding(
            get: { selected.contains(id) },
            set: { isOn in
                if isOn { selected.insert(id) } else { selected.remove(id) }
            }
        )
    }
}
