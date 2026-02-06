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

    func testAuditorCategorization() {
        // Agents 5-8 are auditors
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "code-auditor", num: 5))?.category, .auditor)
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "a11y-auditor", num: 6))?.category, .auditor)
        // Agent 16 (frontend-qa), 32 (seo), 35 (visual), 39 (backoffice) are also auditors
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "frontend-qa", num: 16))?.category, .auditor)
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "seo-auditor", num: 32))?.category, .auditor)
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "visual-auditor", num: 35))?.category, .auditor)
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "backoffice-auditor", num: 39))?.category, .auditor)
    }

    func testWorkflowCategorization() {
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "spec-writer", num: 1))?.category, .workflow)
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "todo-generator", num: 2))?.category, .workflow)
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "context-generator", num: 9))?.category, .workflow)
    }

    func testSpecialistCategorization() {
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "robocop", num: 11))?.category, .specialist)
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "brique", num: 14))?.category, .specialist)
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "blackemperor", num: 18))?.category, .specialist)
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "sensei", num: 38))?.category, .specialist)
    }

    func testAgentSlashCommand() {
        let agent = AgentParser.parseAgentFile(makeTempAgent(name: "bruce", num: 25))
        XCTAssertEqual(agent?.slashCommand, "/ulk:agents:bruce")
    }

    func testAgentIconName() {
        let agent = AgentParser.parseAgentFile(makeTempAgent(name: "bruce", num: 25))
        XCTAssertEqual(agent?.iconName, "pawprint.fill")
    }

    func testUnknownAgentDefaultIcon() {
        let agent = AgentParser.parseAgentFile(makeTempAgent(name: "unknown-new-agent", num: 99))
        XCTAssertEqual(agent?.iconName, "cpu")
    }

    private func makeTempAgent(name: String, num: Int) -> URL {
        let file = FileManager.default.temporaryDirectory.appendingPathComponent("\(String(format: "%02d", num))-\(name).md")
        try? "---\nname: \(name)\ndescription: Test\nmodel: opus\n---".write(to: file, atomically: true, encoding: .utf8)
        return file
    }
}
