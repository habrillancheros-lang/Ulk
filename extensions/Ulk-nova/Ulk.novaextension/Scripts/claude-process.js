/**
 * Claude Code Process Manager
 * Handles communication with the Claude CLI
 */

class ClaudeCodeProcess {
    constructor() {
        this.process = null;
        this.conversationId = null;
        this.isRunning = false;
        this.outputBuffer = "";
        this.messageCallbacks = new Set();
        this.stateCallbacks = new Set();
        this.responseTimeout = null;
        this.timeoutDuration = 120000; // 2 minutes default

        // Retry configuration
        this.maxRetries = 3;
        this.retryCount = 0;
        this.baseRetryDelay = 1000; // 1 second
        this.lastMessage = null;
        this.lastContext = null;

        // Error messages mapping
        this.errorMessages = {
            'ECONNREFUSED': 'Unable to connect to Claude API. Please check your internet connection.',
            'ETIMEDOUT': 'Connection to Claude API timed out. Please try again.',
            'ENOTFOUND': 'Unable to reach Claude API servers. Please check your internet connection.',
            'rate_limit': 'API rate limit exceeded. Please wait a moment before trying again.',
            'authentication': 'Authentication failed. Please run "claude auth" to re-authenticate.',
            'invalid_api_key': 'Invalid API key. Please check your API key configuration.',
            'insufficient_quota': 'API quota exceeded. Please check your account usage.',
            'overloaded': 'Claude API is currently overloaded. Please try again shortly.',
            'Command not found': 'Claude CLI not found. Please install it with: npm install -g @anthropic-ai/claude-code'
        };
    }

    /**
     * Get user-friendly error message
     */
    getFriendlyErrorMessage(error) {
        const errorStr = String(error);

        for (const [key, message] of Object.entries(this.errorMessages)) {
            if (errorStr.includes(key)) {
                return message;
            }
        }

        // Default message
        if (errorStr.includes('network') || errorStr.includes('fetch')) {
            return 'Network error occurred. Please check your internet connection.';
        }

        return `Error: ${errorStr}`;
    }

    /**
     * Check if error is retryable
     */
    isRetryableError(error) {
        const errorStr = String(error);
        const retryablePatterns = [
            'ECONNREFUSED',
            'ETIMEDOUT',
            'ENOTFOUND',
            'ECONNRESET',
            'rate_limit',
            'overloaded',
            '429',  // Too Many Requests
            '503',  // Service Unavailable
            '502',  // Bad Gateway
            'network'
        ];

        return retryablePatterns.some(pattern => errorStr.includes(pattern));
    }

    /**
     * Calculate retry delay with exponential backoff
     */
    getRetryDelay() {
        // Exponential backoff: 1s, 2s, 4s, ...
        return this.baseRetryDelay * Math.pow(2, this.retryCount);
    }

    /**
     * Attempt retry if applicable
     */
    async attemptRetry() {
        if (this.retryCount >= this.maxRetries) {
            return false;
        }

        if (!this.lastMessage) {
            return false;
        }

        this.retryCount++;
        const delay = this.getRetryDelay();

        this.notifyMessage({
            type: 'status',
            content: `Retrying in ${delay / 1000}s... (attempt ${this.retryCount}/${this.maxRetries})`
        });

        await new Promise(resolve => setTimeout(resolve, delay));

        // Retry the last message
        if (this.lastContext) {
            await this.sendMessageWithContext(
                this.lastMessage,
                this.lastContext.file,
                this.lastContext.content,
                this.lastContext.selection
            );
        } else {
            await this.sendMessage(this.lastMessage);
        }

        return true;
    }

    /**
     * Reset retry state on successful response
     */
    resetRetryState() {
        this.retryCount = 0;
    }

    /**
     * Check if Claude CLI is available
     */
    async checkAvailability() {
        return new Promise((resolve) => {
            const process = new Process("/usr/bin/env", {
                args: ["which", "claude"],
                shell: true
            });

            let found = false;

            process.onStdout((line) => {
                if (line.trim()) {
                    found = true;
                }
            });

            process.onDidExit((status) => {
                resolve(found && status === 0);
            });

            process.start();
        });
    }

    /**
     * Get the Claude CLI path
     */
    getClaudePath() {
        // Try common installation paths
        const paths = [
            "/usr/local/bin/claude",
            "/opt/homebrew/bin/claude",
            `${nova.path.expandUser("~")}/.npm-global/bin/claude`,
            `${nova.path.expandUser("~")}/.local/bin/claude`
        ];

        for (const path of paths) {
            if (nova.fs.access(path, nova.fs.constants.X_OK)) {
                return path;
            }
        }

        // Fallback to PATH
        return "claude";
    }

