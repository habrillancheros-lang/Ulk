import SwiftUI

struct OverviewTab: View {
    @EnvironmentObject var systemState: SystemState
    @State private var doctorReport: DoctorReport?
    @State private var doctorLoading = false
    @State private var doctorError: String?

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 20) {
                statsRow
                healthSection
                if let modules = systemState.snapshot?.statusReport?.enabledModules, !modules.isEmpty {
                    enabledModulesSection(modules)
                }
            }
            .padding(20)
        }
    }

    // MARK: - Stat cards

    private var statsRow: some View {
        let snap = systemState.snapshot
        let report = snap?.statusReport
        return HStack(spacing: 12) {
            StatCard(
                label: "Agents",
                value: report?.agents.map(String.init) ?? "—",
                icon: "person.3.fill",
                color: .blue
            )
            StatCard(
                label: "Skills",
                value: "\(snap?.skillsInstalled.count ?? 0)",
                icon: "sparkles",
                color: .purple
            )
            StatCard(
                label: "MCPs",
                value: "\(snap?.mcpsConfigured.count ?? 0)",
                icon: "network",
                color: .teal
            )
            StatCard(
                label: "CLIs",
                value: cliRatio(snap),
                icon: "terminal.fill",
                color: cliColor(snap)
            )
        }
    }

    private func cliRatio(_ snap: SystemSnapshot?) -> String {
        let required = (snap?.clisDetected ?? []).filter { $0.priority == "required" }
        let installed = required.filter(\.installed).count
        return "\(installed)/\(required.count)"
    }

    private func cliColor(_ snap: SystemSnapshot?) -> Color {
        let required = (snap?.clisDetected ?? []).filter { $0.priority == "required" }
        guard !required.isEmpty else { return .secondary }
        return required.allSatisfy(\.installed) ? .green : .orange
    }

    // MARK: - Health section

    @ViewBuilder
    private var healthSection: some View {
        GroupBox {
            VStack(alignment: .leading, spacing: 10) {
                HStack {
                    Label("System Health", systemImage: "stethoscope")
                        .font(.headline)
                    Spacer()
                    Button("Run doctor") { Task { await fetchDoctor() } }
                        .disabled(doctorLoading)
                }

                if doctorLoading {
                    HStack(spacing: 6) {
                        ProgressView().controlSize(.small)
                        Text("Running ulk doctor…").foregroundStyle(.secondary)
                    }
                    .font(.callout)
                } else if let report = doctorReport {
                    HStack(spacing: 16) {
                        badge(count: report.pass,  label: "pass",  icon: "checkmark.circle.fill", color: .green)
                        badge(count: report.fail,  label: "fail",  icon: "xmark.circle.fill",     color: report.unfixed == 0 ? .secondary : .red)
                        if report.fixed > 0 {
                            badge(count: report.fixed, label: "fixed", icon: "wrench.and.screwdriver.fill", color: .orange)
                        }
                    }
                    if let issues = report.issues, !issues.isEmpty {
                        Divider()
                        ForEach(issues) { issue in
                            HStack(alignment: .top, spacing: 8) {
                                Image(systemName: issue.wasFixed ? "checkmark.circle" : "exclamationmark.triangle")
                                    .foregroundStyle(issue.wasFixed ? .green : .orange)
                                    .frame(width: 16)
                                VStack(alignment: .leading, spacing: 2) {
                                    Text(issue.label).font(.callout)
                                    if let hint = issue.hint {
                                        Text(hint).font(.caption).foregroundStyle(.secondary)
                                    }
                                }
                            }
                        }
                    } else if report.isHealthy {
                        Label("All checks passed", systemImage: "checkmark.seal.fill")
                            .foregroundStyle(.green).font(.callout)
                    }
                } else if let err = doctorError {
                    Label(err, systemImage: "exclamationmark.triangle")
                        .foregroundStyle(.orange).font(.callout)
                } else {
                    Text("Press \"Run doctor\" to check system health.")
                        .foregroundStyle(.secondary).font(.callout)
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(4)
        }
    }

    private func badge(count: Int, label: String, icon: String, color: Color) -> some View {
        HStack(spacing: 4) {
            Image(systemName: icon).foregroundStyle(color)
            Text("\(count) \(label)").font(.callout)
        }
    }

    // MARK: - Enabled modules preview

    private func enabledModulesSection(_ modules: [String]) -> some View {
        GroupBox {
            VStack(alignment: .leading, spacing: 8) {
                Label("Enabled modules (\(modules.count))", systemImage: "puzzlepiece.fill")
                    .font(.headline)
                LazyVGrid(columns: [GridItem(.adaptive(minimum: 160))], spacing: 6) {
                    ForEach(modules, id: \.self) { mod in
                        HStack(spacing: 5) {
                            Circle().fill(.green).frame(width: 6, height: 6)
                            Text(mod)
                                .font(.system(.caption, design: .monospaced))
                                .lineLimit(1)
                        }
                        .padding(.horizontal, 8).padding(.vertical, 4)
                        .background(.green.opacity(0.08), in: RoundedRectangle(cornerRadius: 6))
                    }
                }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(4)
        }
    }

    // MARK: - Data

    private func fetchDoctor() async {
        doctorLoading = true
        doctorError = nil
        defer { doctorLoading = false }
        do {
            doctorReport = try await UlkBridge.shared.doctorReport()
        } catch {
            doctorError = error.localizedDescription
        }
    }
}

// MARK: - Stat card component

private struct StatCard: View {
    let label: String
    let value: String
    let icon: String
    let color: Color

    var body: some View {
        GroupBox {
            VStack(alignment: .leading, spacing: 6) {
                Image(systemName: icon).foregroundStyle(color).font(.title3)
                Text(value)
                    .font(.system(.title2, design: .monospaced)).bold()
                    .minimumScaleFactor(0.6).lineLimit(1)
                Text(label).font(.caption).foregroundStyle(.secondary)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(4)
        }
    }
}
