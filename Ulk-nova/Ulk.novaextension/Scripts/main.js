/**
 * Ulk Extension for Nova
 * Main entry point
 */

const UlkSidebar = require('./sidebar.js');
const ClaudeProcess = require('./claude-process.js');
const CommandHandler = require('./commands.js');
const GitUtils = require('./git-utils.js');

let sidebar = null;
let claudeProcess = null;
let gitUtils = null;

/**
 * Extension activation
 */
exports.activate = function() {
    console.log("Ulk extension activated");

    // Initialize Claude process manager
    claudeProcess = new ClaudeProcess();

    // Initialize sidebar
    sidebar = new UlkSidebar(claudeProcess);

    // Initialize git utils
    gitUtils = new GitUtils();

    // Register commands
    registerCommands();

    // Check if Claude CLI is available
    checkClaudeCLI();
};

/**
 * Extension deactivation
 */
exports.deactivate = function() {
    console.log("Ulk extension deactivated");

    if (claudeProcess) {
        claudeProcess.dispose();
        claudeProcess = null;
    }

    if (sidebar) {
        sidebar.dispose();
        sidebar = null;
    }
};

/**
 * Register all extension commands
 */
function registerCommands() {
    const commandHandler = new CommandHandler(sidebar, claudeProcess, gitUtils);

    // Open sidebar command
    nova.commands.register("com.izo.ulk.open", () => {
        nova.workspace.showSidebar();
    });

    // New chat command
    nova.commands.register("com.izo.ulk.newChat", () => {
        commandHandler.newChat();
    });

    // Settings command
    nova.commands.register("com.izo.ulk.openSettings", () => {
        nova.workspace.openConfig();
    });

    // Ask about selection
    nova.commands.register("com.izo.ulk.askAboutSelection", (editor) => {
        commandHandler.askAboutSelection(editor);
    });

    // Explain code
    nova.commands.register("com.izo.ulk.explainCode", (editor) => {
        commandHandler.explainCode(editor);
    });

    // Fix code
    nova.commands.register("com.izo.ulk.fixCode", (editor) => {
        commandHandler.fixCode(editor);
    });

    // Refactor code
    nova.commands.register("com.izo.ulk.refactorCode", (editor) => {
        commandHandler.refactorCode(editor);
    });

    // Suggest commit message
    nova.commands.register("com.izo.ulk.suggestCommit", () => {
        commandHandler.suggestCommit();
    });

    // Ask with git context
    nova.commands.register("com.izo.ulk.askWithGitContext", (editor) => {
        commandHandler.askWithGitContext(editor);
    });

    // Stop generation
    nova.commands.register("com.izo.ulk.stopGeneration", () => {
        claudeProcess.stopConversation();
    });

    // Ulk Commands picker
    nova.commands.register("com.izo.ulk.ulkCommands", () => {
        // Open sidebar and show Ulk picker
        nova.workspace.showSidebar();
        sidebar.sendToWebView({ type: "open_ulk_picker" });
    });
}

/**
 * Check if Claude CLI is available
 */
async function checkClaudeCLI() {
    try {
        const isAvailable = await claudeProcess.checkAvailability();
        if (!isAvailable) {
            showInstallationPrompt();
        }
    } catch (error) {
        console.error("Error checking Claude CLI:", error);
        showInstallationPrompt();
    }
}

/**
 * Show installation prompt for Claude CLI
 */
function showInstallationPrompt() {
    nova.workspace.showInformativeMessage(
        "Ulk requires Claude Code CLI. Install it with: npm install -g @anthropic-ai/claude-code"
    );
}
