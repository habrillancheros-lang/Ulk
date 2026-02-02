/**
 * Ulk Sidebar Controller
 * Refactored version - loads modular CSS/JS from Sidebars folder
 */

const { HistoryManager } = require("./history.js");
const { ProjectContextManager } = require("./project-context.js");
const FileUtils = require("./file-utils.js");
const TerminalUtils = require("./terminal-utils.js");
const UlkCommandsManager = require("./ulk-commands.js");

class UlkSidebar {
    constructor(claudeProcess) {
        this.claudeProcess = claudeProcess;
        this.webview = null;
        this.messages = [];
        this.currentResponse = "";
        this.isStreaming = false;
        this.historyManager = new HistoryManager();
        this.projectContext = new ProjectContextManager();
        this.fileUtils = new FileUtils();
        this.terminalUtils = new TerminalUtils();
        this.ulkCommands = new UlkCommandsManager();
        this.attachedFiles = [];

        // Performance
        this.webviewInitialized = false;
        this.virtualizedThreshold = 100;
        this.visibleRange = { start: 0, end: 50 };
        this.responseCache = new Map();
        this.cacheMaxSize = 50;

        // Cached CSS/JS content
        this._cssContent = null;
        this._jsContent = null;

        this.init();
    }

    init() {
        this.treeView = new TreeView("com.izo.ulk.sidebar", {
            dataProvider: this
        });

        nova.assistants.registerAssistant(this);

        this.claudeProcess.onMessage((message) => {
            this.handleClaudeMessage(message);
        });

        this.claudeProcess.onStateChange((state, error) => {
            this.handleStateChange(state, error);
        });

        this.createWebView();
        this.projectContext.init();
        this.loadHistoryOnStartup();
        this.notifyProjectContext();
    }

    notifyProjectContext() {
        setTimeout(() => {
            const summary = this.projectContext.getContextSummary();
            this.sendToWebView({
                type: "project_context",
                hasClaudeMd: summary.hasClaudeMd,
                claudeMdLines: summary.claudeMdLines
            });
        }, 600);
    }

    loadHistoryOnStartup() {
        const conversation = this.historyManager.getOrCreateCurrentConversation();
        if (conversation && conversation.messages.length > 0) {
            this.messages = conversation.messages.map(msg => ({
                role: msg.role,
                content: msg.content
            }));

            setTimeout(() => {
                this.sendToWebView({
                    type: "history",
                    messages: this.messages
                });
            }, 500);
        }
    }

    createWebView() {
        this.sidebarItem = new SidebarItem("com.izo.ulk.chat");
        this.initWebView();
    }

    initWebView() {
        this.webviewContent = this.generateChatHTML();
    }

    /**
     * Load CSS from modular files
     */
    loadCSS() {
        if (this._cssContent) return this._cssContent;

        const cssFiles = [
            "base.css",
            "components.css",
            "animations.css",
            "accessibility.css",
            "ulk-picker.css"
        ];

        const parts = [];
        for (const file of cssFiles) {
            const path = nova.path.join(nova.extension.path, "Sidebars", "styles", file);
            try {
                const content = nova.fs.open(path, "r").read();
                parts.push(`/* === ${file} === */\n${content}`);
            } catch (e) {
                console.error(`Failed to load CSS: ${file}`, e);
            }
        }

        this._cssContent = parts.join("\n\n");
        return this._cssContent;
    }

    /**
     * Load JS from modular files
     */
    loadJS() {
        if (this._jsContent) return this._jsContent;

        const jsFiles = [
            "utils.js",
            "ui.js",
            "messages.js",
            "code-blocks.js",
            "keyboard.js",
            "ulk-picker.js",
            "app.js"
        ];

        const parts = [];
        for (const file of jsFiles) {
            const path = nova.path.join(nova.extension.path, "Sidebars", "scripts", file);
            try {
                const content = nova.fs.open(path, "r").read();
                parts.push(`// === ${file} ===\n${content}`);
            } catch (e) {
                console.error(`Failed to load JS: ${file}`, e);
            }
        }

        this._jsContent = parts.join("\n\n");
        return this._jsContent;
    }

