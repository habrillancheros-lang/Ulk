/**
 * Utility Functions
 * Claude Code for Nova
 */

/**
 * Escape HTML to prevent XSS
 * @param {string} text - Raw text to escape
 * @returns {string} Escaped HTML-safe text
 */
function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

/**
 * Scroll the messages container to the bottom
 */
function scrollToBottom() {
    const container = document.getElementById('messages-container');
    if (container) {
        container.scrollTop = container.scrollHeight;
    }
}

/**
 * Announce a message to screen readers
 * @param {string} message - Message to announce
 */
function announceToScreenReader(message) {
    let announcer = document.getElementById('sr-announcer');
    if (!announcer) {
        announcer = document.createElement('div');
        announcer.id = 'sr-announcer';
        announcer.className = 'sr-only';
        announcer.setAttribute('role', 'status');
        announcer.setAttribute('aria-live', 'polite');
        announcer.setAttribute('aria-atomic', 'true');
        document.body.appendChild(announcer);
    }
    announcer.textContent = message;
}

/**
 * Simple syntax highlighter
 * @param {string} code - Code to highlight
 * @param {string} lang - Language identifier
 * @returns {string} HTML with syntax highlighting
 */
function highlightCode(code, lang) {
    if (!lang) return escapeHtml(code);

    const escaped = escapeHtml(code);
    const l = lang.toLowerCase();

    const keywords = {
        js: /\b(const|let|var|function|return|if|else|for|while|class|import|export|async|await|try|catch|new|this)\b/g,
        javascript: /\b(const|let|var|function|return|if|else|for|while|class|import|export|async|await|try|catch|new|this)\b/g,
        ts: /\b(const|let|var|function|return|if|else|for|while|class|import|export|async|await|try|catch|new|this|interface|type)\b/g,
        typescript: /\b(const|let|var|function|return|if|else|for|while|class|import|export|async|await|try|catch|new|this|interface|type)\b/g,
        python: /\b(def|class|if|elif|else|for|while|return|import|from|try|except|with|lambda|async|await|True|False|None)\b/g,
        py: /\b(def|class|if|elif|else|for|while|return|import|from|try|except|with|lambda|async|await|True|False|None)\b/g,
        swift: /\b(func|let|var|class|struct|if|else|guard|for|while|return|import|self|async|await)\b/g,
        bash: /\b(if|then|else|fi|for|while|do|done|echo|export|cd|ls|rm|mkdir|grep)\b/g,
        sh: /\b(if|then|else|fi|for|while|do|done|echo|export|cd|ls|rm|mkdir|grep)\b/g
    };

    let html = escaped;

    // Strings
    html = html.replace(/("(?:[^"\\]|\\.)*"|'(?:[^'\\]|\\.)*')/g, '<span class="hl-string">$1</span>');

    // Comments
    html = html.replace(/(\/\/[^\n]*|#[^\n]*)/g, '<span class="hl-comment">$1</span>');

    // Keywords
    if (keywords[l]) {
        html = html.replace(keywords[l], '<span class="hl-keyword">$1</span>');
    }

    // Numbers
    html = html.replace(/\b(\d+(?:\.\d+)?)\b/g, '<span class="hl-number">$1</span>');

    // Booleans
    html = html.replace(/\b(true|false|null|undefined|None)\b/g, '<span class="hl-boolean">$1</span>');

    return html;
}
