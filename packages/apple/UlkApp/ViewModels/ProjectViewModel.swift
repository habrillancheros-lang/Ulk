import Foundation

@MainActor
final class ProjectViewModel: ObservableObject {

    @Published var todoFile: TodoFile?
    @Published var filterStatus: TodoItem.Status?

    func loadTodos(from directory: URL) {
        let todoPath = directory.appendingPathComponent("docs/todo.md")
        guard FileManager.default.fileExists(atPath: todoPath.path) else {
            todoFile = nil
            return
        }
        todoFile = TodoParser.parse(fileAt: todoPath, project: directory.lastPathComponent)
    }

    var filteredTodos: [TodoItem] {
        guard let todos = todoFile?.todos else { return [] }
        if let filter = filterStatus {
            return todos.filter { $0.status == filter }
        }
        return todos
    }

    var stats: (total: Int, done: Int, blocked: Int, critical: Int, progress: Int) {
        guard let todos = todoFile?.todos else { return (0, 0, 0, 0, 0) }
        let total = todos.count
        let done = todos.filter { $0.status == .done }.count
        let blocked = todos.filter { $0.status == .blocked }.count
        let critical = todos.filter { $0.priority == .critical }.count
        let progress = total > 0 ? (done * 100) / total : 0
        return (total, done, blocked, critical, progress)
    }
}
