/**
 * Keyboard Event Handling
 * Claude Code for Nova
 */

/**
 * Initialize keyboard event handlers
 */
function initKeyboardHandlers() {
    // Auto-resize textarea on input
    messageInput.addEventListener('input', function() {
        this.style.height = 'auto';
        this.style.height = Math.min(this.scrollHeight, 120) + 'px';
    });

    // Handle Enter key to send message
    messageInput.addEventListener('keydown', function(e) {
        if (e.key === 'Enter' && !e.shiftKey) {
            e.preventDefault();
            sendMessage();
        }
        // Escape to stop generation
        if (e.key === 'Escape' && isStreaming) {
            e.preventDefault();
            window.nova.postMessage({ type: 'stop' });
        }
    });

    // Global keyboard navigation
    document.addEventListener('keydown', function(e) {
        // Cmd/Ctrl + K for new chat
        if ((e.metaKey || e.ctrlKey) && e.key === 'k') {
            e.preventDefault();
            window.nova.postMessage({ type: 'new_chat' });
            messageInput.focus();
        }

        // Focus input with / key (when not already focused)
        if (e.key === '/' && document.activeElement !== messageInput) {
            e.preventDefault();
            messageInput.focus();
        }

        // Cmd/Ctrl + U for Ulk Commands
        if ((e.metaKey || e.ctrlKey) && e.key === 'u') {
            e.preventDefault();
            openUlkPicker();
        }
    });
}

/**
 * Send a message
 */
function sendMessage() {
    const text = messageInput.value.trim();
    if (!text || isStreaming) return;

    // Hide welcome
    welcomeEl.classList.add('hidden');

    // Add user message
    addMessage('user', text);

    // Send to extension
    window.nova.postMessage({
        type: 'message',
        text: text,
        context: currentContext
    });

    // Clear input
    messageInput.value = '';
    messageInput.style.height = 'auto';

    // Update state
    setStreaming(true);
}

/**
 * Initialize button click handlers
 */
function initButtonHandlers() {
    // Send button click
    sendButton.addEventListener('click', sendMessage);

    // Stop button click
    stopButton.addEventListener('click', function() {
        window.nova.postMessage({ type: 'stop' });
    });

    // Ulk button click
    document.getElementById('ulk-button').addEventListener('click', function() {
        openUlkPicker();
    });

    // Clear context
    clearContextBtn.addEventListener('click', function() {
        clearContext();
    });
}
