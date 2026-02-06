/**
 * Ulk Commands Manager for Claude Code Nova
 * Interface pour lancer les commandes ulk depuis Nova
 * https://github.com/izo/Ulk
 *
 * Note: All HTML content is statically generated and escaped.
 * User input in search is sanitized before display.
 */

class UlkCommandsManager {
    constructor() {
        // Définition des commandes ulk organisées par catégorie
        this.commands = {
            "📝 Documentation": [
                { id: "spec-writer", name: "Spec Writer", desc: "Génère docs/spec.md complet", icon: "📄" },
                { id: "todo-generator", name: "Todo Generator", desc: "Crée docs/todo.md actionnable", icon: "📋" },
                { id: "sync-local", name: "Sync Local", desc: "Synchronise spec.md, CLAUDE.md, README", icon: "🔄" },
                { id: "context-generator", name: "Context Generator", desc: "Génère llm.txt pour LLM onboarding", icon: "🧠" },
                { id: "documentalist", name: "Documentalist", desc: "Organise le dossier /docs", icon: "📚" }
            ],
            "🔍 Audits": [
                { id: "code-auditor", name: "Code Auditor", desc: "Audit qualité et architecture", icon: "🔬" },
                { id: "code-simplifier", name: "Code Simplifier", desc: "Réduit la complexité du code", icon: "✂️" },
                { id: "a11y-auditor", name: "A11y Auditor", desc: "Audit accessibilité WCAG 2.1/2.2", icon: "♿" },
                { id: "perf-auditor", name: "Perf Auditor", desc: "Audit performance et Core Web Vitals", icon: "⚡" },
                { id: "frontend-qa", name: "Frontend QA", desc: "Audit UX/UI et Tailwind", icon: "🎨" },
                { id: "seo-auditor", name: "SEO Auditor", desc: "Audit SEO et GEO complet", icon: "🔎" }
            ],
            "🚀 Orchestrateurs": [
                { id: "godspeed", name: "Godspeed", desc: "Point d'entrée - analyse et suggère", icon: "⚡" },
                { id: "bruce", name: "Bruce", desc: "Point d'entrée ulk - PM orchestrateur", icon: "🐺" },
                { id: "audit-complet", name: "Audit Complet", desc: "Combine 5 agents (15-30 min)", icon: "🔍" },
                { id: "legacy-revival", name: "Legacy Revival", desc: "Modernise code legacy (30-60 min)", icon: "🧓" },
                { id: "pre-release", name: "Pre-Release", desc: "Checklist GO/NO-GO release", icon: "🚀" },
                { id: "blackemperor", name: "Black Emperor", desc: "Workflow complet de livraison", icon: "👑" }
            ],
            "🔧 Exécution": [
                { id: "task-runner", name: "Task Runner", desc: "Exécute les tâches du todo.md", icon: "▶️" },
                { id: "robocop", name: "Robocop", desc: "Détective et fixeur d'erreurs", icon: "🤖" },
                { id: "gandalf", name: "Gandalf", desc: "Context guardian - session discipline", icon: "🧙" }
            ],
            "🔗 Intégrations": [
                { id: "external-sync", name: "External Sync", desc: "Sync Notion/Linear", icon: "🔗" },
                { id: "notion-importer", name: "Notion Importer", desc: "Import pages Notion → local", icon: "📥" },
                { id: "brigitte", name: "Brigitte", desc: "Communication non-tech friendly", icon: "💬" }
            ],
            "🎨 Design": [
                { id: "figma-shadcn", name: "Figma → shadcn", desc: "Convertit Figma en shadcn/ui", icon: "🎨" },
                { id: "tw2shad", name: "TW → shadcn", desc: "Transforme Tailwind/HTML en Vue", icon: "🔄" },
                { id: "svg-analyzer", name: "SVG Analyzer", desc: "Analyse React/Next.js pour SVG", icon: "🖼️" },
                { id: "pencil-generator", name: "Pencil Generator", desc: "Génère fichiers .pen", icon: "✏️" }
            ],
            "📊 Analyseurs": [
                { id: "analyze:nuxt", name: "Analyze Nuxt", desc: "Analyse projet Nuxt 3/4", icon: "💚" },
                { id: "analyze:next", name: "Analyze Next", desc: "Analyse projet Next.js", icon: "⚫" },
                { id: "analyze:astro", name: "Analyze Astro", desc: "Analyse projet Astro", icon: "🚀" },
                { id: "analyze:swiftui", name: "Analyze SwiftUI", desc: "Analyse projet SwiftUI", icon: "🍎" },
                { id: "analyze:spip", name: "Analyze SPIP", desc: "Analyse projet SPIP", icon: "🐙" }
            ],
            "☁️ Déploiement": [
                { id: "deploy:vercel", name: "Deploy Vercel", desc: "Déploie sur Vercel", icon: "▲" },
                { id: "deploy:netlify", name: "Deploy Netlify", desc: "Déploie sur Netlify", icon: "🌐" },
                { id: "deploy:cloudflare", name: "Deploy Cloudflare", desc: "Déploie sur Cloudflare", icon: "☁️" },
                { id: "deploy:docker", name: "Deploy Docker", desc: "Crée et déploie containers", icon: "🐳" },
                { id: "deploy:aws", name: "Deploy AWS", desc: "Déploie sur AWS (S3/CloudFront)", icon: "📦" }
            ],
            "🧪 Tests": [
                { id: "test:unit", name: "Tests Unitaires", desc: "Configure Jest/Vitest", icon: "🧪" },
                { id: "test:e2e", name: "Tests E2E", desc: "Configure Playwright/Cypress", icon: "🎭" }
            ],
            "🖥️ VPS": [
                { id: "vps:orchestrateur", name: "VPS Orchestrator", desc: "Coordonne tous les agents VPS", icon: "🎯" },
                { id: "vps:audit", name: "VPS Audit", desc: "Analyse complète du serveur", icon: "🔍" },
                { id: "vps:securite", name: "VPS Sécurité", desc: "Durcit et sécurise le VPS", icon: "🔒" },
                { id: "vps:docker", name: "VPS Docker", desc: "Infrastructure conteneurisée", icon: "🐳" },
                { id: "vps:monitoring", name: "VPS Monitoring", desc: "Installe supervision", icon: "📊" },
                { id: "vps:backups", name: "VPS Backups", desc: "Configure sauvegardes", icon: "💾" }
            ]
        };

        this.selectedCommand = null;
        this.callbacks = new Set();
    }

