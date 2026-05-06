import SwiftUI

struct SkillsTab: View {
    @EnvironmentObject var systemState: SystemState
    let searchQuery: String

    private var skills: [InstalledSkill] {
        let all = systemState.snapshot?.skillsInstalled ?? []
        guard !searchQuery.isEmpty else { return all }
        return all.filter { $0.name.localizedCaseInsensitiveContains(searchQuery) }
    }

    var body: some View {
        Group {
            if skills.isEmpty {
                EmptyState(
                    icon: "sparkles",
                    title: "No skills installed",
                    detail: "Run the installer or use ./install.sh --with-* to add skills.")
            } else {
                List {
                    Section("Bundled (\(skills.filter(\.bundled).count))") {
                        ForEach(skills.filter(\.bundled)) { skill in
                            row(skill)
                        }
                    }
                    let community = skills.filter { !$0.bundled }
                    if !community.isEmpty {
                        Section("Community / opt-in (\(community.count))") {
                            ForEach(community) { skill in
                                row(skill)
                            }
                        }
                    }
                }
            }
        }
    }

    private func row(_ skill: InstalledSkill) -> some View {
        HStack(spacing: 10) {
            Image(systemName: skill.bundled ? "shippingbox.fill" : "puzzlepiece.extension")
                .foregroundStyle(skill.bundled ? .blue : .purple)
            VStack(alignment: .leading, spacing: 2) {
                Text(skill.name).font(.headline)
                Text(skill.path).font(.caption).foregroundStyle(.secondary)
                    .lineLimit(1).truncationMode(.middle)
            }
            Spacer()
            Button {
                NSWorkspace.shared.open(URL(fileURLWithPath: skill.path))
            } label: {
                Image(systemName: "folder")
            }
            .buttonStyle(.borderless)
            .help("Reveal in Finder")
        }
        .padding(.vertical, 2)
    }
}
