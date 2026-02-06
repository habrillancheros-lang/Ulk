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
        XCTAssertEqual(agent?.source, .repository)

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
        XCTAssertEqual(bruce?.source, .repository)
    }

    func testAgentCategorization() {
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "bruce", num: 25))?.category, .entryPoint)
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "godspeed", num: 0))?.category, .entryPoint)
    }

    func testAuditorCategorization() {
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "code-auditor", num: 5))?.category, .auditor)
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "a11y-auditor", num: 6))?.category, .auditor)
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

    // MARK: - Name-based categorization (deploy, test, vps, analyzer)

    func testDeployCategorizationByName() {
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "deploy-vercel", num: 99))?.category, .deploy)
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "deploy-docker", num: 99))?.category, .deploy)
    }

    func testTestCategorizationByName() {
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "test-unit", num: 99))?.category, .test)
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "test-e2e", num: 99))?.category, .test)
    }

    func testVPSCategorizationByName() {
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "securite-vps", num: 99))?.category, .vps)
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "docker-vps", num: 99))?.category, .vps)
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "orchestrateur-vps", num: 99))?.category, .vps)
    }

    func testAnalyzerCategorizationByName() {
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "analyze-nuxt", num: 99))?.category, .analyzer)
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "analyze-swiftui", num: 99))?.category, .analyzer)
    }

    // MARK: - Agent properties

    func testAgentSlashCommand() {
        let agent = AgentParser.parseAgentFile(makeTempAgent(name: "bruce", num: 25))
        XCTAssertEqual(agent?.slashCommand, "/ulk:agents:bruce")
    }

    func testCustomAgentSlashCommand() {
        let agent = Agent(id: "my-tool", displayName: "My Tool", description: "Custom", model: .sonnet, category: .specialist, source: .custom)
        XCTAssertEqual(agent.slashCommand, "/my-tool")
    }

    func testAgentIconName() {
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "bruce", num: 25))?.iconName, "pawprint.fill")
    }

    func testVPSAgentIconNames() {
        let agent = Agent(id: "securite-vps", displayName: "Securite VPS", description: "Test", model: .opus, category: .vps)
        XCTAssertEqual(agent.iconName, "lock.shield.fill")
    }

    func testDeployAgentIconNames() {
        let agent = Agent(id: "deploy-docker", displayName: "Deploy Docker", description: "Test", model: .sonnet, category: .deploy)
        XCTAssertEqual(agent.iconName, "shippingbox.fill")
    }

    func testUnknownAgentDefaultIcon() {
        let agent = AgentParser.parseAgentFile(makeTempAgent(name: "unknown-new-agent", num: 99))
        XCTAssertEqual(agent?.iconName, "cpu")
    }

    // MARK: - Multi-source loading

    func testLoadAllAgentsFromRepo() throws {
        let repoRoot = URL(fileURLWithPath: FileManager.default.currentDirectoryPath)
        guard FileManager.default.fileExists(atPath: repoRoot.appendingPathComponent("agents").path) else { return }

        let agents = AgentParser.loadAllAgents(repositoryRoot: repoRoot)

        // Should have agents from repo
        XCTAssertGreaterThan(agents.count, 30)

        // Should include VPS agents from commands/vps/
        let vps = agents.filter { $0.category == .vps }
        if FileManager.default.fileExists(atPath: repoRoot.appendingPathComponent("commands/vps").path) {
            XCTAssertGreaterThan(vps.count, 0)
        }

        // Should include deploy agents
        let deploy = agents.filter { $0.category == .deploy }
        XCTAssertGreaterThan(deploy.count, 0)
    }

    func testSkipsReadmeAndClaude() {
        let file = FileManager.default.temporaryDirectory.appendingPathComponent("Readme.md")
        try? "---\nname: readme\ndescription: Not an agent\nmodel: sonnet\n---".write(to: file, atomically: true, encoding: .utf8)
        XCTAssertNil(AgentParser.parseAgentFile(file))
    }

    func testBundledAgentCount() {
        // Bundled list should have all agent categories
        let bundled = SidebarViewModel.bundledAgents
        let categories = Set(bundled.map(\.category))
        XCTAssertTrue(categories.contains(.entryPoint))
        XCTAssertTrue(categories.contains(.workflow))
        XCTAssertTrue(categories.contains(.auditor))
        XCTAssertTrue(categories.contains(.specialist))
        XCTAssertTrue(categories.contains(.analyzer))
        XCTAssertTrue(categories.contains(.deploy))
        XCTAssertTrue(categories.contains(.test))
        XCTAssertTrue(categories.contains(.vps))
        XCTAssertGreaterThan(bundled.count, 55)
    }

    // MARK: - Helpers

    private func makeTempAgent(name: String, num: Int) -> URL {
        let file = FileManager.default.temporaryDirectory.appendingPathComponent("\(String(format: "%02d", num))-\(name).md")
        try? "---\nname: \(name)\ndescription: Test\nmodel: opus\n---".write(to: file, atomically: true, encoding: .utf8)
        return file
    }
}
