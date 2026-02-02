/**
 * Message Handling
 * Claude Code for Nova
 *
 * SECURITY NOTE: All dynamic content is sanitized via escapeHtml()
 * before being inserted. The formatContent() function uses escapeHtml()
 * as its first step, ensuring all user/assistant content is escaped.
 */

/**
 * Add a message to the chat
 * @param {string} role - Message role (user, assistant, system)
 * @param {string} content - Message content
 * @param {object} options - Additional options
 * @returns {HTMLElement} The created message element
 */
function addMessage(role, content, options = {}) {
    const messageEl = document.createElement('div');
    messageEl.className = 'message ' + role;
    messageEl.setAttribute('role', 'article');
    messageEl.setAttribute('aria-label', role === 'user' ? 'Your message' : 'Claude response');

    if (options.isError) {
        messageEl.className += ' error';
        messageEl.setAttribute('role', 'alert');
        messageEl.setAttribute('aria-label', 'Error message');
    }

    const contentEl = document.createElement('div');
    contentEl.className = 'message-content';
    // Safe: textContent does not parse HTML
    contentEl.textContent = content;

    messageEl.appendChild(contentEl);
    messagesContainer.appendChild(messageEl);

    // Hide welcome screen
    welcomeEl.classList.add('hidden');

    scrollToBottom();

    // Announce to screen readers
    announceToScreenReader(role === 'user' ? 'Message sent' : content.substring(0, 100));

    return messageEl;
}

/**
 * Add a system message
 * @param {string} content - Message content
 */
function addSystemMessage(content) {
    const msgEl = document.createElement('div');
    msgEl.className = 'message system';
    msgEl.setAttribute('role', 'status');
    // Safe: textContent does not parse HTML
    msgEl.textContent = content;
    messagesContainer.appendChild(msgEl);
    welcomeEl.classList.add('hidden');
    scrollToBottom();
}

/**
 * Start streaming assistant response
 */
function startStreamingResponse() {
    removeTypingIndicator();
    currentAssistantMessage = document.createElement('div');
    currentAssistantMessage.className = 'message assistant';
    currentAssistantMessage.setAttribute('role', 'article');
    currentAssistantMessage.setAttribute('aria-label', 'Claude response');

    const contentEl = document.createElement('div');
    contentEl.className = 'message-content';

    const cursor = document.createElement('span');
    cursor.className = 'streaming-cursor';
    cursor.setAttribute('aria-hidden', 'true');

    contentEl.appendChild(cursor);
    currentAssistantMessage.appendChild(contentEl);
    messagesContainer.appendChild(currentAssistantMessage);

    // Hide welcome screen
    welcomeEl.classList.add('hidden');

    scrollToBottom();
}

/**
 * Append text to streaming response
 * @param {string} text - Text to append
 */
function appendToResponse(text) {
    if (!currentAssistantMessage) {
        startStreamingResponse();
    }

    const contentEl = currentAssistantMessage.querySelector('.message-content');
    const cursor = contentEl.querySelector('.streaming-cursor');

    // Safe: createTextNode does not parse HTML
    if (cursor) {
        contentEl.insertBefore(document.createTextNode(text), cursor);
    } else {
        contentEl.appendChild(document.createTextNode(text));
    }

    scrollToBottom();
}

/**
 * End streaming response and format content
 * SECURITY: formatContent() escapes all HTML via escapeHtml() first
 */
function endStreamingResponse() {
    if (currentAssistantMessage) {
        const contentEl = currentAssistantMessage.querySelector('.message-content');
        const cursor = contentEl.querySelector('.streaming-cursor');
        if (cursor) {
            cursor.remove();
        }

        // Format the final content with markdown and copy buttons
        // SECURITY: formatContent() uses escapeHtml() as first step
        // This is trusted internal HTML generation, not user input
        const rawText = contentEl.textContent;
        const safeHtml = formatContent(rawText);
        contentEl.innerHTML = safeHtml; // Sanitized via escapeHtml in formatContent

        currentAssistantMessage = null;
    }
    setStreaming(false);
}

/**
 * Add tool use indicator
 * @param {string} toolName - Name of the tool
 * @param {object} input - Tool input
 */
