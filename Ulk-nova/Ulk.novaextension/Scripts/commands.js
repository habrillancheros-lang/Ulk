/**
 * Command Handler for Claude Code Extension
 */

class CommandHandler {
    constructor(sidebar, claudeProcess, gitUtils = null) {
        this.sidebar = sidebar;
        this.claudeProcess = claudeProcess;
        this.gitUtils = gitUtils;
    }

    /**
     * Start a new chat
     */
    newChat() {
        this.sidebar.clearChat();
        nova.workspace.showInformativeMessage("Started a new chat");
    }

    /**
     * Ask Claude about selected code
     */
    async askAboutSelection(editor) {
        const selection = this.getSelection(editor);
        if (!selection) {
            nova.workspace.showWarningMessage("Please select some code first");
            return;
        }

        // Prompt user for question
        const question = await this.promptForInput("What would you like to know about this code?");
        if (!question) return;

        await this.sendWithContext(editor, selection, question);
    }

    /**
     * Explain selected code
     */
    async explainCode(editor) {
        const selection = this.getSelection(editor);
        if (!selection) {
            nova.workspace.showWarningMessage("Please select some code first");
            return;
        }

        const prompt = `Please explain this code in detail. What does it do? How does it work? Are there any potential issues or improvements?`;
        await this.sendWithContext(editor, selection, prompt);
    }

    /**
     * Fix selected code
     */
    async fixCode(editor) {
        const selection = this.getSelection(editor);
        if (!selection) {
            nova.workspace.showWarningMessage("Please select some code first");
            return;
        }

        // Optionally ask for error description
        const errorDesc = await this.promptForInput("Describe the issue (optional, press Enter to skip):");

        let prompt = `Please analyze this code and fix any bugs or issues.`;
        if (errorDesc) {
            prompt += ` The reported issue is: ${errorDesc}`;
        }
        prompt += ` Provide the corrected code and explain what was wrong.`;

        await this.sendWithContext(editor, selection, prompt);
    }

    /**
     * Refactor selected code
     */
    async refactorCode(editor) {
        const selection = this.getSelection(editor);
        if (!selection) {
            nova.workspace.showWarningMessage("Please select some code first");
            return;
        }

        // Ask for refactoring goals
        const goals = await this.promptForInput("What are your refactoring goals? (e.g., improve readability, performance, etc.)");

        let prompt = `Please refactor this code to improve it.`;
        if (goals) {
            prompt += ` Focus on: ${goals}`;
        }
        prompt += ` Provide the refactored code and explain the changes made.`;

        await this.sendWithContext(editor, selection, prompt);
    }

    /**
     * Get selection from editor
     */
    getSelection(editor) {
        if (!editor) return null;

        const selectedRanges = editor.selectedRanges;
        if (!selectedRanges || selectedRanges.length === 0) return null;

        const range = selectedRanges[0];
        if (range.empty) return null;

        const text = editor.getTextInRange(range);
        if (!text || !text.trim()) return null;

        // Get line numbers
        const document = editor.document;
        const startLine = document.getLineForPosition(range.start);
        const endLine = document.getLineForPosition(range.end);

        return {
            text: text,
            start: startLine + 1,
            end: endLine + 1,
            range: range
        };
    }

    /**
     * Send message with file context
     */
    async sendWithContext(editor, selection, message) {
        const document = editor.document;
        if (!document) return;

        const filePath = document.path;
        const fileName = nova.path.basename(filePath);
        const fileContent = editor.getTextInRange(new Range(0, document.length));
        const language = document.syntax || "plaintext";

        // Set context in sidebar
        this.sidebar.setContext(filePath, fileContent, selection);

        // Build context message
        let contextMessage = `File: ${fileName} (${language})\n`;
        contextMessage += `Selected code (lines ${selection.start}-${selection.end}):\n`;
        contextMessage += "```" + language + "\n";
        contextMessage += selection.text;
        contextMessage += "\n```\n\n";
        contextMessage += message;

        // Show sidebar
        nova.workspace.showSidebar();

        // Send to Claude
        await this.claudeProcess.sendMessage(contextMessage);
    }

    /**
     * Prompt user for input
     */
    async promptForInput(placeholder) {
        return new Promise((resolve) => {
            nova.workspace.showInputPanel(placeholder, {
                placeholder: placeholder,
                value: ""
            }, (value) => {
                resolve(value);
            });
        });
    }

    /**
     * Apply code changes from Claude
     */
    async applyCodeChanges(editor, newCode) {
        if (!editor) return false;

        const selectedRanges = editor.selectedRanges;
        if (!selectedRanges || selectedRanges.length === 0) return false;

        const range = selectedRanges[0];

        return editor.edit((edit) => {
            edit.replace(range, newCode);
        });
    }

    /**
     * Insert code at cursor
     */
    async insertCode(editor, code) {
        if (!editor) return false;

        const position = editor.selectedRange.start;

        return editor.edit((edit) => {
            edit.insert(position, code);
        });
    }

    /**
     * Suggest a commit message based on staged changes
     */
    async suggestCommit() {
        if (!this.gitUtils) {
            nova.workspace.showWarningMessage("Git utils not available");
            return;
        }

        const isRepo = await this.gitUtils.isGitRepository();
        if (!isRepo) {
            nova.workspace.showWarningMessage("Not a git repository");
            return;
        }

        const result = await this.gitUtils.buildCommitPrompt();

        if (result.error) {
            nova.workspace.showWarningMessage(result.error);
            return;
        }

        // Show sidebar
        nova.workspace.showSidebar();

        // Send to Claude
        await this.claudeProcess.sendMessage(result.prompt);
    }

    /**
     * Ask Claude with git context included
     */
    async askWithGitContext(editor) {
        if (!this.gitUtils) {
            // Fallback to regular ask
            return this.askAboutSelection(editor);
        }

        const selection = this.getSelection(editor);
        if (!selection) {
            nova.workspace.showWarningMessage("Please select some code first");
            return;
        }

        // Prompt user for question
        const question = await this.promptForInput("What would you like to know? (Git context will be included)");
        if (!question) return;

        // Get git context
        const gitContext = await this.gitUtils.buildGitContext();

        // Build message with git context
        const document = editor.document;
        const filePath = document.path;
        const fileName = nova.path.basename(filePath);
        const language = document.syntax || "plaintext";

        let contextMessage = `File: ${fileName} (${language})\n`;
        contextMessage += `Selected code (lines ${selection.start}-${selection.end}):\n`;
        contextMessage += "```" + language + "\n";
        contextMessage += selection.text;
        contextMessage += "\n```\n";

        if (gitContext) {
            contextMessage += gitContext;
        }

        contextMessage += `\n${question}`;

        // Show sidebar
        nova.workspace.showSidebar();

        // Send to Claude
        await this.claudeProcess.sendMessage(contextMessage);
    }

    /**
     * Get git status summary
     */
    async getGitStatus() {
        if (!this.gitUtils) {
            return null;
        }

        const isRepo = await this.gitUtils.isGitRepository();
        if (!isRepo) {
            return null;
        }

        return await this.gitUtils.getStatus();
    }
}

module.exports = CommandHandler;
