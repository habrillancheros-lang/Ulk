/**
 * Project Context Manager
 * Handles CLAUDE.md detection and project instructions
 */

class ProjectContextManager {
    constructor() {
        this.claudeMdContent = null;
        this.workspaceInstructions = null;
        this.projectRoot = null;
    }

    /**
     * Initialize project context for the current workspace
     */
    init() {
        this.projectRoot = this.getProjectRoot();
        this.loadClaudeMd();
        this.loadWorkspaceInstructions();
    }

    /**
     * Get the project root directory
     */
    getProjectRoot() {
        if (nova.workspace && nova.workspace.path) {
            return nova.workspace.path;
        }
        return null;
    }

    /**
     * Load CLAUDE.md from project root
     */
    loadClaudeMd() {
        if (!this.projectRoot) {
            this.claudeMdContent = null;
            return;
        }

        const claudeMdPath = nova.path.join(this.projectRoot, "CLAUDE.md");

        try {
            if (nova.fs.access(claudeMdPath, nova.fs.constants.F_OK)) {
                const file = nova.fs.open(claudeMdPath, "r");
                this.claudeMdContent = file.read();
                file.close();
                console.log("Loaded CLAUDE.md from project root");
            } else {
                this.claudeMdContent = null;
            }
        } catch (err) {
            console.error("Failed to load CLAUDE.md:", err);
            this.claudeMdContent = null;
        }
    }

    /**
     * Load workspace-specific instructions from Nova settings
     */
    loadWorkspaceInstructions() {
        try {
            this.workspaceInstructions = nova.workspace.config.get(
                "com.anthropic.claudecode.projectInstructions"
            );
        } catch (err) {
            this.workspaceInstructions = null;
        }
    }

    /**
     * Check if CLAUDE.md exists
     */
    hasClaudeMd() {
        return this.claudeMdContent !== null && this.claudeMdContent.length > 0;
    }

    /**
     * Check if workspace instructions exist
     */
    hasWorkspaceInstructions() {
        return this.workspaceInstructions !== null && this.workspaceInstructions.length > 0;
    }

    /**
     * Get combined project instructions
     */
    getProjectInstructions() {
        const parts = [];

        if (this.hasClaudeMd()) {
            parts.push("# Project Instructions (CLAUDE.md)\n\n" + this.claudeMdContent);
        }

        if (this.hasWorkspaceInstructions()) {
            parts.push("# Workspace Instructions\n\n" + this.workspaceInstructions);
        }

        return parts.length > 0 ? parts.join("\n\n---\n\n") : null;
    }

    /**
     * Get context summary for display
     */
    getContextSummary() {
        const summary = {
            hasClaudeMd: this.hasClaudeMd(),
            hasWorkspaceInstructions: this.hasWorkspaceInstructions(),
            claudeMdLines: this.claudeMdContent ? this.claudeMdContent.split("\n").length : 0,
            workspaceInstructionsLength: this.workspaceInstructions ? this.workspaceInstructions.length : 0
        };
        return summary;
    }

    /**
     * Reload all context (useful when files change)
     */
    reload() {
        this.loadClaudeMd();
        this.loadWorkspaceInstructions();
    }

    /**
     * Watch for CLAUDE.md changes
     */
    watchForChanges(callback) {
        if (!this.projectRoot) return null;

        const claudeMdPath = nova.path.join(this.projectRoot, "CLAUDE.md");

        // Nova's file watcher
        const watcher = nova.fs.watch(claudeMdPath, (path) => {
            this.loadClaudeMd();
            if (callback) {
                callback(this.claudeMdContent);
            }
        });

        return watcher;
    }
}

// Export for Nova
if (typeof module !== "undefined") {
    module.exports = { ProjectContextManager };
}
