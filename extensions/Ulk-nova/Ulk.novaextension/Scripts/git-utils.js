/**
 * Git Utilities for Claude Code
 * Provides git context for conversations
 */

class GitUtils {
    constructor() {
        this.workspacePath = null;
    }

    /**
     * Set the workspace path
     */
    setWorkspace(path) {
        this.workspacePath = path || nova.workspace.path;
    }

    /**
     * Execute a git command and return the output
     */
    async execGit(args) {
        return new Promise((resolve, reject) => {
            const cwd = this.workspacePath || nova.workspace.path;
            if (!cwd) {
                reject(new Error("No workspace path"));
                return;
            }

            const process = new Process("/usr/bin/env", {
                args: ["git", ...args],
                cwd: cwd,
                shell: true
            });

            let stdout = "";
            let stderr = "";

            process.onStdout((data) => {
                stdout += data;
            });

            process.onStderr((data) => {
                stderr += data;
            });

            process.onDidExit((status) => {
                if (status === 0) {
                    resolve(stdout.trim());
                } else {
                    reject(new Error(stderr || `Git exited with status ${status}`));
                }
            });

            process.start();
        });
    }

    /**
     * Check if current directory is a git repository
     */
    async isGitRepository() {
        try {
            await this.execGit(["rev-parse", "--git-dir"]);
            return true;
        } catch {
            return false;
        }
    }

    /**
     * Get current branch name
     */
    async getCurrentBranch() {
        try {
            return await this.execGit(["branch", "--show-current"]);
        } catch {
            return null;
        }
    }

    /**
     * Get git status (short format)
     */
    async getStatus() {
        try {
            const output = await this.execGit(["status", "--short"]);
            if (!output) return { staged: [], unstaged: [], untracked: [] };

            const lines = output.split("\n").filter(l => l.trim());
            const staged = [];
            const unstaged = [];
            const untracked = [];

            for (const line of lines) {
                const status = line.substring(0, 2);
                const file = line.substring(3);

                // First char = staged, Second char = unstaged
                if (status[0] !== " " && status[0] !== "?") {
                    staged.push({ status: status[0], file });
                }
                if (status[1] !== " " && status[1] !== "?") {
                    unstaged.push({ status: status[1], file });
                }
                if (status === "??") {
                    untracked.push(file);
                }
            }

            return { staged, unstaged, untracked };
        } catch {
            return { staged: [], unstaged: [], untracked: [] };
        }
    }

    /**
     * Get staged files diff
     */
    async getStagedDiff() {
        try {
            return await this.execGit(["diff", "--cached"]);
        } catch {
            return "";
        }
    }

    /**
     * Get unstaged diff
     */
    async getUnstagedDiff() {
        try {
            return await this.execGit(["diff"]);
        } catch {
            return "";
        }
    }

    /**
     * Get diff for a specific file
     */
    async getFileDiff(filePath, staged = false) {
        try {
            const args = staged ? ["diff", "--cached", filePath] : ["diff", filePath];
            return await this.execGit(args);
        } catch {
            return "";
        }
    }

    /**
     * Get recent commits
     */
    async getRecentCommits(count = 5) {
        try {
            const output = await this.execGit([
                "log",
                `-${count}`,
                "--pretty=format:%h|%s|%an|%ar"
            ]);

            if (!output) return [];

            return output.split("\n").map(line => {
                const [hash, subject, author, date] = line.split("|");
                return { hash, subject, author, date };
            });
        } catch {
            return [];
        }
    }

    /**
     * Get commit message style from recent commits
     */
    async getCommitStyle() {
        const commits = await this.getRecentCommits(10);
        if (commits.length === 0) return null;

        // Detect common patterns
        const patterns = {
            conventional: 0, // feat:, fix:, chore:, etc.
            emoji: 0,       // starts with emoji
            plain: 0,       // just text
            ticket: 0       // contains ticket reference [ABC-123]
        };

        for (const commit of commits) {
            const subject = commit.subject;
            if (/^(feat|fix|chore|docs|style|refactor|test|build|ci|perf|revert)(\(.+\))?:/.test(subject)) {
                patterns.conventional++;
            } else if (/^[\u{1F300}-\u{1F9FF}]/u.test(subject)) {
                patterns.emoji++;
            } else if (/\[.+\]/.test(subject)) {
                patterns.ticket++;
            } else {
                patterns.plain++;
            }
        }

        // Return dominant style
        const max = Math.max(...Object.values(patterns));
        if (max === 0) return "plain";

        for (const [style, count] of Object.entries(patterns)) {
            if (count === max) return style;
        }

        return "plain";
    }

