# Claude Code pour Nova - Spécification Technique

## Vue d'ensemble

**Nom**: Claude Code for Nova
**Version**: 1.0.0
**Identifiant**: `com.anthropic.claudecode`
**Type**: Extension Nova (macOS)
**Licence**: MIT

### Description

Extension qui intègre l'assistant IA Claude directement dans l'éditeur Nova. Elle permet aux développeurs d'interagir avec Claude via une interface de chat dans la sidebar, tout en bénéficiant du contexte de leur code source.

### Objectifs

1. **Intégration native** - Offrir une expérience fluide et cohérente avec l'écosystème Nova
2. **Contexte intelligent** - Permettre à Claude d'accéder au code sélectionné et aux fichiers ouverts
3. **Actions rapides** - Fournir des raccourcis pour les tâches courantes (Explain, Fix, Refactor)
4. **Streaming temps réel** - Afficher les réponses de Claude au fur et à mesure

---

## Architecture

### Structure des fichiers

```
ClaudeCode.novaextension/
├── extension.json           # Manifest de l'extension
├── Scripts/
│   ├── main.js             # Point d'entrée, activation/désactivation
│   ├── claude-process.js   # Gestionnaire de communication avec Claude CLI
│   ├── sidebar.js          # Contrôleur de la sidebar et WebView
│   ├── commands.js         # Handlers des commandes utilisateur
│   └── git-utils.js        # Utilitaires git (status, diff, commits)
├── Sidebars/
│   ├── chat.html           # Structure HTML de l'interface chat
│   ├── chat.css            # Styles (Nova dark + Claude terracotta)
│   └── chat.js             # Logique client-side JavaScript
└── Images/
    ├── claude-small.svg    # Icône sidebar (16x16)
    ├── claude-large.svg    # Icône grande (32x32)
    └── extension.svg       # Icône de l'extension
```

### Diagramme de flux

```
┌─────────────────────────────────────────────────────────────────┐
│                         NOVA EDITOR                             │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  ┌─────────────┐    ┌─────────────┐    ┌─────────────────────┐ │
│  │   Editor    │───►│  Commands   │───►│   CommandHandler    │ │
│  │  Selection  │    │  (context)  │    │   (commands.js)     │ │
│  └─────────────┘    └─────────────┘    └──────────┬──────────┘ │
│                                                    │            │
│                                                    ▼            │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │                    Sidebar WebView                       │   │
│  │  ┌─────────────────────────────────────────────────┐    │   │
│  │  │              chat.html + chat.js                 │    │   │
│  │  │  • Message display with streaming cursor         │    │   │
│  │  │  • Tool use visualization                        │    │   │
│  │  │  • Context indicator bar                         │    │   │
│  │  │  • Quick action buttons                          │    │   │
│  │  └─────────────────────────────────────────────────┘    │   │
│  │                          ▲                               │   │
│  │                          │ postMessage()                 │   │
│  │                          ▼                               │   │
│  │  ┌─────────────────────────────────────────────────┐    │   │
│  │  │         ClaudeCodeSidebar (sidebar.js)          │    │   │
│  │  │  • WebView management                            │    │   │
│  │  │  • Message routing                               │    │   │
│  │  │  • State management                              │    │   │
│  │  └──────────────────────┬──────────────────────────┘    │   │
│  └─────────────────────────┼───────────────────────────────┘   │
│                            │                                    │
│                            ▼                                    │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │           ClaudeCodeProcess (claude-process.js)          │   │
│  │  • CLI spawning (Process API)                            │   │
│  │  • Stream parsing (JSON events)                          │   │
│  │  • Conversation management                               │   │
│  │  • Callback registration                                 │   │
│  └──────────────────────────┬──────────────────────────────┘   │
│                             │                                   │
└─────────────────────────────┼───────────────────────────────────┘
                              │
                              ▼
                    ┌─────────────────┐
                    │   Claude CLI    │
                    │  (subprocess)   │
                    │                 │
                    │ --print         │
                    │ --output-format │
                    │   stream-json   │
                    └────────┬────────┘
                             │
                             ▼
                    ┌─────────────────┐
                    │  Anthropic API  │
                    └─────────────────┘
```

