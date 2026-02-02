/**
 * Ulk Commands Picker
 * Claude Code for Nova
 *
 * SECURITY NOTE: The ulkPickerHTML is pre-generated static content
 * that comes from the extension's trusted ulk-commands.js module.
 * It does not contain any user-generated content.
 */

// Ulk picker state
let ulkOverlay = null;
let ulkPicker = null;
let ulkSelectedIndex = -1;
let ulkVisibleCommands = [];

/**
 * Open the Ulk commands picker
 * SECURITY: ulkPickerHTML is trusted static content from the extension
 */
function openUlkPicker() {
    if (ulkOverlay) return;

    // Create overlay
    ulkOverlay = document.createElement('div');
    ulkOverlay.className = 'ulk-overlay';
    ulkOverlay.onclick = closeUlkPicker;
    document.body.appendChild(ulkOverlay);

    // Create picker - ulkPickerHTML is pre-generated static content
    // from the extension's trusted ulk-commands.js module
    const pickerContainer = document.createElement('div');
    pickerContainer.innerHTML = window.ulkPickerHTML; // Trusted static HTML
    ulkPicker = pickerContainer.firstElementChild;
    document.body.appendChild(ulkPicker);

    // Focus search input
    const searchInput = document.getElementById('ulk-search');
    searchInput.focus();

    // Add event listeners
    searchInput.addEventListener('input', handleUlkSearch);
    searchInput.addEventListener('keydown', handleUlkKeydown);

    ulkPicker.addEventListener('click', function(e) {
        const btn = e.target.closest('.ulk-command');
        if (btn) {
            selectUlkCommand(btn.getAttribute('data-cmd'));
        }
    });

    updateUlkVisibleCommands();
}

/**
 * Close the Ulk commands picker
 */
function closeUlkPicker() {
    if (ulkOverlay) {
        ulkOverlay.remove();
        ulkOverlay = null;
    }
    if (ulkPicker) {
        ulkPicker.remove();
        ulkPicker = null;
    }
    ulkSelectedIndex = -1;
}

/**
 * Handle search input
 * @param {Event} e - Input event
 */
function handleUlkSearch(e) {
    const query = e.target.value.toLowerCase();

    ulkPicker.querySelectorAll('.ulk-command').forEach(cmd => {
        const name = cmd.querySelector('.ulk-name').textContent.toLowerCase();
        const desc = cmd.querySelector('.ulk-desc').textContent.toLowerCase();
        const id = cmd.getAttribute('data-cmd').toLowerCase();
        cmd.classList.toggle('ulk-hidden', !(name.includes(query) || desc.includes(query) || id.includes(query)));
    });

    ulkPicker.querySelectorAll('.ulk-category').forEach(cat => {
        cat.classList.toggle('ulk-hidden', cat.querySelectorAll('.ulk-command:not(.ulk-hidden)').length === 0);
    });

    updateUlkVisibleCommands();
    ulkSelectedIndex = -1;
}

/**
 * Update visible commands list
 */
function updateUlkVisibleCommands() {
    ulkVisibleCommands = Array.from(ulkPicker.querySelectorAll('.ulk-command:not(.ulk-hidden)'));
}

/**
 * Handle keyboard navigation in picker
 * @param {KeyboardEvent} e - Keyboard event
 */
function handleUlkKeydown(e) {
    if (e.key === 'Escape') {
        e.preventDefault();
        closeUlkPicker();
        return;
    }

    if (e.key === 'ArrowDown') {
        e.preventDefault();
        ulkSelectedIndex = Math.min(ulkSelectedIndex + 1, ulkVisibleCommands.length - 1);
        updateUlkSelection();
    }

    if (e.key === 'ArrowUp') {
        e.preventDefault();
        ulkSelectedIndex = Math.max(ulkSelectedIndex - 1, 0);
        updateUlkSelection();
    }

    if (e.key === 'Enter' && ulkSelectedIndex >= 0) {
        e.preventDefault();
        const cmd = ulkVisibleCommands[ulkSelectedIndex];
        if (cmd) {
            selectUlkCommand(cmd.getAttribute('data-cmd'));
        }
    }
}

/**
 * Update selection highlight
 */
function updateUlkSelection() {
    ulkVisibleCommands.forEach((cmd, i) => {
        cmd.classList.toggle('selected', i === ulkSelectedIndex);
        if (i === ulkSelectedIndex) {
            cmd.scrollIntoView({ block: 'nearest' });
        }
    });
}

/**
 * Select a command
 * @param {string} cmdId - Command identifier
 */
function selectUlkCommand(cmdId) {
    closeUlkPicker();
    window.nova.postMessage({ type: 'ulk_command', command: cmdId });
}