    /**
     * Get all commands flat
     */
    getAllCommands() {
        const all = [];
        for (const [category, commands] of Object.entries(this.commands)) {
            for (const cmd of commands) {
                all.push({ ...cmd, category });
            }
        }
        return all;
    }

    /**
     * Search commands
     */
    searchCommands(query) {
        const q = query.toLowerCase();
        return this.getAllCommands().filter(cmd =>
            cmd.name.toLowerCase().includes(q) ||
            cmd.desc.toLowerCase().includes(q) ||
            cmd.id.toLowerCase().includes(q)
        );
    }

    /**
     * Get command by ID
     */
    getCommand(id) {
        return this.getAllCommands().find(cmd => cmd.id === id);
    }

    /**
     * Get the full ulk command string
     */
    getCommandString(id) {
        // Format: /ulk:agents:spec-writer or /ulk:analyze:nuxt
        if (id.includes(':')) {
            return `/ulk:${id}`;
        }
        return `/ulk:agents:${id}`;
    }

    /**
     * Register callback for command execution
     */
    onExecute(callback) {
        this.callbacks.add(callback);
        return () => this.callbacks.delete(callback);
    }

    /**
     * Execute a command
     */
    executeCommand(id) {
        const command = this.getCommand(id);
        if (!command) return false;

        const cmdString = this.getCommandString(id);

        // Notify callbacks
        for (const callback of this.callbacks) {
            try {
                callback({
                    id,
                    command,
                    cmdString
                });
            } catch (e) {
                console.error("Error in ulk command callback:", e);
            }
        }

        return true;
    }