    /**
     * Generate HTML with loaded CSS/JS
     */
    generateChatHTML() {
        const css = this.loadCSS();
        const js = this.loadJS();
        const ulkPickerHTML = this.ulkCommands.generatePickerHTML()
            .replace(/`/g, '\\`')
            .replace(/\$/g, '\\$');

        return `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Ulk</title>
    <style>${css}</style>
</head>
<body>
    <a href="#message-input" class="skip-link">Skip to input</a>
    <div id="app">
        <div id="messages-container">
            <div id="welcome" class="welcome">
                <div class="welcome-icon">
                    <svg width="48" height="48" viewBox="0 0 48 48" fill="none">
                        <circle cx="24" cy="24" r="20" fill="var(--accent-color)" opacity="0.1"/>
                        <path d="M24 14v20M14 24h20" stroke="var(--accent-color)" stroke-width="2" stroke-linecap="round"/>
                    </svg>
                </div>
                <h2>Welcome to Ulk</h2>
                <p>Ask me anything about your code. I can help you:</p>
                <ul>
                    <li>Explain complex code</li>
                    <li>Find and fix bugs</li>
                    <li>Refactor and improve code</li>
                    <li>Write new features</li>
                    <li>Answer questions</li>
                </ul>
            </div>
            <div id="messages" role="log" aria-live="polite" aria-label="Chat messages"></div>
        </div>
        <div id="input-container">
            <div id="context-indicator" class="hidden">
                <span id="context-file"></span>
                <button id="clear-context" title="Clear context" aria-label="Clear file context">&times;</button>
            </div>
            <div id="input-wrapper">
                <textarea id="message-input" placeholder="Ask Claude..." rows="1" aria-label="Message input"></textarea>
                <button id="send-button" title="Send message" aria-label="Send message">
                    <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                        <path d="M22 2L11 13M22 2l-7 20-4-9-9-4 20-7z"/>
                    </svg>
                </button>
            </div>
            <div id="status-bar">
                <span id="status-text">Ready</span>
                <div id="status-actions">
                    <button id="ulk-button" title="Open Ulk Commands (⌘U)" aria-label="Open Ulk Commands">⚡ Ulk</button>
                    <button id="stop-button" class="hidden" title="Stop generation" aria-label="Stop generation">Stop</button>
                </div>
            </div>
        </div>
    </div>
    <div id="sr-announcer" class="sr-only" role="status" aria-live="polite" aria-atomic="true"></div>
    <script>
        window.ulkPickerHTML = \`${ulkPickerHTML}\`;
        ${js}
    </script>
</body>
</html>`;
    }

    // === Message Handling ===

    handleClaudeMessage(message) {
        if (!this.webview) return;

        switch (message.type) {
            case "text_delta":
                this.currentResponse += message.content;
                this.isStreaming = true;
                this.sendToWebView({ type: "text_delta", content: message.content });
                break;

            case "content_stop":
                if (this.currentResponse) {
                    this.messages.push({ role: "assistant", content: this.currentResponse });
                    this.historyManager.addMessage("assistant", this.currentResponse);
                    this.currentResponse = "";
                }
                this.isStreaming = false;
                this.sendToWebView({ type: "content_stop" });
                break;

            case "tool_use":
                this.sendToWebView({ type: "tool_use", tool: message.tool, input: message.input });
                break;

            case "thinking_delta":
                this.sendToWebView({ type: "thinking", content: message.content });
                break;

            case "error":
                this.sendToWebView({ type: "error", content: message.content });
                break;
        }
    }

    handleStateChange(state, error) {
        const statusMap = {
            running: "Claude is thinking...",
            completed: "Ready",
            stopped: "Stopped"
        };

        if (statusMap[state]) {
            this.sendToWebView({ type: "status", text: statusMap[state] });
        } else if (state === "error") {
            this.sendToWebView({ type: "error", content: error || "An error occurred" });
        }
    }

    sendToWebView(message) {
        if (this.webview) {
            this.webview.postMessage(message);
        }
    }

    handleWebViewMessage(message) {
        const handlers = {
            message: () => this.sendUserMessage(message.text, message.context),
            stop: () => this.claudeProcess.stopConversation(),
            new_chat: () => this.clearChat(),
            list_conversations: () => this.sendConversationList(),
            switch_conversation: () => this.switchToConversation(message.id),
            remove_file: () => this.removeAttachedFile(message.path),
            clear_files: () => this.clearAttachedFiles(),
            attach_file: () => this.promptAttachFile(),
            apply_code: () => this.applyCodeToEditor(message.code),
            insert_code: () => this.insertCodeAtCursor(message.code),
            run_command: () => this.runTerminalCommand(message.command, message.forceUnsafe),
            stop_command: () => this.terminalUtils.stopCommand(message.processId),
            ulk_command: () => this.executeUlkCommand(message.command)
        };

        const handler = handlers[message.type];
        if (handler) handler();
    }

    // === Commands ===

    executeUlkCommand(commandId) {
        const command = this.ulkCommands.getCommand(commandId);
        if (!command) {
            this.sendToWebView({ type: "error", content: `Unknown Ulk command: ${commandId}` });
            return;
        }

        const cmdString = this.ulkCommands.getCommandString(commandId);
        this.sendToWebView({ type: "system", content: `🚀 Launching ${command.icon} ${command.name}...` });
        this.sendUserMessage(cmdString);
    }

    async runTerminalCommand(command, forceUnsafe = false) {
        this.sendToWebView({ type: "command_start", command });

        const result = await this.terminalUtils.executeCommand(command, {
            cwd: nova.workspace.path,
            forceUnsafe
        });

        this.sendToWebView({
            type: "command_result",
            command,
            success: result.success,
            output: this.terminalUtils.formatOutput(result),
            blocked: result.blocked
        });

        if (result.success) {
            this.messages.push({
                role: "system",
                content: `Command: \`${command}\`\n\`\`\`\n${result.stdout || "(no output)"}\n\`\`\``
            });
        }
    }

    applyCodeToEditor(code) {
        const editor = nova.workspace.activeTextEditor;
        if (!editor) {
            nova.workspace.showWarningMessage("No active editor to apply code to.");
            return;
        }

        const selection = editor.selectedRange;
        if (selection.length === 0) {
            this.insertCodeAtCursor(code);
            return;
        }

        editor.edit((edit) => edit.replace(selection, code));
    }

    insertCodeAtCursor(code) {
        const editor = nova.workspace.activeTextEditor;
        if (!editor) {
            nova.workspace.showWarningMessage("No active editor to insert code into.");
            return;
        }

        const position = editor.selectedRange.start;
        editor.edit((edit) => edit.insert(position, code));
    }

    // === File Handling ===

    async promptAttachFile() {
        const paths = nova.workspace.showChooseFile({
            prompt: "Attach File",
            allowMultiple: true
        });

        if (!paths || paths.length === 0) return;

        const errors = [];
        for (const filePath of paths) {
            const result = await this.fileUtils.readFileSafe(filePath);

            if (result.success) {
                this.addAttachedFile(result.path, result.content);
                if (result.truncated) {
                    this.sendToWebView({ type: "warning", content: `File "${result.path}" was truncated (too large)` });
                }
            } else {
                errors.push(`${filePath}: ${result.error}`);
            }
        }

        if (errors.length > 0) {
            this.sendToWebView({ type: "warning", content: "Some files could not be attached:\n" + errors.join("\n") });
        }
    }

    addAttachedFile(filePath, content, selection = null) {
        const existingIndex = this.attachedFiles.findIndex(f => f.path === filePath);
        const fileInfo = {
            path: filePath,
            name: nova.path.basename(filePath),
            content,
            selection,
            addedAt: Date.now()
        };

        if (existingIndex >= 0) {
            this.attachedFiles[existingIndex] = fileInfo;
        } else {
            if (this.attachedFiles.length >= 10) this.attachedFiles.shift();
            this.attachedFiles.push(fileInfo);
        }

        this.notifyAttachedFiles();
    }

    removeAttachedFile(filePath) {
        this.attachedFiles = this.attachedFiles.filter(f => f.path !== filePath);
        this.notifyAttachedFiles();
    }

    clearAttachedFiles() {
        this.attachedFiles = [];
        this.notifyAttachedFiles();
    }

    notifyAttachedFiles() {
        this.sendToWebView({
            type: "attached_files",
            files: this.attachedFiles.map(f => ({
                path: f.path,
                name: f.name,
                hasSelection: f.selection !== null
            }))
        });
    }

    getAttachedFilesContext() {
        if (this.attachedFiles.length === 0) return null;

        const parts = this.attachedFiles.map(file => {
            let header = `## File: ${file.name}`;
            if (file.selection) {
                header += ` (lines ${file.selection.start}-${file.selection.end})`;
            }
            return header + "\n\n```\n" + file.content + "\n```";
        });

        return "# Attached Files\n\n" + parts.join("\n\n");
    }

    setContext(filePath, content, selection = null) {
        this.addAttachedFile(filePath, content, selection);
    }

    // === Conversation Management ===

    async sendUserMessage(text, context = null) {
        this.messages.push({ role: "user", content: text });
        this.historyManager.addMessage("user", text);

        let messageToSend = this.buildMessageWithContext(text);
        await this.claudeProcess.sendMessage(messageToSend);
    }

    buildMessageWithContext(userText) {
        const parts = [];

        if (this.messages.length === 1 && this.projectContext.hasClaudeMd()) {
            parts.push(this.projectContext.getProjectInstructions());
        }

        const filesContext = this.getAttachedFilesContext();
        if (filesContext) parts.push(filesContext);

        if (parts.length > 0) {
            parts.push("# User Request\n\n" + userText);
            return parts.join("\n\n---\n\n");
        }

        return userText;
    }

    sendConversationList() {
        const conversations = this.historyManager.listConversations();
        this.sendToWebView({
            type: "conversations",
            list: conversations,
            currentId: this.historyManager.currentConversationId
        });
    }

    switchToConversation(id) {
        const conversation = this.historyManager.switchConversation(id);
        if (conversation) {
            this.messages = conversation.messages.map(msg => ({ role: msg.role, content: msg.content }));
            this.claudeProcess.clearConversation();
            this.sendToWebView({ type: "clear" });
            this.sendToWebView({ type: "history", messages: this.messages });
        }
    }

    clearChat() {
        this.messages = [];
        this.currentResponse = "";
        this.attachedFiles = [];
        this.claudeProcess.clearConversation();
        this.sendToWebView({ type: "clear" });
        this.historyManager.createConversation();
    }

    // === TreeDataProvider ===

    getChildren(element) {
        if (!element) {
            return this.messages.map((msg, i) => ({ id: `msg-${i}`, ...msg }));
        }
        return [];
    }

    getTreeItem(element) {
        const item = new TreeItem(element.content.substring(0, 50));
        item.descriptiveText = element.role;
        return item;
    }

    // === Caching ===

    generateCacheKey(prompt, context) {
        const contextHash = context
            ? JSON.stringify(this.attachedFiles.map(f => f.path + f.content.length))
            : "";
        return `${prompt}|${contextHash}`;
    }

    getCachedResponse(prompt, context) {
        const key = this.generateCacheKey(prompt, context);
        const cached = this.responseCache.get(key);
        if (cached && Date.now() - cached.timestamp < 300000) {
            return cached.response;
        }
        return null;
    }

    cacheResponse(prompt, context, response) {
        const key = this.generateCacheKey(prompt, context);

        if (this.responseCache.size >= this.cacheMaxSize) {
            const firstKey = this.responseCache.keys().next().value;
            this.responseCache.delete(firstKey);
        }

        this.responseCache.set(key, { response, timestamp: Date.now() });
    }

    invalidateCacheForFile(filePath) {
        for (const [key] of this.responseCache.entries()) {
            if (key.includes(filePath)) {
                this.responseCache.delete(key);
            }
        }
    }

    // === Virtualization ===

    getVirtualizedMessages() {
        if (this.messages.length <= this.virtualizedThreshold) {
            return this.messages;
        }

        const buffer = 10;
        const start = Math.max(0, this.visibleRange.start - buffer);
        const end = Math.min(this.messages.length, this.visibleRange.end + buffer);

        return this.messages.slice(start, end).map((msg, i) => ({
            ...msg,
            virtualIndex: start + i
        }));
    }

    updateVisibleRange(start, end) {
        this.visibleRange = { start, end };

        if (this.messages.length > this.virtualizedThreshold) {
            this.sendToWebView({
                type: "virtualized_update",
                messages: this.getVirtualizedMessages(),
                totalCount: this.messages.length,
                visibleRange: this.visibleRange
            });
        }
    }

    // === Cleanup ===

    dispose() {
        if (this.treeView) this.treeView.dispose();
        if (this.webview) this.webview.dispose();
        if (this.terminalUtils) this.terminalUtils.dispose();
        this.responseCache.clear();
    }
}

module.exports = UlkSidebar;
