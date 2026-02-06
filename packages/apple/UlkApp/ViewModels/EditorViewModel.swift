import Foundation

struct FileTab: Identifiable, Hashable {
    let id: UUID
    let url: URL
    var content: String
    var isModified: Bool

    var filename: String { url.lastPathComponent }

    var languageHint: String {
        switch url.pathExtension.lowercased() {
        case "swift": return "Swift"
        case "ts", "tsx": return "TypeScript"
        case "js", "jsx": return "JavaScript"
        case "py": return "Python"
        case "md": return "Markdown"
        case "json": return "JSON"
        case "yml", "yaml": return "YAML"
        case "html": return "HTML"
        case "css": return "CSS"
        case "sh", "bash", "zsh": return "Shell"
        case "rs": return "Rust"
        case "go": return "Go"
        case "rb": return "Ruby"
        case "vue": return "Vue"
        case "toml": return "TOML"
        case "xml": return "XML"
        case "sql": return "SQL"
        default: return url.pathExtension.uppercased()
        }
    }

    var iconName: String {
        switch url.pathExtension.lowercased() {
        case "swift": return "swift"
        case "ts", "tsx", "js", "jsx": return "chevron.left.forwardslash.chevron.right"
        case "py": return "text.word.spacing"
        case "md": return "doc.richtext"
        case "json", "yml", "yaml", "toml": return "doc.badge.gearshape"
        case "html": return "globe"
        case "css": return "paintbrush"
        case "sh", "bash", "zsh": return "terminal"
        case "png", "jpg", "jpeg", "gif", "svg", "webp": return "photo"
        default: return "doc"
        }
    }

    init(url: URL, content: String = "") {
        self.id = UUID()
        self.url = url
        self.content = content
        self.isModified = false
    }
}

@MainActor
final class EditorViewModel: ObservableObject {

    @Published var tabs: [FileTab] = []
    @Published var activeTabID: UUID?

    var activeTab: FileTab? {
        guard let id = activeTabID else { return nil }
        return tabs.first { $0.id == id }
    }

    var activeTabIndex: Int? {
        guard let id = activeTabID else { return nil }
        return tabs.firstIndex { $0.id == id }
    }

    func openFile(_ url: URL) {
        // Already open? Switch to it.
        if let existing = tabs.first(where: { $0.url == url }) {
            activeTabID = existing.id
            return
        }

        // Read file content
        guard let content = try? String(contentsOf: url, encoding: .utf8) else { return }
        let tab = FileTab(url: url, content: content)
        tabs.append(tab)
        activeTabID = tab.id
    }

    func closeTab(_ id: UUID) {
        guard let index = tabs.firstIndex(where: { $0.id == id }) else { return }
        tabs.remove(at: index)
        if activeTabID == id {
            if tabs.isEmpty {
                activeTabID = nil
            } else {
                activeTabID = tabs[min(index, tabs.count - 1)].id
            }
        }
    }

    func updateContent(_ id: UUID, content: String) {
        guard let index = tabs.firstIndex(where: { $0.id == id }) else { return }
        tabs[index].content = content
        tabs[index].isModified = true
    }

    func saveActiveTab() {
        guard let index = activeTabIndex else { return }
        let tab = tabs[index]
        do {
            try tab.content.write(to: tab.url, atomically: true, encoding: .utf8)
            tabs[index].isModified = false
        } catch {
            // Silently fail — could surface in UI later
        }
    }
}