---

## Composants principaux

### 1. main.js - Point d'entrée

**Responsabilités:**
- Activation/désactivation de l'extension
- Instanciation des composants (ClaudeCodeProcess, ClaudeCodeSidebar)
- Enregistrement des commandes Nova
- Vérification de la disponibilité du CLI

**Cycle de vie:**
```javascript
exports.activate = function() {
    claudeProcess = new ClaudeCodeProcess();
    sidebar = new ClaudeCodeSidebar(claudeProcess);
    registerCommands();
    checkClaudeCLI();
};

exports.deactivate = function() {
    claudeProcess.dispose();
    sidebar.dispose();
};
```

### 2. claude-process.js - Communication CLI

**Responsabilités:**
- Spawning du processus Claude CLI via `Process` API de Nova
- Parsing du stream JSON (events: assistant, content_block_*, tool_use, etc.)
- Gestion des conversations (resume, clear)
- Pattern Observer pour les callbacks

**Events gérés:**
| Event Type | Description |
|------------|-------------|
| `assistant` | Message complet de l'assistant |
| `content_block_start` | Début d'un bloc de contenu |
| `content_block_delta` | Delta de texte ou thinking |
| `content_block_stop` | Fin d'un bloc |
| `tool_use` | Utilisation d'un outil Claude |
| `tool_result` | Résultat d'un outil |
| `error` | Erreur du processus |
| `result` | Résultat final |

**Arguments CLI:**
```bash
claude --print --output-format stream-json --model <model> [--resume <id>]
```

### 3. sidebar.js - Contrôleur Sidebar

**Responsabilités:**
- Génération dynamique du HTML/CSS/JS de la WebView
- Bridge de communication Nova ↔ WebView
- Gestion de l'historique des messages
- Coordination avec ClaudeCodeProcess

**Pattern de communication:**
```
WebView → postMessage() → handleWebViewMessage() → ClaudeCodeProcess
ClaudeCodeProcess → notifyMessage() → handleClaudeMessage() → sendToWebView() → WebView
```

### 4. commands.js - Gestionnaire de commandes

**Commandes disponibles:**

| Commande | ID | Description |
|----------|-----|-------------|
| Open Claude Code | `com.anthropic.claudecode.open` | Ouvre la sidebar |
| New Chat | `com.anthropic.claudecode.newChat` | Nouvelle conversation |
| Settings | `com.anthropic.claudecode.openSettings` | Paramètres |
| Ask about Selection | `com.anthropic.claudecode.askAboutSelection` | Question sur sélection |
| Explain Code | `com.anthropic.claudecode.explainCode` | Expliquer le code |
| Fix Code | `com.anthropic.claudecode.fixCode` | Corriger les bugs |
| Refactor Code | `com.anthropic.claudecode.refactorCode` | Refactoriser |
| Ask with Git Context | `com.anthropic.claudecode.askWithGitContext` | Question avec contexte git |
| Suggest Commit | `com.anthropic.claudecode.suggestCommit` | Suggérer message de commit |

### 5. git-utils.js - Utilitaires Git

**Responsabilités:**
- Détection de repo git et branche courante
- Parsing du `git status` (staged, unstaged, untracked)
- Récupération des diffs (staged et unstaged)
- Analyse des commits récents et détection du style
- Construction de contexte git pour Claude

**Méthodes principales:**
| Méthode | Description |
|---------|-------------|
| `isGitRepository()` | Vérifie si le workspace est un repo git |
| `getCurrentBranch()` | Retourne le nom de la branche courante |
| `getStatus()` | Parse `git status --short` |
| `getStagedDiff()` | Retourne le diff des fichiers staged |
| `getCommitStyle()` | Détecte le style de commit (conventional, emoji, ticket) |
| `buildGitContext()` | Construit le contexte git pour Claude |
| `buildCommitPrompt()` | Génère un prompt pour suggestion de commit |

