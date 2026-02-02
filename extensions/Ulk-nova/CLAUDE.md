# CLAUDE.md - Instructions pour Claude

> Ce fichier contient les instructions de contexte pour Claude lorsqu'il travaille sur ce projet.

## Projet

**Claude Code for Nova** - Extension Nova qui intègre l'assistant IA Claude dans l'éditeur.

## Stack technique

- **Plateforme**: Nova (éditeur macOS par Panic)
- **Langage**: JavaScript (ES6+, pas de TypeScript)
- **Runtime**: Nova Extension API (pas Node.js standard)
- **Dépendance externe**: Claude CLI (`@anthropic-ai/claude-code`)
- **Pas de bundler**: Code source direct, pas de build step

## Structure du projet

```
ClaudeCode.novaextension/
├── extension.json       # Manifest (identifiant, commandes, config)
├── Scripts/
│   ├── main.js         # Activation/désactivation, registration
│   ├── claude-process.js # Communication avec Claude CLI
│   ├── sidebar.js      # WebView et bridge de messages
│   └── commands.js     # Handlers des commandes éditeur
└── Sidebars/
    ├── chat.html       # Interface utilisateur
    ├── chat.css        # Styles (CSS variables, dark/light)
    └── chat.js         # Logique client WebView
```

## Conventions de code

### JavaScript

- Utiliser `const`/`let`, jamais `var`
- Classes ES6 avec méthodes de classe
- JSDoc pour les fonctions publiques
- Pas de point-virgule optionnel (toujours les mettre)
- Indentation: 4 espaces

### Nommage

- Classes: `PascalCase` (ex: `ClaudeCodeProcess`)
- Fonctions/méthodes: `camelCase` (ex: `sendMessage`)
- Constantes: `UPPER_SNAKE_CASE` ou `camelCase` selon portée
- Fichiers: `kebab-case.js`
- IDs Nova: `com.anthropic.claudecode.*`

### CSS

- Variables CSS dans `:root` pour le theming
- Préfixe `--nova-*` pour les couleurs Nova
- Préfixe `--claude-*` pour les couleurs Claude
- Mobile-first n'est pas applicable (desktop only)

## APIs Nova importantes

### Process

```javascript
const process = new Process("/usr/bin/env", {
    args: ["claude", "--print"],
    cwd: workspacePath,
    shell: true
});
process.onStdout(callback);
process.onDidExit(callback);
process.start();
```

### Configuration

```javascript
nova.config.get("com.anthropic.claudecode.model");
nova.workspace.config.get("com.anthropic.claudecode.projectInstructions");
```

### Éditeur

```javascript
const editor = nova.workspace.activeTextEditor;
const selection = editor.selectedRanges[0];
const text = editor.getTextInRange(selection);
```

### Messages

```javascript
nova.workspace.showInformativeMessage("Message");
nova.workspace.showWarningMessage("Warning");
nova.workspace.showInputPanel("Prompt", options, callback);
```

## Points d'attention

### WebView Communication

La WebView et le code Nova communiquent via `postMessage`:

```javascript
// Nova → WebView
this.webview.postMessage({ type: "text_delta", content: "..." });

// WebView → Nova (dans chat.js)
window.webkit.messageHandlers.nova.postMessage({ type: "message", text: "..." });
```

### Stream JSON du CLI

Le CLI renvoie des events JSON ligne par ligne. Le parsing doit gérer le buffering:

```javascript
// Un event peut être coupé entre deux chunks stdout
this.outputBuffer += data;
const lines = this.outputBuffer.split("\n");
this.outputBuffer = lines.pop(); // Garder le fragment incomplet
```

### Pas de Node.js

L'environnement Nova n'est pas Node.js:
- Pas de `require()` pour npm packages
- Utiliser `require()` uniquement pour les modules locaux
- Pas de `process.env` (utiliser les APIs Nova)
- Pas de `fs` (utiliser `nova.fs`)

## Tests

Actuellement pas de tests. À implémenter avec:
- Tests unitaires pour `claude-process.js`
- Mocks pour les APIs Nova

## Documentation

- `README.md` - Documentation utilisateur
- `docs/spec.md` - Spécification technique détaillée
- `docs/todo.md` - Plan de tâches et roadmap

## Commandes utiles

```bash
# Vérifier que le CLI Claude est installé
which claude

# Tester le CLI manuellement
claude --print --output-format stream-json "Hello"

# Recharger l'extension dans Nova
# Extensions > Reload Extensions
```

## Priorités actuelles

1. Ajouter des tests unitaires
2. Implémenter la persistance des conversations
3. Améliorer la gestion des erreurs
