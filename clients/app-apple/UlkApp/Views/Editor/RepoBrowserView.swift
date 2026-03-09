import SwiftUI

struct RepoBrowserView: View {
    let rootURL: URL
    let onOpenFile: (URL) -> Void

    @StateObject private var tree = FileTreeModel()

    var body: some View {
        VStack(spacing: 0) {
            // Header
            HStack(spacing: DS.Spacing.sm) {
                Image(systemName: "folder.fill").font(.system(size: DS.Font.caption)).foregroundStyle(Color.accentColor)
                Text(rootURL.lastPathComponent)
                    .font(.system(size: DS.Font.caption, weight: .semibold))
                    .lineLimit(1)
                Spacer()
                Button { tree.load(rootURL) } label: {
                    Image(systemName: "arrow.clockwise").font(.system(size: DS.Font.tiny)).foregroundStyle(.tertiary)
                }
                .buttonStyle(.plain).help("Refresh")
            }
            .padding(.horizontal, DS.Spacing.md).padding(.vertical, DS.Spacing.sm)
            .background(.bar)

            Divider()

            // Tree
            if tree.nodes.isEmpty {
                VStack(spacing: DS.Spacing.sm) {
                    Spacer()
                    Image(systemName: "folder.badge.questionmark")
                        .font(.system(size: DS.Icon.hero)).foregroundStyle(.quaternary)
                    Text("No files loaded")
                        .font(.system(size: DS.Font.caption)).foregroundStyle(.secondary)
                    Spacer()
                }
                .frame(maxWidth: .infinity)
            } else {
                ScrollView {
                    LazyVStack(alignment: .leading, spacing: 0) {
                        ForEach(tree.visibleNodes) { node in
                            FileNodeRow(node: node, onTap: {
                                if node.isDirectory {
                                    tree.toggle(node)
                                } else {
                                    onOpenFile(node.url)
                                }
                            })
                        }
                    }
                    .padding(.vertical, DS.Spacing.xs)
                }
            }
        }
        .onAppear { tree.load(rootURL) }
        .onChange(of: rootURL) { _, newURL in tree.load(newURL) }
    }
}

// MARK: - File Node

struct FileNode: Identifiable {
    let id = UUID()
    let url: URL
    let name: String
    let isDirectory: Bool
    let depth: Int
    var isExpanded: Bool = false
    var children: [FileNode] = []
    var childrenLoaded: Bool = false

    var iconName: String {
        if isDirectory { return isExpanded ? "folder.fill" : "folder" }
        return url.fileIcon
    }

    var iconColor: Color {
        if isDirectory { return .accentColor }
        return url.fileIconColor
    }
}

// MARK: - File Node Row

struct FileNodeRow: View {
    let node: FileNode
    let onTap: () -> Void

    @State private var isHovered = false

    var body: some View {
        Button(action: onTap) {
            HStack(spacing: DS.Spacing.xs) {
                // Indent
                Spacer().frame(width: CGFloat(node.depth) * DS.Layout.fileTreeIndent)

                // Chevron for directories
                if node.isDirectory {
                    Image(systemName: node.isExpanded ? "chevron.down" : "chevron.right")
                        .font(.system(size: DS.Icon.micro, weight: .bold))
                        .foregroundStyle(.tertiary)
                        .frame(width: DS.Layout.chevronFrame)
                } else {
                    Spacer().frame(width: DS.Layout.chevronFrame)
                }

                Image(systemName: node.iconName)
                    .font(.system(size: DS.Icon.small))
                    .foregroundStyle(node.iconColor)
                    .frame(width: DS.Layout.iconFrame)

                Text(node.name)
                    .font(.system(size: DS.Font.code))
                    .lineLimit(1)
                    .truncationMode(.middle)

                Spacer()
            }
            .padding(.vertical, DS.Spacing.xxs)
            .padding(.horizontal, DS.Spacing.sm)
            .background(isHovered ? AnyShapeStyle(.quaternary) : AnyShapeStyle(.clear))
            .cornerRadius(DS.Radius.sm)
        }
        .buttonStyle(.plain)
        .onHover { isHovered = $0 }
    }
}

// MARK: - File Tree Model

@MainActor
final class FileTreeModel: ObservableObject {

    @Published var nodes: [FileNode] = []

    private static let ignoredNames: Set<String> = [
        ".git", ".DS_Store", "node_modules", ".build", ".swiftpm",
        "DerivedData", "xcuserdata", ".next", "__pycache__", ".cache",
        "Pods", ".idea", ".vscode",
    ]

    func load(_ root: URL) {
        nodes = loadChildren(of: root, depth: 0)
    }

    var visibleNodes: [FileNode] {
        flattenVisible(nodes)
    }

    func toggle(_ node: FileNode) {
        toggleInPlace(&nodes, target: node.id)
        objectWillChange.send()
    }

    // MARK: - Private

    private func loadChildren(of dir: URL, depth: Int) -> [FileNode] {
        guard let entries = try? FileManager.default.contentsOfDirectory(
            at: dir, includingPropertiesForKeys: [.isDirectoryKey], options: [.skipsHiddenFiles]
        ) else { return [] }

        var dirs: [FileNode] = []
        var files: [FileNode] = []

        for entry in entries {
            let name = entry.lastPathComponent
            if Self.ignoredNames.contains(name) { continue }

            var isDir: ObjCBool = false
            FileManager.default.fileExists(atPath: entry.path, isDirectory: &isDir)

            if isDir.boolValue {
                // Only create the node, don't recurse into children yet
                let node = FileNode(url: entry, name: name, isDirectory: true, depth: depth)
                dirs.append(node)
            } else {
                files.append(FileNode(url: entry, name: name, isDirectory: false, depth: depth))
            }
        }

        dirs.sort { $0.name.localizedCaseInsensitiveCompare($1.name) == .orderedAscending }
        files.sort { $0.name.localizedCaseInsensitiveCompare($1.name) == .orderedAscending }

        return dirs + files
    }

    private func flattenVisible(_ nodes: [FileNode]) -> [FileNode] {
        var result: [FileNode] = []
        for node in nodes {
            result.append(node)
            if node.isDirectory && node.isExpanded {
                result += flattenVisible(node.children)
            }
        }
        return result
    }

    private func toggleInPlace(_ nodes: inout [FileNode], target: UUID) {
        for i in nodes.indices {
            if nodes[i].id == target {
                nodes[i].isExpanded.toggle()
                // Lazy load children on first expansion
                if nodes[i].isExpanded && !nodes[i].childrenLoaded {
                    nodes[i].children = loadChildren(of: nodes[i].url, depth: nodes[i].depth + 1)
                    nodes[i].childrenLoaded = true
                }
                return
            }
            if nodes[i].isDirectory && nodes[i].isExpanded {
                toggleInPlace(&nodes[i].children, target: target)
            }
        }
    }
}
