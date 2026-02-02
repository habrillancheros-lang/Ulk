/**
 * Main Application Entry Point
 * Claude Code for Nova
 */

// Nova bridge interface
window.nova = {
    onMessage: function(handler) {
        window.novaMessageHandler = handler;
    },
    postMessage: function(message) {
        // This will be overridden by Nova's WebView
        if (window.webkit && window.webkit.messageHandlers && window.webkit.messageHandlers.nova) {
            window.webkit.messageHandlers.nova.postMessage(message);
        }
    }
};

// Message handler for extension messages
window.novaMessageHandler = function(message) {
    switch (message.type) {
        case 'text_delta':
            appendToResponse(message.content);
            break;

        case 'content_stop':
            endStreamingResponse();
            break;

        case 'tool_use':
            addToolUse(message.tool, message.input);
            break;

        case 'thinking':
            addThinking(message.content);
            break;

        case 'error':
            endStreamingResponse();
            addMessage('system', message.content, { isError: true });
            break;

        case 'clear':
            clearChat();
            break;

        case 'context':
            setContext(message.file, message.selection);
            break;

        case 'status':
            statusText.textContent = message.text;
            break;

        case 'history':
            loadHistory(message.messages);
            break;

        case 'command_start':
            showCommandRunning(message.command);
            break;

        case 'command_result':
            showCommandResult(message);
            break;

        case 'system':
            addSystemMessage(message.content);
            break;

        case 'open_ulk_picker':
            openUlkPicker();
            break;

        case 'project_context':
            updateProjectContext(message);
            break;
    }
};

/**
 * Update project context indicator
 * @param {object} context - Project context info
 */
function updateProjectContext(context) {
    if (context.hasClaudeMd) {
        // Could add a visual indicator that CLAUDE.md is active
        console.log('CLAUDE.md detected:', context.claudeMdLines, 'lines');
    }
}

/**
 * Initialize the application
 */
function initApp() {
    // Initialize UI element references
    initUI();

    // Initialize event handlers
    initKeyboardHandlers();
    initButtonHandlers();
    initCodeBlockHandlers();

    // Focus the input
    messageInput.focus();

    console.log('Claude Code UI initialized');
}

// Initialize when DOM is ready
if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', initApp);
} else {
    initApp();
}
