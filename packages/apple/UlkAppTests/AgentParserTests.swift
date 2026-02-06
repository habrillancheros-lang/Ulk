import XCTest
@testable import UlkApp

final class AgentParserTests: XCTestCase {

    func testParseAgentFromMarkdown() throws {
        // Create a temporary agent file
        let tempDir = FileManager.default.temporaryDirectory
            .appendingPathComponent(UUID().uuidString)
        let agentsDir = tempDir.appendingPathComponent("agents")
        try FileManager.default.createDirectory(at: agentsDir, withIntermediateDirectories: true)

        let agentContent = """
        ---
        name: test-agent
        description: A test agent for unit testing
        tools: View, Read, Grep
        model: opus
        ---

        # Test Agent

        This is a test agent.
        """

        let agentFile = agentsDir.appendingPathComponent("99-test-agent.md")
        try agentContent.write(to: agentFile, atomically: true, encoding: .utf8)

        // Parse
        let agent = AgentParser.parseAgentFile(agentFile)

        XCTAssertNotNil(agent)
        XCTAssertEqual(agent?.name, "test-agent")
        XCTAssertEqual(agent?.description, "A test agent for unit testing")
        XCTAssertEqual(agent?.model, .opus)
        XCTAssertEqual(agent?.displayName, "Test Agent")
        XCTAssertEqual(agent?.commandSlug, "test-agent")

        // Cleanup
        try FileManager.default.removeItem(at: tempDir)
    }

    func testParseAgentWithSonnetModel() throws {
        let tempDir = FileManager.default.temporaryDirectory
            .appendingPathComponent(UUID().uuidString)
        let agentsDir = tempDir.appendingPathComponent("agents")
        try FileManager.default.createDirectory(at: agentsDir, withIntermediateDirectories: true)

        let agentContent = """
        ---
        name: simple-agent
        description: A simple sonnet agent
        model: sonnet
        ---
        """

        let agentFile = agentsDir.appendingPathComponent("50-simple-agent.md")
        try agentContent.write(to: agentFile, atomically: true, encoding: .utf8)

        let agent = AgentParser.parseAgentFile(agentFile)

        XCTAssertNotNil(agent)
        XCTAssertEqual(agent?.model, .sonnet)

        try FileManager.default.removeItem(at: tempDir)
    }

    func testLoadAgentsFromRepository() throws {
        // This test only works when running from the ulk repo root
        let repoRoot = URL(fileURLWithPath: FileManager.default.currentDirectoryPath)
        let agentsDir = repoRoot.appendingPathComponent("agents")

        guard FileManager.default.fileExists(atPath: agentsDir.path) else {
            // Skip if not in the repo
            return
        }

        let agents = AgentParser.loadAgents(from: repoRoot)
        XCTAssertGreaterThan(agents.count, 0, "Should find at least one agent")

        // Bruce should always be present
        let bruce = agents.first(where: { $0.id == "bruce" })
        XCTAssertNotNil(bruce, "Bruce agent should be present")
        XCTAssertEqual(bruce?.category, .entryPoint)
    }

    func testAgentCategorization() {
        // Entry points
        XCTAssertEqual(
            AgentParser.parseAgentFile(makeTempAgent(name: "bruce", num: 25))?.category,
            .entryPoint
        )
        XCTAssertEqual(
            AgentParser.parseAgentFile(makeTempAgent(name: "godspeed", num: 0))?.category,
            .entryPoint
        )
    }

    // MARK: - Helpers

    private func makeTempAgent(name: String, num: Int) -> URL {
        let tempDir = FileManager.default.temporaryDirectory
        let file = tempDir.appendingPathComponent("\(String(format: "%02d", num))-\(name).md")
        let content = """
        ---
        name: \(name)
        description: Test
        model: opus
        ---
        """
        try? content.write(to: file, atomically: true, encoding: .utf8)
        return file
    }
}