    /**
     * Escape HTML - prevents XSS
     */
    escapeHtml(text) {
        return String(text)
            .replace(/&/g, '&amp;')
            .replace(/</g, '&lt;')
            .replace(/>/g, '&gt;')
            .replace(/"/g, '&quot;')
            .replace(/'/g, '&#39;');
    }

    /**
     * Generate HTML for command picker (static content, escaped)
     */
    generatePickerHTML() {
        let html = `
<div class="ulk-picker" role="dialog" aria-label="Ulk Commands">
    <div class="ulk-header">
        <div class="ulk-title">
            <span class="ulk-logo">⚡</span>
            <span>Ulk Commands</span>
        </div>
        <input type="search" id="ulk-search" placeholder="Search commands..." aria-label="Search commands">
    </div>
    <div class="ulk-categories" role="listbox">`;

        for (const [category, commands] of Object.entries(this.commands)) {
            html += `
        <div class="ulk-category">
            <div class="ulk-category-title">${this.escapeHtml(category)}</div>
            <div class="ulk-commands">`;

            for (const cmd of commands) {
                html += `
                <button class="ulk-command" data-cmd="${this.escapeHtml(cmd.id)}" role="option" aria-label="${this.escapeHtml(cmd.name)}: ${this.escapeHtml(cmd.desc)}">
                    <span class="ulk-icon">${cmd.icon}</span>
                    <div class="ulk-info">
                        <span class="ulk-name">${this.escapeHtml(cmd.name)}</span>
                        <span class="ulk-desc">${this.escapeHtml(cmd.desc)}</span>
                    </div>
                </button>`;
            }

            html += `
            </div>
        </div>`;
        }

        html += `
    </div>
    <div class="ulk-footer">
        <span class="ulk-hint">↑↓ Navigate • Enter Select • Esc Close</span>
        <a href="https://github.com/izo/Ulk" target="_blank" rel="noopener" class="ulk-link">Documentation</a>
    </div>
</div>`;

        return html;
    }

    /**
     * Generate CSS styles for the picker
     */
    generatePickerStyles() {
        return `
.ulk-picker {
    position: fixed;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    width: 90%;
    max-width: 500px;
    max-height: 80vh;
    background: var(--bg-color);
    border: 1px solid var(--border-color);
    border-radius: 12px;
    box-shadow: 0 20px 40px rgba(0,0,0,0.3);
    display: flex;
    flex-direction: column;
    z-index: 1000;
    animation: ulkSlideIn 0.2s ease-out;
}

@keyframes ulkSlideIn {
    from { opacity: 0; transform: translate(-50%, -48%); }
    to { opacity: 1; transform: translate(-50%, -50%); }
}

.ulk-overlay {
    position: fixed;
    inset: 0;
    background: rgba(0,0,0,0.5);
    z-index: 999;
}

.ulk-header {
    padding: 16px;
    border-bottom: 1px solid var(--border-color);
}

.ulk-title {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 16px;
    font-weight: 600;
    margin-bottom: 12px;
}

.ulk-logo { font-size: 20px; }

#ulk-search {
    width: 100%;
    padding: 10px 12px;
    background: var(--bg-secondary);
    border: 1px solid var(--border-color);
    border-radius: 6px;
    color: var(--text-color);
    font-size: 14px;
}

#ulk-search:focus {
    outline: none;
    border-color: var(--accent-color);
}

.ulk-categories {
    flex: 1;
    overflow-y: auto;
    padding: 8px;
}

.ulk-category { margin-bottom: 16px; }

.ulk-category-title {
    font-size: 12px;
    font-weight: 600;
    color: var(--text-secondary);
    padding: 4px 8px;
    margin-bottom: 4px;
}

.ulk-commands {
    display: flex;
    flex-direction: column;
    gap: 2px;
}

.ulk-command {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 10px 12px;
    background: transparent;
    border: none;
    border-radius: 6px;
    cursor: pointer;
    text-align: left;
    width: 100%;
    color: var(--text-color);
    transition: background 0.1s;
}

.ulk-command:hover, .ulk-command:focus {
    background: var(--bg-tertiary);
    outline: none;
}

.ulk-command.selected {
    background: var(--accent-color);
    color: white;
}

.ulk-command.selected .ulk-desc { color: rgba(255,255,255,0.8); }

.ulk-icon {
    font-size: 18px;
    width: 28px;
    text-align: center;
}

.ulk-info {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
}

.ulk-name {
    font-weight: 500;
    font-size: 13px;
}

.ulk-desc {
    font-size: 11px;
    color: var(--text-secondary);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
}

.ulk-footer {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 12px 16px;
    border-top: 1px solid var(--border-color);
    font-size: 11px;
    color: var(--text-secondary);
}

.ulk-link {
    color: var(--accent-color);
    text-decoration: none;
}

.ulk-link:hover { text-decoration: underline; }

.ulk-hidden { display: none !important; }
`;
    }

    /**
     * Generate client-side JavaScript for the picker
     */
    generatePickerScript() {
        return `
var ulkOverlay = null;
var ulkPicker = null;
var ulkSelectedIndex = -1;
var ulkVisibleCommands = [];

function openUlkPicker() {
    if (ulkOverlay) return;

    // Create overlay
    ulkOverlay = document.createElement('div');
    ulkOverlay.className = 'ulk-overlay';
    ulkOverlay.onclick = closeUlkPicker;
    document.body.appendChild(ulkOverlay);

    // Create picker using DOM methods (not innerHTML for the container)
    var pickerContainer = document.createElement('div');
    // The picker HTML is pre-escaped static content
    pickerContainer.innerHTML = window.ulkPickerHTML;
    ulkPicker = pickerContainer.firstElementChild;
    document.body.appendChild(ulkPicker);

    // Focus search
    var searchInput = document.getElementById('ulk-search');
    searchInput.focus();

    // Setup events
    searchInput.addEventListener('input', handleUlkSearch);
    searchInput.addEventListener('keydown', handleUlkKeydown);

    // Setup command clicks using delegation
    ulkPicker.addEventListener('click', function(e) {
        var btn = e.target.closest('.ulk-command');
        if (btn) {
            var cmdId = btn.getAttribute('data-cmd');
            selectUlkCommand(cmdId);
        }
    });

    updateUlkVisibleCommands();
}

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

function handleUlkSearch(e) {
    var query = e.target.value.toLowerCase();
    var commands = ulkPicker.querySelectorAll('.ulk-command');
    var categories = ulkPicker.querySelectorAll('.ulk-category');

    commands.forEach(function(cmd) {
        var name = cmd.querySelector('.ulk-name').textContent.toLowerCase();
        var desc = cmd.querySelector('.ulk-desc').textContent.toLowerCase();
        var id = cmd.getAttribute('data-cmd').toLowerCase();
        var match = name.includes(query) || desc.includes(query) || id.includes(query);
        cmd.classList.toggle('ulk-hidden', !match);
    });

    // Hide empty categories
    categories.forEach(function(cat) {
        var visibleCmds = cat.querySelectorAll('.ulk-command:not(.ulk-hidden)');
        cat.classList.toggle('ulk-hidden', visibleCmds.length === 0);
    });

    updateUlkVisibleCommands();
    ulkSelectedIndex = -1;
}

function updateUlkVisibleCommands() {
    ulkVisibleCommands = Array.from(ulkPicker.querySelectorAll('.ulk-command:not(.ulk-hidden)'));
}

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
        var cmd = ulkVisibleCommands[ulkSelectedIndex];
        if (cmd) {
            selectUlkCommand(cmd.getAttribute('data-cmd'));
        }
    }
}

function updateUlkSelection() {
    ulkVisibleCommands.forEach(function(cmd, i) {
        cmd.classList.toggle('selected', i === ulkSelectedIndex);
        if (i === ulkSelectedIndex) {
            cmd.scrollIntoView({ block: 'nearest' });
        }
    });
}

function selectUlkCommand(cmdId) {
    closeUlkPicker();
    window.nova.postMessage({ type: 'ulk_command', command: cmdId });
}

// Keyboard shortcut to open picker: Cmd+U
document.addEventListener('keydown', function(e) {
    if ((e.metaKey || e.ctrlKey) && e.key === 'u') {
        e.preventDefault();
        openUlkPicker();
    }
});
`;
    }
}

// Export for Nova
if (typeof module !== "undefined") {
    module.exports = UlkCommandsManager;
}