function addToolUse(toolName, input) {
    // First show skeleton
    showToolSkeleton(toolName);

    // Then replace with actual tool after short delay
    setTimeout(() => {
        removeToolSkeleton();

        const toolEl = document.createElement('div');
        toolEl.className = 'tool-use';
        toolEl.setAttribute('role', 'status');
        toolEl.setAttribute('aria-label', 'Using tool: ' + toolName);

        const toolSpan = document.createElement('span');
        toolSpan.className = 'tool-name';
        // Safe: textContent does not parse HTML
        toolSpan.textContent = toolName;
        toolEl.appendChild(toolSpan);

        if (currentAssistantMessage) {
            currentAssistantMessage.appendChild(toolEl);
        } else {
            messagesContainer.appendChild(toolEl);
        }

        scrollToBottom();
        announceToScreenReader('Claude is using ' + toolName);
    }, 300);
}

/**
 * Add thinking indicator
 * @param {string} content - Thinking content
 */
function addThinking(content) {
    const thinkingEl = document.createElement('div');
    thinkingEl.className = 'thinking';

    const labelEl = document.createElement('div');
    labelEl.className = 'thinking-label';
    labelEl.textContent = 'Thinking';
    thinkingEl.appendChild(labelEl);

    // Safe: createTextNode does not parse HTML
    thinkingEl.appendChild(document.createTextNode(content));

    if (currentAssistantMessage) {
        currentAssistantMessage.appendChild(thinkingEl);
    } else {
        messagesContainer.appendChild(thinkingEl);
    }

    scrollToBottom();
}

/**
 * Load history messages
 * SECURITY: formatContent() escapes all HTML via escapeHtml() first
 * @param {Array} messages - Array of message objects
 */
function loadHistory(messages) {
    // Clear messages safely
    while (messagesContainer.firstChild) {
        messagesContainer.removeChild(messagesContainer.firstChild);
    }
    welcomeEl.classList.add('hidden');

    for (let i = 0; i < messages.length; i++) {
        const msg = messages[i];
        const messageEl = document.createElement('div');
        messageEl.className = 'message ' + msg.role;

        const contentEl = document.createElement('div');
        contentEl.className = 'message-content';

        // Format content with markdown and copy buttons
        // SECURITY: formatContent() uses escapeHtml() as first step
        const safeHtml = formatContent(msg.content);
        contentEl.innerHTML = safeHtml; // Sanitized via escapeHtml in formatContent

        messageEl.appendChild(contentEl);
        messagesContainer.appendChild(messageEl);
    }

    scrollToBottom();
}

/**
 * Show command is running
 * @param {string} command - The command being executed
 */
function showCommandRunning(command) {
    const outputEl = document.createElement('div');
    outputEl.className = 'command-output running';
    outputEl.id = 'cmd-output-' + Date.now();
    // Safe: textContent does not parse HTML
    outputEl.textContent = '$ ' + command + '\n(running...)';
    messagesContainer.appendChild(outputEl);
    scrollToBottom();
}

/**
 * Show command result
 * @param {object} result - Command result object
 */
function showCommandResult(result) {
    // Reset all run buttons
    document.querySelectorAll('.run-button.running').forEach(btn => {
        btn.classList.remove('running');
        btn.querySelector('span').textContent = 'Run';
    });

    // Find or create output element
    let outputEl = document.querySelector('.command-output.running');
    if (!outputEl) {
        outputEl = document.createElement('div');
        outputEl.className = 'command-output';
        messagesContainer.appendChild(outputEl);
    }

    outputEl.classList.remove('running');
    outputEl.classList.add(result.success ? 'success' : 'error');
    // Safe: textContent does not parse HTML
    outputEl.textContent = '$ ' + result.command + '\n' + result.output;

    if (result.blocked) {
        // Create "Run Anyway" button using DOM methods
        const br = document.createElement('br');
        outputEl.appendChild(br);

        const btn = document.createElement('button');
        btn.className = 'code-action-btn run-button blocked';
        btn.onclick = () => runForceUnsafe(result.command);

        const span = document.createElement('span');
        span.textContent = 'Run Anyway';
        btn.appendChild(span);

        outputEl.appendChild(btn);
    }

    scrollToBottom();
    announceToScreenReader(result.success ? 'Command completed' : 'Command failed');
}

/**
 * Run a blocked command with force
 * @param {string} command - Command to run
 */
function runForceUnsafe(command) {
    window.nova.postMessage({ type: 'run_command', command: command, forceUnsafe: true });
}
