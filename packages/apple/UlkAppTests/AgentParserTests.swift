import XCTest
@testable import UlkApp

final class AgentParserTests: XCTestCase {

    func testParseAgentFromMarkdown() throws {
        let tempDir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        let agentsDir = tempDir.appendingPathComponent("agents")
        try FileManager.default.createDirectory(at: agentsDir, withIntermediateDirectories: true)

        let content = """
        ---
        name: test-agent
        description: A test agent for unit testing
        tools: View, Read, Grep
        model: opus
        ---

        # Test Agent
        """

        let file = agentsDir.appendingPathComponent("99-test-agent.md")
        try content.write(to: file, atomically: true, encoding: .utf8)

        let agent = AgentParser.parseAgentFile(file)

        XCTAssertNotNil(agent)
        XCTAssertEqual(agent?.id, "test-agent")
        XCTAssertEqual(agent?.description, "A test agent for unit testing")
        XCTAssertEqual(agent?.model, .opus)
        XCTAssertEqual(agent?.displayName, "Test Agent")

        try FileManager.default.removeItem(at: tempDir)
    }

    func testParseAgentWithSonnetModel() throws {
        let tempDir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        let agentsDir = tempDir.appendingPathComponent("agents")
        try FileManager.default.createDirectory(at: agentsDir, withIntermediateDirectories: true)

        let content = "---\nname: simple-agent\ndescription: A simple sonnet agent\nmodel: sonnet\n---"
        let file = agentsDir.appendingPathComponent("50-simple-agent.md")
        try content.write(to: file, atomically: true, encoding: .utf8)

        let agent = AgentParser.parseAgentFile(file)
        XCTAssertEqual(agent?.model, .sonnet)

        try FileManager.default.removeItem(at: tempDir)
    }

    func testLoadAgentsFromRepository() throws {
        let repoRoot = URL(fileURLWithPath: FileManager.default.currentDirectoryPath)
        guard FileManager.default.fileExists(atPath: repoRoot.appendingPathComponent("agents").path) else { return }

        let agents = AgentParser.loadAgents(from: repoRoot)
        XCTAssertGreaterThan(agents.count, 0)

        let bruce = agents.first { $0.id == "bruce" }
        XCTAssertNotNil(bruce)
        XCTAssertEqual(bruce?.category, .entryPoint)
    }

    func testAgentCategorization() {
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "bruce", num: 25))?.category, .entryPoint)
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "godspeed", num: 0))?.category, .entryPoint)
    }

    private func makeTempAgent(name: String, num: Int) -> URL {
        let file = FileManager.default.temporaryDirectory.appendingPathComponent("\(String(format: "%02d", num))-\(name).md")
        try? "---\nname: \(name)\ndescription: Test\nmodel: opus\n---".write(to: file, atomically: true, encoding: .utf8)
        return file
    }
}
