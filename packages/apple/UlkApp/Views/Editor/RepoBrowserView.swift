import SwiftUI

struct RepoBrowserView: View {
    let rootURL: URL
    let onOpenFile: (URL) -> Void

    @StateObject private var tree = FileTreeModel()
    @Environment(\.colorScheme) private var colorScheme

    var body: some View {
        VStack(spacing: 0) {
            // Header
            HStack(spacing: 8) {
                Image(systemName: "folder.fill").font(.caption).foregroundColor(Nord.nord9)
                Text(rootURL.lastPathComponent)
                    .font(.system(size: 11, weight: .semibold))
                    .foregroundColor(colorScheme == .dark ? Nord.nord4 : Nord.nord0)
                    .lineLimit(1)
                Spacer()
                Button { tree.load(rootURL) } label: {
                    Image(systemName: "arrow.clockwise").font(.caption2).foregroundColor(Nord.nord3)
                }
                .buttonStyle(.plain).help("Refresh")
            }
            .padding(.horizontal, 12).padding(.vertical, 8)
            .background(colorScheme == .dark ? Nord.nord1 : Nord.nord5)

            Divider()

            // Tree
            if tree.nodes.isEmpty {
                VStack(spacing: 8) {
                    Spacer()
                    Image(systemName: "folder.badge.questionmark")
                        .font(.system(size: 32)).foregroundColor(Nord.nord3.opacity(0.5))
                    Text("No files loaded")
                        .font(.caption).foregroundColor(Nord.nord3)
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
                    .padding(.vertical, 4)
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

    var iconName: String {
        if isDirectory {
            return isExpanded ? "folder.fill" : "folder"
        }
        switch url.pathExtension.lowercased() {
        case "swift": return "swift"
        case "ts", "tsx", "js", "jsx": return "chevron.left.forwardslash.chevron.right"
        case "md": return "doc.richtext"
        case "json", "yml", "yaml": return "doc.badge.gearshape"
        case "html": return "globe"
        case "css": return "paintbrush"
        case "py": return "text.word.spacing"
        case "sh", "zsh": return "terminal"
        case "png", "jpg", "jpeg", "gif", "svg", "webp": return "photo"
        default: return "doc"
        }
    }

    var iconColor: Color {
        if isDirectory { return Nord.nord9 }
        switch url.pathExtension.lowercased() {
        case "swift": return Nord.nord15
        case "ts", "tsx": return Nord.nord10
        case "js", "jsx": return Nord.nord13
        case "md": return Nord.nord8
        case "json", "yml", "yaml": return Nord.nord14
        case "html": return Nord.nord11
        case "css": return Nord.nord7
        case "py": return Nord.nord13
        default: return Nord.nord3
        }
    }
}

// MARK: - File Node Row

struct FileNodeRow: View {
    let node: FileNode
    let onTap: () -> Void

    @State private var isHovered = false
    @Environment(\.colorScheme) private var colorScheme

    var body: some View {
        Button(action: onTap) {
            HStack(spacing: 4) {
                // Indent
                Spacer().frame(width: CGFloat(node.depth) * 16)

                // Chevron for directories
                if node.isDirectory {
                    Image(systemName: node.isExpanded ? "chevron.down" : "chevron.right")
                        .font(.system(size: 8, weight: .bold))
                        .foregroundColor(Nord.nord3)
                        .frame(width: 12)
                } else {
                    Spacer().frame(width: 12)
                }

                Image(systemName: node.iconName)
                    .font(.system(size: 11))
                    .foregroundColor(node.iconColor)
                    .frame(width: 16)

                Text(node.name)
                    .font(.system(size: 12))
                    .foregroundColor(colorScheme == .dark ? Nord.nord4 : Nord.nord1)
                    .lineLimit(1)
                    .truncationMode(.middle)

                Spacer()
            }
            .padding(.vertical, 3)
            .padding(.horizontal, 8)
            .background(isHovered ? (colorScheme == .dark ? Nord.nord2 : Nord.nord6) : Color.clear)
            .cornerRadius(4)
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
        nodes = buildTree(root, depth: 0)
    }

    var visibleNodes: [FileNode] {
        flattenVisible(nodes)
    }

    func toggle(_ node: FileNode) {
        toggleInPlace(&nodes, target: node.id)
        objectWillChange.send()
    }

    // MARK: - Private

    private func buildTree(_ dir: URL, depth: Int) -> [FileNode] {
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
                var node = FileNode(url: entry, name: name, isDirectory: true, depth: depth)
                node.children = buildTree(entry, depth: depth + 1)
                // Skip empty directories
                if !node.children.isEmpty { dirs.append(node) }
            } else {
                files.append(FileNode(url: entry, name: name, isDirectory: false, depth: depth))
            }
        }

        // Directories first, then files, both alphabetical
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
                return
            }
            if nodes[i].isDirectory {
                toggleInPlace(&nodes[i].children, target: target)
            }
        }
    }
}