### 5. Interface Chat (Sidebars/)

**Technologies:**
- HTML5 sémantique
- CSS3 avec variables custom (design tokens)
- JavaScript vanilla (pas de framework)

**Design System:**
- Palette: Nova dark (#1a1a1c - #323236) + Claude terracotta (#da7756)
- Typographie: SF Pro Text (système), SF Mono (code)
- Spacing: grille 4px
- Border-radius: 4px - 16px selon contexte

---

## Configuration

### Paramètres globaux (extension.json)

| Clé | Type | Défaut | Description |
|-----|------|--------|-------------|
| `model` | enum | `claude-sonnet-4-20250514` | Modèle Claude |
| `autoSave` | boolean | `true` | Sauvegarder après éditions |
| `sendContext` | boolean | `true` | Envoyer le contexte fichier |
| `maxTokens` | number | `4096` | Tokens max de réponse |

### Paramètres workspace

| Clé | Type | Description |
|-----|------|-------------|
| `projectInstructions` | text | Instructions personnalisées (équivalent CLAUDE.md) |

### Entitlements requis

```json
{
  "process": true,      // Spawn du CLI
  "filesystem": "readwrite",  // Lecture/écriture fichiers
  "requests": true,     // (potentiel) requêtes réseau
  "clipboard": true     // Copier/coller
}
```

---

## Dépendances externes

### Claude CLI

**Prérequis obligatoire:**
```bash
npm install -g @anthropic-ai/claude-code
claude auth  # Authentification API
```

**Chemins recherchés:**
1. `/usr/local/bin/claude`
2. `/opt/homebrew/bin/claude` (Apple Silicon)
3. `~/.npm-global/bin/claude`
4. `~/.local/bin/claude`
5. Fallback: `claude` (PATH)

---

## Sécurité

### Gestion des credentials

- Aucun stockage de clé API dans l'extension
- Délégation complète au Claude CLI (authentification locale)
- Variables d'environnement préservées du shell parent

### Sandbox Nova

- L'extension opère dans le sandbox Nova
- Accès fichiers limité aux entitlements déclarés
- Processus CLI spawné en tant qu'enfant

---

## Patterns techniques

### 1. Observer Pattern (Process callbacks)

```javascript
// Enregistrement
const unsubscribe = claudeProcess.onMessage(callback);

// Notification
notifyMessage(message) {
    for (const callback of this.messageCallbacks) {
        callback(message);
    }
}
```

### 2. Stream Buffering

```javascript
processOutput() {
    const lines = this.outputBuffer.split("\n");
    this.outputBuffer = lines.pop() || "";  // Garder le fragment incomplet

    for (const line of lines) {
        const event = JSON.parse(line);
        this.handleEvent(event);
    }
}
```

### 3. WebView Bridge

```javascript
// Nova → WebView
this.webview.postMessage(message);

// WebView → Nova (via messageHandlers)
window.webkit.messageHandlers.nova.postMessage(message);
```

---

## Limitations connues

1. **WebView native** - Pas de support ES modules, bundling nécessaire pour dépendances
2. **Pas de LSP** - L'extension n'implémente pas Language Server Protocol
3. **CLI requis** - Dépendance forte au Claude CLI installé globalement
4. **Pas de persistance** - L'historique n'est pas sauvegardé entre sessions
5. **Single conversation** - Une seule conversation active par workspace

---

## Évolutions potentielles

- [ ] Persistance des conversations (fichier local ou API)
- [ ] Support multi-conversations (tabs/sessions)
- [ ] Intégration LSP pour autocomplétion IA
- [ ] Inline code suggestions
- [ ] Support des projets multi-workspace
- [ ] Tests unitaires et e2e
- [ ] Localisation (i18n)