    /**
     * Build git context for Claude
     */
    async buildGitContext() {
        const isRepo = await this.isGitRepository();
        if (!isRepo) return null;

        const [branch, status, stagedDiff] = await Promise.all([
            this.getCurrentBranch(),
            this.getStatus(),
            this.getStagedDiff()
        ]);

        let context = `\n## Git Context\n`;
        context += `Branch: ${branch || "detached"}\n`;

        // Status summary
        const totalChanges = status.staged.length + status.unstaged.length + status.untracked.length;
        if (totalChanges === 0) {
            context += `Status: Clean (no changes)\n`;
        } else {
            context += `Status: ${status.staged.length} staged, ${status.unstaged.length} modified, ${status.untracked.length} untracked\n`;

            if (status.staged.length > 0) {
                context += `\nStaged files:\n`;
                for (const { status: s, file } of status.staged) {
                    context += `  ${s} ${file}\n`;
                }
            }

            if (status.unstaged.length > 0 && status.unstaged.length <= 10) {
                context += `\nModified files:\n`;
                for (const { status: s, file } of status.unstaged) {
                    context += `  ${s} ${file}\n`;
                }
            }
        }

        // Include diff if not too large (max 2000 chars)
        if (stagedDiff && stagedDiff.length > 0 && stagedDiff.length <= 2000) {
            context += `\nStaged diff:\n\`\`\`diff\n${stagedDiff}\n\`\`\`\n`;
        } else if (stagedDiff && stagedDiff.length > 2000) {
            context += `\n(Staged diff too large: ${stagedDiff.length} chars)\n`;
        }

        return context;
    }

    /**
     * Generate commit message suggestion prompt
     */
    async buildCommitPrompt() {
        const [status, stagedDiff, style, recentCommits] = await Promise.all([
            this.getStatus(),
            this.getStagedDiff(),
            this.getCommitStyle(),
            this.getRecentCommits(5)
        ]);

        if (status.staged.length === 0) {
            return {
                error: "No staged changes. Stage your changes first with `git add`."
            };
        }

        let prompt = `Please suggest a commit message for the following staged changes.\n\n`;

        // Style guidance
        if (style === "conventional") {
            prompt += `Use conventional commit format (feat:, fix:, chore:, etc.)\n`;
        } else if (style === "emoji") {
            prompt += `This project uses emoji prefixes in commit messages.\n`;
        }

        // Recent commits for context
        if (recentCommits.length > 0) {
            prompt += `\nRecent commit style:\n`;
            for (const commit of recentCommits.slice(0, 3)) {
                prompt += `- ${commit.subject}\n`;
            }
        }

        // Staged files
        prompt += `\nStaged files:\n`;
        for (const { status: s, file } of status.staged) {
            const action = s === "A" ? "added" : s === "M" ? "modified" : s === "D" ? "deleted" : s === "R" ? "renamed" : "changed";
            prompt += `- ${file} (${action})\n`;
        }

        // Diff
        if (stagedDiff) {
            const maxDiff = 3000;
            if (stagedDiff.length <= maxDiff) {
                prompt += `\nDiff:\n\`\`\`diff\n${stagedDiff}\n\`\`\`\n`;
            } else {
                prompt += `\nDiff (truncated to ${maxDiff} chars):\n\`\`\`diff\n${stagedDiff.substring(0, maxDiff)}...\n\`\`\`\n`;
            }
        }

        prompt += `\nProvide a concise commit message (1-2 lines). First line should be under 72 characters.`;

        return { prompt, style, stagedCount: status.staged.length };
    }
}

module.exports = GitUtils;
