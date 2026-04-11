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

        let agents = AgentParser.loadAllAgents(repositoryRoot: repoRoot)
        XCTAssertGreaterThan(agents.count, 0)

        let bruce = agents.first { $0.id == "bruce" }
        XCTAssertNotNil(bruce)
        XCTAssertEqual(bruce?.category, .orchestrator)
        XCTAssertEqual(bruce?.source, .repository)
    }

    func testAgentCategorization() {
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "bruce", num: 25))?.category, .orchestrator)
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "godspeed", num: 0))?.category, .orchestrator)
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
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "sensei", num: 38))?.category, .specialist)
    }

    func testOrchestratorCategorization() {
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "blackemperor", num: 18))?.category, .orchestrator)
        XCTAssertEqual(AgentParser.parseAgentFile(makeTempAgent(name: "lovecraft", num: 47))?.category, .orchestrator)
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
        XCTAssertEqual(Agent(id: "securite-vps", displayName: "Securite VPS", description: "Test", model: .opus, category: .vps, source: .repository).iconName, "lock.shield.fill")
        XCTAssertEqual(Agent(id: "orchestrateur-vps", displayName: "Orchestrateur VPS", description: "Test", model: .opus, category: .vps, source: .repository).iconName, "gearshape.2.fill")
        XCTAssertEqual(Agent(id: "docker-vps", displayName: "Docker VPS", description: "Test", model: .opus, category: .vps, source: .repository).iconName, "cube.fill")
        XCTAssertEqual(Agent(id: "audit-vps", displayName: "Audit VPS", description: "Test", model: .opus, category: .vps, source: .repository).iconName, "stethoscope")
        XCTAssertEqual(Agent(id: "migration-vps", displayName: "Migration VPS", description: "Test", model: .opus, category: .vps, source: .repository).iconName, "airplane")
    }

    func testDeployAgentIconNames() {
        XCTAssertEqual(Agent(id: "deploy-docker", displayName: "Deploy Docker", description: "Test", model: .sonnet, category: .deploy, source: .repository).iconName, "shippingbox.fill")
        XCTAssertEqual(Agent(id: "deploy-vercel", displayName: "Deploy Vercel", description: "Test", model: .sonnet, category: .deploy, source: .repository).iconName, "triangle.fill")
        XCTAssertEqual(Agent(id: "deploy-netlify", displayName: "Deploy Netlify", description: "Test", model: .sonnet, category: .deploy, source: .repository).iconName, "link.circle.fill")
        XCTAssertEqual(Agent(id: "deploy-cloudflare", displayName: "Deploy Cloudflare", description: "Test", model: .sonnet, category: .deploy, source: .repository).iconName, "bolt.shield.fill")
    }

    func testUnknownAgentDefaultIcon() {
        let agent = AgentParser.parseAgentFile(makeTempAgent(name: "unknown-new-agent", num: 99))
        XCTAssertEqual(agent?.iconName, "command.square.fill")
    }

    func testAnalyzerAgentIcons() {
        let astro = Agent(id: "analyze-astro", displayName: "Analyze Astro", description: "Test", model: .sonnet, category: .analyzer, source: .repository)
        XCTAssertEqual(astro.iconName, "sparkles")
        let next = Agent(id: "analyze-next", displayName: "Analyze Next", description: "Test", model: .sonnet, category: .analyzer, source: .repository)
        XCTAssertEqual(next.iconName, "arrowshape.right.fill")
        let nuxt = Agent(id: "analyze-nuxt", displayName: "Analyze Nuxt", description: "Test", model: .sonnet, category: .analyzer, source: .repository)
        XCTAssertEqual(nuxt.iconName, "leaf.fill")
        let spip = Agent(id: "analyze-spip", displayName: "Analyze SPIP", description: "Test", model: .sonnet, category: .analyzer, source: .repository)
        XCTAssertEqual(spip.iconName, "globe.europe.africa.fill")
        let swiftui = Agent(id: "analyze-swiftui", displayName: "Analyze SwiftUI", description: "Test", model: .sonnet, category: .analyzer, source: .repository)
        XCTAssertEqual(swiftui.iconName, "swift")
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

    @MainActor
    func testDynamicAgentLoading() throws {
        // Verify that SidebarViewModel loads agents dynamically via an isolated
        // working directory (so results don't depend on the tester's environment).
        let tempDir = FileManager.default.temporaryDirectory
            .appendingPathComponent("ulk-test-\(UUID().uuidString)")
        try FileManager.default.createDirectory(at: tempDir, withIntermediateDirectories: true)
        defer { try? FileManager.default.removeItem(at: tempDir) }

        // Case 1: working directory without agents/ -> repository loader yields nothing.
        let repoAgents = AgentParser.loadFromRepository(tempDir)
        XCTAssertTrue(repoAgents.isEmpty)

        // Case 2: working directory with a minimal agents/ tree -> parser finds them.
        let agentsDir = tempDir.appendingPathComponent("agents")
        try FileManager.default.createDirectory(at: agentsDir, withIntermediateDirectories: true)
        let agentFile = agentsDir.appendingPathComponent("25-bruce.md")
        try "---\nname: bruce\ndescription: Orchestrator\nmodel: opus\n---".write(
            to: agentFile, atomically: true, encoding: .utf8
        )
        let populated = AgentParser.loadFromRepository(tempDir)
        XCTAssertTrue(populated.contains(where: { $0.id == "bruce" }))

        // Case 3: ViewModel.loadAgents(workingDirectory:) should honour the override.
        let vm = SidebarViewModel()
        vm.loadAgents(workingDirectory: tempDir)
        XCTAssertTrue(vm.agents.contains(where: { $0.id == "bruce" }))
    }

    // MARK: - Helpers

    private func makeTempAgent(name: String, num: Int) -> URL {
        let file = FileManager.default.temporaryDirectory.appendingPathComponent("\(String(format: "%02d", num))-\(name).md")
        try? "---\nname: \(name)\ndescription: Test\nmodel: opus\n---".write(to: file, atomically: true, encoding: .utf8)
        return file
    }
}
