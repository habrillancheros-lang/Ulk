import SwiftUI
import AppKit

struct SkillsTab: View {
    @EnvironmentObject var systemState: SystemState
    let searchQuery: String

    @State private var skillPendingRemoval: InstalledSkill?
    @State private var working = false
    @State private var actionError: String?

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
                        ForEach(skills.filter(\.bundled)) { row($0) }
                    }
                    let community = skills.filter { !$0.bundled }
                    if !community.isEmpty {
                        Section("Community / opt-in (\(community.count))") {
                            ForEach(community) { row($0) }
                        }
                    }
                }
            }
        }
        .alert(
            "Remove \(skillPendingRemoval?.name ?? "skill")?",
            isPresented: removalAlertBinding,
            presenting: skillPendingRemoval
        ) { skill in
            Button("Remove", role: .destructive) {
                Task { await performRemove(skill) }
            }
            Button("Cancel", role: .cancel) {}
        } message: { skill in
            Text("This will delete \(skill.path) and is irreversible. You can reinstall it later by running ulk install.")
        }
        .alert("Could not remove skill", isPresented: errorAlertBinding) {
            Button("OK", role: .cancel) {}
        } message: {
            Text(actionError ?? "")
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
                NSWorkspace.shared.activateFileViewerSelecting([URL(fileURLWithPath: skill.path)])
            } label: {
                Image(systemName: "folder")
            }
            .buttonStyle(.borderless)
            .help("Reveal in Finder")

            // Bundled skills are managed by `ulk install` — only allow removal
            // of community/opt-in skills (filesystem-owned) from the UI.
            if !skill.bundled {
                Button {
                    skillPendingRemoval = skill
                } label: {
                    Image(systemName: "trash")
                }
                .buttonStyle(.borderless)
                .foregroundStyle(.red)
                .help("Remove this skill")
                .disabled(working)
            }
        }
        .padding(.vertical, 2)
    }

    private var removalAlertBinding: Binding<Bool> {
        Binding(
            get: { skillPendingRemoval != nil },
            set: { if !$0 { skillPendingRemoval = nil } }
        )
    }

    private var errorAlertBinding: Binding<Bool> {
        Binding(
            get: { actionError != nil },
            set: { if !$0 { actionError = nil } }
        )
    }

    @MainActor
    private func performRemove(_ skill: InstalledSkill) async {
        working = true
        defer { working = false }
        do {
            _ = try await systemState.removeSkill(skill)
        } catch {
            actionError = error.localizedDescription
        }
        skillPendingRemoval = nil
    }
}
