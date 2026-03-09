import Foundation

struct TeamTemplate: Identifiable, Hashable {
    let id: String
    let name: String
    let description: String
    let iconName: String
    let members: [TeamMember]
    let prompt: String

    static let templates: [TeamTemplate] = [
        TeamTemplate(
            id: "full-audit",
            name: "Full Audit",
            description: "3 reviewers auditing security, performance, and test coverage in parallel",
            iconName: "shield.checkered",
            members: [
                TeamMember(role: "Security Reviewer", agentType: "code-auditor", focus: "security vulnerabilities, OWASP, dependencies"),
                TeamMember(role: "Perf Reviewer", agentType: "perf-auditor", focus: "performance bottlenecks, Core Web Vitals, bundle size"),
                TeamMember(role: "Test Reviewer", agentType: "code-auditor", focus: "test coverage, edge cases, missing tests"),
            ],
            prompt: "audit this repo comprehensively"
        ),
        TeamTemplate(
            id: "feature-build",
            name: "Feature Build",
            description: "Backend, frontend, and test agents building a feature together",
            iconName: "hammer.fill",
            members: [
                TeamMember(role: "Backend Dev", agentType: "task-runner", focus: "API, data models, business logic"),
                TeamMember(role: "Frontend Dev", agentType: "brique", focus: "UI components, pages, styling"),
                TeamMember(role: "Test Writer", agentType: "task-runner", focus: "unit tests, integration tests, e2e"),
            ],
            prompt: "implement the feature with backend, frontend, and tests"
        ),
        TeamTemplate(
            id: "bug-hunt",
            name: "Bug Hunt",
            description: "3 agents investigating a bug with competing hypotheses",
            iconName: "ant.fill",
            members: [
                TeamMember(role: "Investigator A", agentType: "robocop", focus: "hypothesis A: data flow issue"),
                TeamMember(role: "Investigator B", agentType: "robocop", focus: "hypothesis B: race condition or timing"),
                TeamMember(role: "Investigator C", agentType: "robocop", focus: "hypothesis C: edge case or config error"),
            ],
            prompt: "investigate this bug with different theories and challenge each other's findings"
        ),
        TeamTemplate(
            id: "code-review",
            name: "Code Review",
            description: "Comprehensive code review with multiple perspectives",
            iconName: "eye.fill",
            members: [
                TeamMember(role: "Code Reviewer", agentType: "code-auditor", focus: "logic errors, architecture, patterns"),
                TeamMember(role: "Simplifier", agentType: "code-simplifier", focus: "complexity reduction, readability"),
                TeamMember(role: "Type Analyst", agentType: "code-auditor", focus: "type safety, API contracts, invariants"),
            ],
            prompt: "review this code from multiple perspectives"
        ),
    ]
}

struct TeamMember: Hashable {
    let role: String
    let agentType: String
    let focus: String
}
