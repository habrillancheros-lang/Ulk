/**
 * Code Block Handling
 * Claude Code for Nova
 *
 * SECURITY NOTE: All dynamic content is sanitized via escapeHtml()
 * before being inserted into the DOM. The formatContent() function
 * uses escapeHtml() as its first step, ensuring all content is escaped.
 */

/**
 * Format content with markdown-like styling and copy buttons
 * SECURITY: Uses escapeHtml() as first step to sanitize all input
 * @param {string} content - Raw content to format
 * @returns {string} Formatted HTML (sanitized)
 */
function formatContent(content) {
    if (!content) return '';

    // SECURITY: First step - escape all HTML entities
    let html = escapeHtml(content);

    // Code blocks with copy button and syntax highlighting
    let codeBlockId = 0;
    html = html.replace(/```(\w*)\n([\s\S]*?)```/g, (match, lang, code) => {
        const id = 'cb-' + Date.now() + '-' + (codeBlockId++);
        const langLabel = lang || 'code';
        // Unescape HTML entities that were escaped, then re-escape for code display
        const rawCode = code.trim().replace(/&lt;/g, '<').replace(/&gt;/g, '>').replace(/&amp;/g, '&');
        const highlighted = highlightCode(rawCode, lang);
        const isShell = ['bash', 'sh', 'shell', 'zsh', 'terminal'].indexOf((lang || '').toLowerCase()) >= 0;

        let actions = '<button class="code-action-btn copy-button" data-copy-target="' + id + '">' +
            '<svg width="14" height="14" viewBox="0 0 14 14" fill="none" stroke="currentColor" stroke-width="1.5">' +
            '<rect x="4" y="4" width="8" height="8" rx="1"/><path d="M2 10V2h8"/></svg>' +
            '<span>Copy</span></button>';

        // Add Run button for shell commands
        if (isShell) {
            actions += '<button class="code-action-btn run-button" data-run-target="' + id + '" aria-label="Run command">' +
                '<svg width="14" height="14" viewBox="0 0 14 14" fill="none" stroke="currentColor" stroke-width="1.5">' +
                '<polygon points="4,2 12,7 4,12" fill="currentColor"/></svg>' +
                '<span>Run</span></button>';
        } else {
            // Apply and Insert only for non-shell code
            actions += '<button class="code-action-btn apply-button" data-code-target="' + id + '">' +
                '<svg width="14" height="14" viewBox="0 0 14 14" fill="none" stroke="currentColor" stroke-width="1.5">' +
                '<path d="M2 7h10M9 4l3 3-3 3"/></svg>' +
                '<span>Apply</span></button>' +
                '<button class="code-action-btn insert-button" data-code-target="' + id + '">' +
                '<svg width="14" height="14" viewBox="0 0 14 14" fill="none" stroke="currentColor" stroke-width="1.5">' +
                '<path d="M7 2v10M4 9l3 3 3-3"/></svg>' +
                '<span>Insert</span></button>';
        }

        // Lang is sanitized via escapeHtml which was applied to entire content
        return '<div class="code-block-wrapper">' +
            '<div class="code-block-header">' +
            '<span class="code-block-lang">' + escapeHtml(langLabel) + '</span>' +
            '<div class="code-block-actions">' + actions + '</div></div>' +
            '<pre><code id="' + id + '" class="language-' + escapeHtml(lang) + '">' + highlighted + '</code></pre>' +
            '</div>';
    });

    // Inline code
    html = html.replace(/`([^`]+)`/g, '<code>$1</code>');

    // Bold
    html = html.replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>');

    // Italic
    html = html.replace(/\*([^*]+)\*/g, '<em>$1</em>');

    // Line breaks
    html = html.replace(/\n/g, '<br>');

    return html;
}

/**
 * Handle copy button click
 * @param {Event} event - Click event
 */
function handleCopyClick(event) {
    const button = event.target.closest('.copy-button');
    if (!button) return;

    const targetId = button.getAttribute('data-copy-target');
    const codeElement = document.getElementById(targetId);
    if (!codeElement) return;

    const code = codeElement.textContent;

    navigator.clipboard.writeText(code).then(() => {
        showCopyFeedback(button, true);
    }).catch(() => {
        // Fallback
        const textarea = document.createElement('textarea');
        textarea.value = code;
        textarea.style.cssText = 'position:fixed;opacity:0';
        document.body.appendChild(textarea);
        textarea.select();
        try {
            document.execCommand('copy');
            showCopyFeedback(button, true);
        } catch (e) {
            showCopyFeedback(button, false);
        }
        document.body.removeChild(textarea);
    });
}

/**
 * Show copy feedback on button
 * @param {HTMLElement} button - Button element
 * @param {boolean} success - Whether copy succeeded
 */
function showCopyFeedback(button, success) {
    const span = button.querySelector('span');
    const originalText = span.textContent;
    span.textContent = success ? 'Copied!' : 'Failed';
    button.classList.add(success ? 'copied' : 'failed');

    setTimeout(() => {
        span.textContent = originalText;
        button.classList.remove('copied', 'failed');
    }, 2000);
}

/**
 * Handle Apply button click
 * @param {Event} event - Click event
 */
function handleApplyClick(event) {
    const button = event.target.closest('.apply-button');
    if (!button) return;

    const targetId = button.getAttribute('data-code-target');
    const codeElement = document.getElementById(targetId);
    if (!codeElement) return;

    const code = codeElement.textContent;
    window.nova.postMessage({ type: 'apply_code', code: code });
    showActionFeedback(button, 'Applied!');
}

/**
 * Handle Insert button click
 * @param {Event} event - Click event
 */
function handleInsertClick(event) {
    const button = event.target.closest('.insert-button');
    if (!button) return;

    const targetId = button.getAttribute('data-code-target');
    const codeElement = document.getElementById(targetId);
    if (!codeElement) return;

    const code = codeElement.textContent;
    window.nova.postMessage({ type: 'insert_code', code: code });
    showActionFeedback(button, 'Inserted!');
}

/**
 * Show feedback on action buttons
 * @param {HTMLElement} button - Button element
 * @param {string} message - Feedback message
 */
function showActionFeedback(button, message) {
    const span = button.querySelector('span');
    const originalText = span.textContent;
    span.textContent = message;
    button.classList.add('success');

    setTimeout(() => {
        span.textContent = originalText;
        button.classList.remove('success');
    }, 2000);
}

/**
 * Handle Run button click
 * @param {Event} event - Click event
 */
function handleRunClick(event) {
    const button = event.target.closest('.run-button');
    if (!button) return;

    const targetId = button.getAttribute('data-run-target');
    const codeElement = document.getElementById(targetId);
    if (!codeElement) return;

    const command = codeElement.textContent.trim();
    // For multi-line commands, take only the first line or join with &&
    const lines = command.split('\n').filter(l => l.trim() && !l.trim().startsWith('#'));
    const cmdToRun = lines.length > 1 ? lines.join(' && ') : lines[0];

    button.classList.add('running');
    button.querySelector('span').textContent = 'Running...';

    window.nova.postMessage({ type: 'run_command', command: cmdToRun });
}

/**
 * Initialize code block click handlers
 */
function initCodeBlockHandlers() {
    document.addEventListener('click', handleCopyClick);
    document.addEventListener('click', handleApplyClick);
    document.addEventListener('click', handleInsertClick);
    document.addEventListener('click', handleRunClick);
}
