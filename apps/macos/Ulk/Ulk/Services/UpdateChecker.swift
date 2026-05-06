import Foundation

/// Sparkle stub. v0.3 will replace this with the real Sparkle.framework integration.
/// For now: poll GitHub releases API and report whether a new tag is available.
@MainActor
final class UpdateChecker: ObservableObject {
    static let shared = UpdateChecker()

    @Published private(set) var status: Status = .idle

    enum Status: Equatable {
        case idle
        case checking
        case upToDate(currentVersion: String)
        case updateAvailable(currentVersion: String, latestVersion: String, releaseURL: URL)
        case failed(String)
    }

    private let owner = "izo"
    private let repo = "ulk"

    func checkNow() async {
        status = .checking
        let current = currentVersion()
        do {
            let latest = try await fetchLatestTag()
            if latest.tag != current {
                let url = URL(string: "https://github.com/\(owner)/\(repo)/releases/tag/\(latest.tag)")!
                status = .updateAvailable(currentVersion: current, latestVersion: latest.tag, releaseURL: url)
            } else {
                status = .upToDate(currentVersion: current)
            }
        } catch {
            status = .failed(error.localizedDescription)
        }
    }

    private func currentVersion() -> String {
        Bundle.main.infoDictionary?["CFBundleShortVersionString"] as? String ?? "0.1.0"
    }

    private func fetchLatestTag() async throws -> (tag: String, url: URL) {
        let url = URL(string: "https://api.github.com/repos/\(owner)/\(repo)/releases/latest")!
        var req = URLRequest(url: url)
        req.setValue("application/vnd.github+json", forHTTPHeaderField: "Accept")
        let (data, response) = try await URLSession.shared.data(for: req)
        guard let http = response as? HTTPURLResponse, http.statusCode == 200 else {
            throw URLError(.badServerResponse)
        }
        let payload = try JSONDecoder().decode(LatestRelease.self, from: data)
        return (payload.tag_name, URL(string: payload.html_url) ?? url)
    }

    private struct LatestRelease: Decodable {
        let tag_name: String
        let html_url: String
    }
}
