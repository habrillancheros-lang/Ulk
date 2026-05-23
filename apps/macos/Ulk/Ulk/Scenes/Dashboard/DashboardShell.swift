import SwiftUI

struct DashboardShell: View {
    @EnvironmentObject var systemState: SystemState
    @StateObject private var updateChecker = UpdateChecker.shared
    @State private var search = ""
    @State private var selectedTab: Tab = .overview

    enum Tab: String, CaseIterable, Identifiable {
        case overview = "Overview"
        case skills   = "Skills"
        case mcps     = "MCPs"
        case clis     = "CLIs"
        case modules  = "Modules"
        case config   = "Config"
        var id: String { rawValue }
        var icon: String {
            switch self {
            case .overview: "gauge.with.dots.needle.50percent"
            case .skills:   "sparkles"
            case .mcps:     "network"
            case .clis:     "terminal"
            case .modules:  "puzzlepiece.fill"
            case .config:   "gearshape"
            }
        }
    }

    var body: some View {
        NavigationSplitView {
            sidebar
                .navigationSplitViewColumnWidth(min: 200, ideal: 220, max: 280)
        } detail: {
            VStack(spacing: 0) {
                topBar
                Divider()
                Group {
                    switch selectedTab {
                    case .overview: OverviewTab()
                    case .skills:   SkillsTab(searchQuery: search)
                    case .mcps:     MCPsTab(searchQuery: search)
                    case .clis:     CLIsTab(searchQuery: search)
                    case .modules:  ModulesTab(searchQuery: search)
                    case .config:   ConfigTab()
                    }
                }
                .frame(maxWidth: .infinity, maxHeight: .infinity)
            }
        }
        .task { await updateChecker.checkNow() }
    }

    private var sidebar: some View {
        List(selection: $selectedTab) {
            Section("Manage") {
                ForEach(Tab.allCases) { tab in
                    Label(tab.rawValue, systemImage: tab.icon).tag(tab)
                }
            }
            Section("System") {
                if let snap = systemState.snapshot {
                    LabeledRow("Version", snap.version ?? "unknown")
                    LabeledRow("Binary", snap.ulkBinaryPath?.lastPathSegment ?? "—")
                    LabeledRow("Skills", "\(snap.skillsInstalled.count)")
                }
                updateBadge
            }
            Section {
                Button {
                    Task { await systemState.reload() }
                } label: {
                    Label("Refresh", systemImage: "arrow.clockwise")
                }
            }
        }
        .listStyle(.sidebar)
    }

    @ViewBuilder
    private var updateBadge: some View {
        switch updateChecker.status {
        case .updateAvailable(_, let latest):
            Button {
                Task { await updateChecker.checkNow() }
            } label: {
                Label("Update available: \(latest)", systemImage: "arrow.down.circle.fill")
                    .foregroundStyle(.orange)
            }
            .buttonStyle(.borderless)
        case .downloading(let progress):
            HStack {
                ProgressView(value: progress).controlSize(.small).frame(width: 80)
                Text("Downloading \(Int(progress * 100))%").font(.caption)
            }
            .foregroundStyle(.secondary)
        case .readyToInstall(let v):
            Label("Restart to install \(v)", systemImage: "arrow.triangle.2.circlepath")
                .foregroundStyle(.green)
        case .upToDate(let v):
            Label("Up to date (\(v))", systemImage: "checkmark.seal")
                .foregroundStyle(.secondary)
        case .checking:
            HStack { ProgressView().controlSize(.small); Text("Checking…") }
                .foregroundStyle(.secondary)
        case .failed(let msg):
            Label(msg, systemImage: "exclamationmark.triangle").foregroundStyle(.red)
        case .idle:
            EmptyView()
        }
    }

    private var topBar: some View {
        HStack(spacing: 12) {
            Image(systemName: selectedTab.icon).foregroundStyle(.tint)
            Text(selectedTab.rawValue).font(.title3).bold()
            Spacer()
            TextField("Search…", text: $search)
                .textFieldStyle(.roundedBorder)
                .frame(maxWidth: 280)
        }
        .padding(.horizontal, 20).padding(.vertical, 12)
    }
}

private struct LabeledRow: View {
    let label: String
    let value: String
    init(_ label: String, _ value: String) { self.label = label; self.value = value }
    var body: some View {
        HStack {
            Text(label).foregroundStyle(.secondary)
            Spacer()
            Text(value).font(.system(.callout, design: .monospaced)).lineLimit(1)
        }
    }
}

private extension String {
    var lastPathSegment: String { (self as NSString).lastPathComponent }
}
