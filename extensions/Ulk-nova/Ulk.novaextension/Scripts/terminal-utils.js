/**
 * Terminal Utilities for Claude Code
 * Handles execution of commands suggested by Claude
 *
 * Note: Uses Nova's Process API (not Node.js child_process)
 * Commands are validated before execution with safety checks
 */

class TerminalUtils {
    constructor() {
        this.runningProcesses = new Map();
        this.maxConcurrent = 3;
        this.outputCallbacks = new Set();
    }

    /**
     * Register callback for command output
     */
    onOutput(callback) {
        this.outputCallbacks.add(callback);
        return () => this.outputCallbacks.delete(callback);
    }

    /**
     * Notify output to all callbacks
     */
    notifyOutput(data) {
        for (const callback of this.outputCallbacks) {
            try {
                callback(data);
            } catch (e) {
                console.error("Error in terminal output callback:", e);
            }
        }
    }

    /**
     * Detect shell commands in Claude's response
     * Returns array of { command, language, context }
     */
    detectCommands(text) {
        const commands = [];
        const codeBlockRegex = /```(bash|sh|shell|zsh|terminal)?\n([\s\S]*?)```/g;
        let match;

        while ((match = codeBlockRegex.exec(text)) !== null) {
            const language = match[1] || "bash";
            const code = match[2].trim();

            // Split by newlines for multiple commands
            const lines = code.split("\n").filter(line => {
                // Filter out comments and empty lines
                const trimmed = line.trim();
                return trimmed && !trimmed.startsWith("#");
            });

            for (const line of lines) {
                // Skip lines that look like output, not commands
                if (this.looksLikeOutput(line)) continue;

                commands.push({
                    command: line.trim(),
                    language: language,
                    isSafe: this.isCommandSafe(line)
                });
            }
        }

        return commands;
    }

    /**
     * Check if a line looks like command output rather than a command
     */
    looksLikeOutput(line) {
        const outputPatterns = [
            /^[\s]*[\d]+\s/,           // Numbered output
            /^[\s]*-.*\..*$/,          // File listings
            /^[\s]*total\s+\d+/,       // ls total line
            /^[\s]*\d+\.\d+/,          // Version numbers as output
            /^[\s]*[A-Z].*:\s/,        // Key: Value output
            /^[\s]*\.{2,}/,            // Ellipsis
        ];

        return outputPatterns.some(pattern => pattern.test(line));
    }

    /**
     * Check if a command is safe to run
     * Returns false for destructive/dangerous commands
     */
    isCommandSafe(command) {
        const dangerousPatterns = [
            /\brm\s+-rf?\s+[\/~]/,     // rm -rf with root or home
            /\brm\s+.*\*/,              // rm with wildcards
            /\bsudo\b/,                 // sudo commands
            /\bdd\b/,                   // dd command
            /\bmkfs\b/,                 // filesystem creation
            /\bformat\b/,               // format command
            />\s*\/dev\//,              // Writing to devices
            /\bchmod\s+777/,            // Overly permissive chmod
            /\bchown\s+-R\s+.*\//,      // Recursive chown on system paths
            /\bcurl.*\|\s*(bash|sh)/,   // Pipe curl to shell
            /\bwget.*\|\s*(bash|sh)/,   // Pipe wget to shell
            /\beval\b/,                 // eval command
            /:\(\)\s*{\s*:\|:/,         // Fork bomb
        ];

        const normalizedCmd = command.toLowerCase().trim();
        return !dangerousPatterns.some(pattern => pattern.test(normalizedCmd));
    }

    /**
     * Execute a command using Nova's Process API
     * Commands are validated before execution
     */
    async executeCommand(command, options = {}) {
        const {
            cwd = nova.workspace.path,
            timeout = 30000
        } = options;

        // Safety check - block dangerous commands unless explicitly allowed
        if (!this.isCommandSafe(command) && !options.forceUnsafe) {
            return {
                success: false,
                error: "Command blocked for safety. Use 'Run Anyway' to override.",
                blocked: true
            };
        }

        // Check concurrent limit
        if (this.runningProcesses.size >= this.maxConcurrent) {
            return {
                success: false,
                error: "Too many concurrent commands. Please wait."
            };
        }

        const processId = Date.now().toString();

        try {
            // Use Nova's Process API with arguments array (not shell string)
            const proc = new Process("/bin/bash", {
                args: ["-c", command],
                cwd: cwd,
                shell: false,  // Explicit: don't use additional shell
                env: {
                    TERM: "dumb",
                    NO_COLOR: "1",
                    PATH: "/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin"
                }
            });

            let stdout = "";
            let stderr = "";

            this.runningProcesses.set(processId, proc);

            // Notify start
            this.notifyOutput({
                type: "start",
                processId,
                command
            });

            proc.onStdout((data) => {
                stdout += data;
                this.notifyOutput({
                    type: "stdout",
                    processId,
                    data
                });
            });

            proc.onStderr((data) => {
                stderr += data;
                this.notifyOutput({
                    type: "stderr",
                    processId,
                    data
                });
            });

            return new Promise((resolve) => {
                const timeoutId = setTimeout(() => {
                    proc.terminate();
                    resolve({
                        success: false,
                        error: "Command timed out after " + (timeout / 1000) + "s",
                        stdout,
                        stderr
                    });
                }, timeout);

                proc.onDidExit((status) => {
                    clearTimeout(timeoutId);
                    this.runningProcesses.delete(processId);

                    const result = {
                        success: status === 0,
                        exitCode: status,
                        stdout: stdout.trim(),
                        stderr: stderr.trim()
                    };

                    this.notifyOutput({
                        type: "complete",
                        processId,
                        ...result
                    });

                    resolve(result);
                });

                proc.start();
            });

        } catch (error) {
            this.runningProcesses.delete(processId);
            return {
                success: false,
                error: error.message || "Failed to execute command"
            };
        }
    }

    /**
     * Execute multiple commands sequentially
     */
    async executeCommands(commands, options = {}) {
        const results = [];

        for (const cmd of commands) {
            const result = await this.executeCommand(cmd.command || cmd, options);
            results.push({
                command: cmd.command || cmd,
                ...result
            });

            // Stop on first error unless continueOnError is set
            if (!result.success && !options.continueOnError) {
                break;
            }
        }

        return results;
    }

    /**
     * Stop a running command
     */
    stopCommand(processId) {
        const proc = this.runningProcesses.get(processId);
        if (proc) {
            proc.terminate();
            this.runningProcesses.delete(processId);
            return true;
        }
        return false;
    }

    /**
     * Stop all running commands
     */
    stopAll() {
        for (const [id, proc] of this.runningProcesses) {
            proc.terminate();
        }
        this.runningProcesses.clear();
    }

    /**
     * Get count of running processes
     */
    getRunningCount() {
        return this.runningProcesses.size;
    }

    /**
     * Format command output for display
     */
    formatOutput(result) {
        let output = "";

        if (result.stdout) {
            output += result.stdout;
        }

        if (result.stderr) {
            output += (output ? "\n" : "") + "⚠️ " + result.stderr;
        }

        if (result.error) {
            output += (output ? "\n" : "") + "❌ " + result.error;
        }

        return output || "(no output)";
    }

    /**
     * Dispose of resources
     */
    dispose() {
        this.stopAll();
        this.outputCallbacks.clear();
    }
}

// Export for Nova
if (typeof module !== "undefined") {
    module.exports = TerminalUtils;
}
