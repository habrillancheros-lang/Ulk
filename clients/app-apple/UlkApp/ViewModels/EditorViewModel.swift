import Foundation

struct FileTab: Identifiable, Hashable {
    let id: UUID
    let url: URL
    var content: String
    var isModified: Bool

    var filename: String { url.lastPathComponent }

    var languageHint: String { url.fileLanguage }
    var iconName: String { url.fileIcon }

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
    @Published var lastError: String?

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

        do {
            let content = try String(contentsOf: url, encoding: .utf8)
            let tab = FileTab(url: url, content: content)
            tabs.append(tab)
            activeTabID = tab.id
            lastError = nil
        } catch {
            lastError = "Cannot open \(url.lastPathComponent): \(error.localizedDescription)"
        }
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
            lastError = nil
        } catch {
            lastError = "Cannot save \(tab.filename): \(error.localizedDescription)"
        }
    }
}