    /**
     * Start a new conversation
     */
    async startConversation(options = {}) {
        if (this.process) {
            this.stopConversation();
        }

        const claudePath = this.getClaudePath();
        const workspacePath = nova.workspace.path || nova.path.expandUser("~");

        const args = ["--print", "--output-format", "stream-json"];

        // Add model if specified
        const model = nova.config.get("com.anthropic.claudecode.model");
        if (model) {
            args.push("--model", model);
        }

        // Resume conversation if we have one
        if (this.conversationId && options.resume !== false) {
            args.push("--resume", this.conversationId);
        }

        // Add initial prompt if provided
        if (options.prompt) {
            args.push("--prompt", options.prompt);
        }

        this.process = new Process("/usr/bin/env", {
            args: ["claude", ...args],
            cwd: workspacePath,
            env: {
                ...process.env,
                TERM: "dumb",
                NO_COLOR: "1"
            },
            shell: true
        });

        this.setupProcessHandlers();
        this.isRunning = true;
        this.notifyStateChange("running");

        try {
            this.process.start();
            return true;
        } catch (error) {
            console.error("Failed to start Claude process:", error);
            this.isRunning = false;
            this.notifyStateChange("error", error.message);
            return false;
        }
    }

    /**
     * Setup process event handlers
     */
    setupProcessHandlers() {
        this.outputBuffer = "";

        // Start response timeout
        this.startResponseTimeout();

        this.process.onStdout((data) => {
            this.outputBuffer += data;
            this.resetResponseTimeout(); // Reset on data received
            this.processOutput();
        });

        this.process.onStderr((data) => {
            console.warn("Claude stderr:", data);
        });

        this.process.onDidExit((status) => {
            this.clearResponseTimeout();
            this.isRunning = false;
            this.process = null;

            if (status === 0) {
                this.notifyStateChange("completed");
            } else {
                this.notifyStateChange("error", `Process exited with status ${status}`);
            }
        });
    }

    /**
     * Start response timeout
     */
    startResponseTimeout() {
        this.clearResponseTimeout();
        this.responseTimeout = setTimeout(() => {
            if (this.isRunning) {
                this.notifyMessage({
                    type: "error",
                    content: "Response timeout - Claude took too long to respond"
                });
                this.stopConversation();
            }
        }, this.timeoutDuration);
    }

    /**
     * Reset response timeout (called on data received)
     */
    resetResponseTimeout() {
        if (this.responseTimeout) {
            this.startResponseTimeout();
        }
    }

    /**
     * Clear response timeout
     */
    clearResponseTimeout() {
        if (this.responseTimeout) {
            clearTimeout(this.responseTimeout);
            this.responseTimeout = null;
        }
    }

    /**
     * Set timeout duration in milliseconds
     */
    setTimeoutDuration(ms) {
        this.timeoutDuration = ms;
    }

    /**
     * Process buffered output
     */
    processOutput() {
        const lines = this.outputBuffer.split("\n");
        this.outputBuffer = lines.pop() || "";

        for (const line of lines) {
            if (!line.trim()) continue;

            try {
                const event = JSON.parse(line);
                this.handleEvent(event);
            } catch (e) {
                // Not JSON, treat as plain text
                this.notifyMessage({
                    type: "text",
                    content: line
                });
            }
        }
    }

