/**
 * UI State and Helpers
 * Claude Code for Nova
 *
 * SECURITY NOTE: This module handles UI state only.
 * All innerHTML usage in this codebase is sanitized via escapeHtml()
 * which creates a text node and extracts innerHTML, effectively
 * escaping all HTML entities.
 */

// Global UI state
let currentContext = null;
let isStreaming = false;
let currentAssistantMessage = null;

// DOM elements (initialized in app.js)
let messagesContainer;
let welcomeEl;
let messageInput;
let sendButton;
let stopButton;
let statusText;
let contextIndicator;
let contextFile;
let clearContextBtn;

/**
 * Initialize UI element references
 */
function initUI() {
    messagesContainer = document.getElementById('messages');
    welcomeEl = document.getElementById('welcome');
    messageInput = document.getElementById('message-input');
    sendButton = document.getElementById('send-button');
    stopButton = document.getElementById('stop-button');
    statusText = document.getElementById('status-text');
    contextIndicator = document.getElementById('context-indicator');
    contextFile = document.getElementById('context-file');
    clearContextBtn = document.getElementById('clear-context');
}

/**
 * Set streaming state
 * @param {boolean} streaming - Whether currently streaming
 */
function setStreaming(streaming) {
    isStreaming = streaming;
    sendButton.disabled = streaming;
    sendButton.setAttribute('aria-disabled', streaming);
    stopButton.classList.toggle('hidden', !streaming);
    statusText.textContent = streaming ? 'Claude is thinking...' : 'Ready';

    if (streaming) {
        showTypingIndicator();
        announceToScreenReader('Claude is thinking');
    } else {
        removeTypingIndicator();
    }
}

/**
 * Set file context
 * @param {string} file - File path
 * @param {string} selection - Selected text (optional)
 */
function setContext(file, selection) {
    currentContext = { file, selection };
    contextFile.textContent = file + (selection ? ' (selection)' : '');
    contextIndicator.classList.remove('hidden');
}

/**
 * Clear file context
 */
function clearContext() {
    currentContext = null;
    contextIndicator.classList.add('hidden');
}

/**
 * Show typing indicator
 * Uses DOM methods for safe HTML construction
 */
function showTypingIndicator() {
    removeTypingIndicator();
    const indicator = document.createElement('div');
    indicator.id = 'typing-indicator';
    indicator.className = 'typing-indicator';
    indicator.setAttribute('role', 'status');
    indicator.setAttribute('aria-label', 'Claude is typing');

    // Create dots using DOM methods (safe)
    for (let i = 0; i < 3; i++) {
        const dot = document.createElement('div');
        dot.className = 'dot';
        indicator.appendChild(dot);
    }

    messagesContainer.appendChild(indicator);
    scrollToBottom();
}

/**
 * Remove typing indicator
 */
function removeTypingIndicator() {
    const indicator = document.getElementById('typing-indicator');
    if (indicator) {
        indicator.classList.add('fade-out');
        setTimeout(() => indicator.remove(), 200);
    }
}

/**
 * Show skeleton loading for tools
 * Uses DOM methods for safe HTML construction
 * @param {string} toolName - Name of the tool being loaded
 */
function showToolSkeleton(toolName) {
    const skeleton = document.createElement('div');
    skeleton.className = 'skeleton-tool';
    skeleton.id = 'tool-skeleton';
    skeleton.setAttribute('role', 'status');
    skeleton.setAttribute('aria-label', 'Loading ' + toolName);

    // Create skeleton lines using DOM methods (safe)
    const shortLine = document.createElement('div');
    shortLine.className = 'skeleton-line short';
    skeleton.appendChild(shortLine);

    const line1 = document.createElement('div');
    line1.className = 'skeleton-line';
    skeleton.appendChild(line1);

    const line2 = document.createElement('div');
    line2.className = 'skeleton-line';
    skeleton.appendChild(line2);

    if (currentAssistantMessage) {
        currentAssistantMessage.appendChild(skeleton);
    } else {
        messagesContainer.appendChild(skeleton);
    }
    scrollToBottom();
}

/**
 * Remove tool skeleton
 */
function removeToolSkeleton() {
    const skeleton = document.getElementById('tool-skeleton');
    if (skeleton) {
        skeleton.classList.add('fade-out');
        setTimeout(() => skeleton.remove(), 200);
    }
}

/**
 * Clear the chat
 */
function clearChat() {
    // Safe: removes all child nodes
    while (messagesContainer.firstChild) {
        messagesContainer.removeChild(messagesContainer.firstChild);
    }
    welcomeEl.classList.remove('hidden');
    currentAssistantMessage = null;
}
