import Foundation
import Combine

/// ViewModel for the Claude Code status indicator.
@MainActor
final class StatusViewModel: ObservableObject {

    @Published var status: ClaudeCodeStatus = .initial
    @Published var isUpdating: Bool = false

    private let claudeService: ClaudeCodeService
    private var cancellables = Set<AnyCancellable>()

    init(claudeService: ClaudeCodeService) {
        self.claudeService = claudeService

        // Observe service status
        claudeService.$status
            .receive(on: DispatchQueue.main)
            .assign(to: &$status)
    }

    /// Trigger a status check.
    func check() {
        Task {
            await claudeService.checkStatus()
        }
    }

    /// Trigger an update.
    func update() {
        guard !isUpdating else { return }
        isUpdating = true

        Task {
            let success = await claudeService.updateClaudeCode()
            isUpdating = false
            if !success {
                status.state = .error("Update failed")
            }
        }
    }
}
