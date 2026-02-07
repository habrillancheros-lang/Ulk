import SwiftUI

struct ProjectDataView: View {
    @ObservedObject var viewModel: ProjectViewModel

    var body: some View {
        if viewModel.todoFile != nil {
            VStack(spacing: 0) {
                statsHeader
                Divider()
                filterBar
                Divider()
                todoList
            }
        } else {
            emptyState
        }
    }

    // MARK: - Stats Header

    private var statsHeader: some View {
        VStack(spacing: DS.Spacing.sm) {
            let stats = viewModel.stats

            HStack(spacing: DS.Spacing.lg) {
                statPill(label: "Total", value: stats.total, color: .primary)
                statPill(label: "Done", value: stats.done, color: .green)
                statPill(label: "Blocked", value: stats.blocked, color: .red)
                statPill(label: "Critical", value: stats.critical, color: .orange)
            }

            // Progress bar
            VStack(alignment: .leading, spacing: DS.Spacing.xs) {
                HStack {
                    Text("Progress")
                        .font(.system(size: DS.Font.small, weight: .medium))
                        .foregroundStyle(.secondary)
                    Spacer()
                    Text("\(stats.progress)%")
                        .font(.system(size: DS.Font.small, weight: .bold, design: .monospaced))
                        .foregroundStyle(Color.accentColor)
                }

                GeometryReader { geometry in
                    ZStack(alignment: .leading) {
                        RoundedRectangle(cornerRadius: DS.Radius.sm)
                            .fill(.quaternary)
                            .frame(height: 6)
                        RoundedRectangle(cornerRadius: DS.Radius.sm)
                            .fill(Color.accentColor)
                            .frame(width: geometry.size.width * CGFloat(stats.progress) / 100, height: 6)
                    }
                }
                .frame(height: 6)
            }
        }
        .padding(DS.Spacing.md)
    }

    private func statPill(label: String, value: Int, color: Color) -> some View {
        VStack(spacing: DS.Spacing.xxs) {
            Text("\(value)")
                .font(.system(size: DS.Font.subtitle, weight: .bold, design: .monospaced))
                .foregroundStyle(color)
            Text(label)
                .font(.system(size: DS.Font.tiny))
                .foregroundStyle(.secondary)
        }
    }

    // MARK: - Filter Bar

    private var filterBar: some View {
        ScrollView(.horizontal, showsIndicators: false) {
            HStack(spacing: DS.Spacing.xs) {
                filterChip(label: "All", status: nil)
                ForEach(TodoItem.Status.allCases, id: \.self) { status in
                    filterChip(label: status.label, status: status)
                }
            }
            .padding(.horizontal, DS.Spacing.md)
            .padding(.vertical, DS.Spacing.sm)
        }
    }

    private func filterChip(label: String, status: TodoItem.Status?) -> some View {
        Button {
            viewModel.filterStatus = status
        } label: {
            let isActive = viewModel.filterStatus == status
            Text(label)
                .font(.system(size: DS.Font.small, weight: .medium))
                .padding(.horizontal, DS.Spacing.sm)
                .padding(.vertical, DS.Spacing.xs)
                .background(isActive ? AnyShapeStyle(Color.accentColor.opacity(0.15)) : AnyShapeStyle(.quaternary))
                .foregroundStyle(isActive ? Color.accentColor : .secondary)
                .cornerRadius(DS.Radius.md)
        }
        .buttonStyle(.plain)
    }

    // MARK: - Todo List

    private var todoList: some View {
        ScrollView {
            LazyVStack(alignment: .leading, spacing: DS.Spacing.xxs) {
                ForEach(viewModel.filteredTodos) { todo in
                    todoRow(todo)
                }
            }
            .padding(DS.Spacing.sm)
        }
    }

    private func todoRow(_ todo: TodoItem) -> some View {
        HStack(spacing: DS.Spacing.sm) {
            // Status icon
            Image(systemName: todo.status.iconName)
                .font(.system(size: DS.Icon.small))
                .foregroundStyle(statusColor(todo.status))
                .frame(width: DS.Layout.iconFrame)

            // Priority badge
            Text(todo.priority.rawValue.prefix(1).uppercased())
                .font(.system(size: DS.Font.micro, weight: .bold, design: .monospaced))
                .foregroundStyle(priorityColor(todo.priority))
                .frame(width: DS.Layout.iconFrame, height: DS.Layout.iconFrame)
                .background(priorityColor(todo.priority).opacity(0.12))
                .cornerRadius(DS.Radius.sm)

            // Title
            Text(todo.title)
                .font(.system(size: DS.Font.code))
                .foregroundStyle(todo.status == .done ? .secondary : .primary)
                .strikethrough(todo.status == .done)
                .lineLimit(2)

            Spacer()

            // Tags
            if let tags = todo.tags {
                ForEach(tags, id: \.self) { tag in
                    Text("#\(tag)")
                        .font(.system(size: DS.Font.tiny))
                        .foregroundStyle(Color.accentColor)
                }
            }
        }
        .padding(.horizontal, DS.Spacing.sm)
        .padding(.vertical, DS.Spacing.xs)
        .background(todo.status == .blocked ? Color.red.opacity(0.04) : .clear)
        .cornerRadius(DS.Radius.sm)
    }

    // MARK: - Empty State

    private var emptyState: some View {
        VStack(spacing: DS.Spacing.md) {
            Image(systemName: "checklist")
                .font(.system(size: DS.Icon.hero))
                .foregroundStyle(.quaternary)
            Text("No Project Data")
                .font(.system(size: DS.Font.subtitle, weight: .medium))
                .foregroundStyle(.secondary)
            Text("Open a project with a docs/todo.md file to see todos here.")
                .font(.system(size: DS.Font.small))
                .foregroundStyle(.tertiary)
                .multilineTextAlignment(.center)
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .padding(DS.Spacing.xl)
    }

    // MARK: - Helpers

    private func statusColor(_ status: TodoItem.Status) -> Color {
        switch status {
        case .pending: return .secondary
        case .in_progress: return .blue
        case .done: return .green
        case .blocked: return .red
        }
    }

    private func priorityColor(_ priority: TodoItem.Priority) -> Color {
        switch priority {
        case .critical: return .red
        case .high: return .orange
        case .medium: return .yellow
        case .low: return .green
        }
    }
}