    /**
     * Handle a parsed event from Claude
     */
    handleEvent(event) {
        switch (event.type) {
            case "assistant":
                if (event.message) {
                    // Extract conversation ID from the message
                    if (event.message.id) {
                        this.conversationId = event.message.id.split("_")[0];
                    }

                    this.notifyMessage({
                        type: "assistant",
                        content: this.extractContent(event.message.content),
                        raw: event
                    });
                }
                break;

            case "content_block_start":
                if (event.content_block) {
                    this.notifyMessage({
                        type: "content_start",
                        blockType: event.content_block.type,
                        raw: event
                    });
                }
                break;

            case "content_block_delta":
                if (event.delta) {
                    if (event.delta.type === "text_delta") {
                        this.notifyMessage({
                            type: "text_delta",
                            content: event.delta.text,
                            raw: event
                        });
                    } else if (event.delta.type === "thinking_delta") {
                        this.notifyMessage({
                            type: "thinking_delta",
                            content: event.delta.thinking,
                            raw: event
                        });
                    }
                }
                break;

            case "content_block_stop":
                // Reset retry state on successful response
                this.resetRetryState();
                this.notifyMessage({
                    type: "content_stop",
                    raw: event
                });
                break;

            case "result":
                // Reset retry state on successful result
                this.resetRetryState();
                this.notifyMessage({
                    type: "result",
                    content: event.result,
                    subtype: event.subtype,
                    raw: event
                });
                break;

            case "tool_use":
                this.notifyMessage({
                    type: "tool_use",
                    tool: event.name,
                    input: event.input,
                    raw: event
                });
                break;

            case "tool_result":
                this.notifyMessage({
                    type: "tool_result",
                    content: event.content,
                    raw: event
                });
                break;

            case "error":
                const errorContent = event.error?.message || "Unknown error";
                const friendlyMessage = this.getFriendlyErrorMessage(errorContent);

                // Check if error is retryable
                if (this.isRetryableError(errorContent)) {
                    this.attemptRetry().then(retried => {
                        if (!retried) {
                            this.notifyMessage({
                                type: "error",
                                content: friendlyMessage + " (max retries exceeded)",
                                raw: event
                            });
                        }
                    });
                } else {
                    this.notifyMessage({
                        type: "error",
                        content: friendlyMessage,
                        raw: event
                    });
                }
                break;

            case "system":
                this.notifyMessage({
                    type: "system",
                    content: event.message,
                    raw: event
                });
                break;

            default:
                // Forward unknown events
                this.notifyMessage({
                    type: "unknown",
                    eventType: event.type,
                    raw: event
                });
        }
    }

    /**
     * Extract text content from message content array
     */
    extractContent(content) {
        if (!Array.isArray(content)) {
            return content;
        }

        return content
            .filter(block => block.type === "text")
            .map(block => block.text)
            .join("");
    }

    /**
     * Send a message to Claude
     */
    async sendMessage(message, options = {}) {
        // Store for potential retry
        this.lastMessage = message;
        this.lastContext = null;

        // If no process is running, start a new conversation
        if (!this.process || !this.isRunning) {
            await this.startConversation({
                prompt: message,
                ...options
            });
            return;
        }

        // Write to stdin if process is running
        if (this.process && this.isRunning) {
            const writer = this.process.stdin.getWriter();
            await writer.write(message + "\n");
            writer.releaseLock();
        }
    }

    /**
     * Send a message with file context
     */
    async sendMessageWithContext(message, filePath, fileContent, selection = null) {
        // Store for potential retry
        this.lastMessage = message;
        this.lastContext = { file: filePath, content: fileContent, selection };

        let contextMessage = message;

        if (filePath && fileContent) {
            contextMessage = `File: ${filePath}\n`;
            if (selection) {
                contextMessage += `Selected code (lines ${selection.start}-${selection.end}):\n\`\`\`\n${selection.text}\n\`\`\`\n\n`;
            } else {
                contextMessage += `\`\`\`\n${fileContent}\n\`\`\`\n\n`;
            }
            contextMessage += message;
        }

        await this.sendMessage(contextMessage);
    }

    /**
     * Stop the current conversation
     */
    stopConversation() {
        this.clearResponseTimeout();
        if (this.process) {
            this.process.terminate();
            this.process = null;
            this.isRunning = false;
            this.notifyStateChange("stopped");
        }
    }

    /**
     * Register a callback for messages
     */
    onMessage(callback) {
        this.messageCallbacks.add(callback);
        return () => this.messageCallbacks.delete(callback);
    }

    /**
     * Register a callback for state changes
     */
    onStateChange(callback) {
        this.stateCallbacks.add(callback);
        return () => this.stateCallbacks.delete(callback);
    }

    /**
     * Notify all message callbacks
     */
    notifyMessage(message) {
        for (const callback of this.messageCallbacks) {
            try {
                callback(message);
            } catch (error) {
                console.error("Error in message callback:", error);
            }
        }
    }

    /**
     * Notify all state change callbacks
     */
    notifyStateChange(state, error = null) {
        for (const callback of this.stateCallbacks) {
            try {
                callback(state, error);
            } catch (error) {
                console.error("Error in state callback:", error);
            }
        }
    }

    /**
     * Get current conversation ID
     */
    getConversationId() {
        return this.conversationId;
    }

    /**
     * Clear current conversation
     */
    clearConversation() {
        this.conversationId = null;
    }

    /**
     * Dispose of resources
     */
    dispose() {
        this.stopConversation();
        this.messageCallbacks.clear();
        this.stateCallbacks.clear();
    }
}

module.exports = ClaudeCodeProcess;
