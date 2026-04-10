import Foundation

// MARK: - App Constants
// Centralized strings, paths, and configuration values.
// All workflow code MUST use these instead of raw literals.

enum AppConstants {

    // MARK: App Identity

    static let appName = "Ulk"
    static let packageName = "@anthropic-ai/claude-code"

    // MARK: Window

    static let defaultWindowWidth: CGFloat = 1400
    static let defaultWindowHeight: CGFloat = 750

    // MARK: Chat Strings

    enum Chat {
        static let welcomeMessage = "Welcome to Ulk. Select an agent or type a message to get started."
        static let newChatTitle = "New Chat"
        static let chatCleared = "Chat cleared."
        static let operationCancelled = "Operation cancelled."
        static let noResponse = "(No response)"
        static let titleMaxLength = 40

        static func invoking(_ name: String) -> String { "Invoking \(name)..." }
        static func directoryChanged(_ name: String) -> String { "Working directory changed to \(name)/" }
        static func exitCode(_ code: Int32) -> String { "Process exited with code \(code)" }
    }

    // MARK: Agent Paths

    enum Paths {
        static let agentsDirectory = "agents"
        static let registryJSON = "agents/registry.json"
        static let installScript = "install.sh"
        static let claudeCommandsDir = ".claude/commands"
        static let ulkCommandsDir = ".claude/commands/ulk"

        /// Well-known binary locations for Claude Code on macOS.
        static let knownBinaryPaths: [String] = {
            let home = FileManager.default.homeDirectoryForCurrentUser.path
            return [
                "/usr/local/bin/claude",
                "/opt/homebrew/bin/claude",
                "\(home)/.npm-global/bin/claude",
                "\(home)/.local/bin/claude",
                "\(home)/.claude/local/claude",
            ]
        }()

        /// Extra PATH directories to prepend for shell commands.
        static let extraPathDirs: [String] = {
            let home = FileManager.default.homeDirectoryForCurrentUser.path
            return [
                "/usr/local/bin",
                "/opt/homebrew/bin",
                "\(home)/.npm-global/bin",
                "\(home)/.local/bin",
            ]
        }()

        /// Default candidate paths to search for the ulk repository root.
        static let repoCandidateSuffixes = ["Developer/ulk", "Projects/ulk"]
    }

    // MARK: AgentParser

    enum Parser {
        static let frontmatterDelimiter = "---"
        static let excludedNames: Set<String> = ["readme", "claude", "_shared"]

        /// Subdirectories scanned when registry.json is absent (Markdown fallback).
        static let repoSubdirs: [(String, AgentCategory)] = [
            ("orchestrators", .orchestrator),
            ("docs", .workflow),
            ("audit", .auditor),
            ("session", .workflow),
            ("specials", .specialist),
            ("analyze", .analyzer),
            ("deploy", .deploy),
            ("test", .test),
            ("frontend", .specialist),
            ("mobile", .specialist),
            ("sync", .specialist),
            ("vps", .vps),
        ]

        /// Map of subdirectory names to categories for installed commands.
        static let installedSubdirs: [(String, AgentCategory?)] = [
            ("agents", nil),
            ("analyze", .analyzer),
            ("frontend", .specialist),
            ("deploy", .deploy),
            ("test", .test),
            ("vps", .vps),
        ]
    }

    // MARK: Process

    enum Process {
        static let shellPath = "/bin/zsh"
        static let envPath = "/usr/bin/env"
        static let osascriptPath = "/usr/bin/osascript"
        static let processFailedExitCode: Int32 = -1
    }

    // MARK: Settings Keys

    enum SettingsKey {
        static let workingDirectory = "workingDirectory"
        static let claudeBinaryPath = "claudeBinaryPath"
        static let favoriteAgents = "favoriteAgents"
    }

    // MARK: Teams

    enum Teams {
        static let launchingTeam = "Launching team"
        static func teamLaunched(_ name: String) -> String { "Launching team: \(name)..." }
    }

    // MARK: Error Messages

    enum Error {
        static let binaryNoVersion = "Binary found but could not determine version"
        static let updateFailed = "Update failed"
    }

    // MARK: Update Strings

    enum Update {
        static let checking = "Checking for updates..."
        static let upToDate = "Agents are up to date"
        static let pullFailed = "Pull failed. Check your network or repository."
        static let installFailed = "Install failed. Run ./install.sh manually."
        static let updated = "Agents updated successfully"
        static let notAGitRepo = "Repository is not a git repo"

        static func commitsAvailable(_ count: Int) -> String {
            count == 1 ? "1 update available" : "\(count) updates available"
        }
    }
}
