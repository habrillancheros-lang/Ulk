# Claude Code pour Nova - Plan de Tâches

> Dernière mise à jour: 2026-01-31
> État: En développement actif

---

## Légende

- **P0** - Critique / Bloquant
- **P1** - Important / Prochaine milestone
- **P2** - Amélioration / Nice-to-have
- **P3** - Backlog / Futur

---

## P0 - Qualité & Stabilité

### Tests

- [x] **Configurer le framework de test** ✅
  - Jest configuré avec mocks Nova
  - Structure `tests/` créée
  - `tests/setup.js` avec MockProcess et global nova

- [x] **Tests unitaires `claude-process.js`** ✅ (28 tests, 51% coverage)
  - [x] Parsing des events JSON
  - [x] Gestion du buffering stream
  - [x] handleEvent pour tous les types
  - [x] Callbacks et state management

- [x] **Tests unitaires `commands.js`** ✅ (23 tests, 86% coverage)
  - [x] Extraction de sélection (getSelection)
  - [x] Envoi de contexte (sendWithContext)
  - [x] Commandes explain/fix/refactor
  - [ ] `sidebar.js` - Formatage des messages (complexe, WebView)

- [x] **Tests d'intégration** ✅ (11 tests)
  - [x] Cycle complet: message utilisateur → réponse Claude
  - [x] Gestion des erreurs CLI (processus non trouvé)
  - [x] Reprise de conversation (`--resume`)

### Robustesse

- [x] **Timeout configurable** ✅
  - [x] Timeout par défaut 2 minutes
  - [x] `setTimeoutDuration(ms)` pour configurer
  - [x] Reset automatique sur réception de données
  - [x] Message d'erreur explicite si timeout

- [x] **Gestion des erreurs améliorée** ✅
  - [x] Retry automatique sur erreurs réseau (backoff exponentiel)
  - [x] Messages d'erreur utilisateur plus explicites
  - [x] Max 3 retries avec délais 1s, 2s, 4s

- [x] **Edge cases** ✅
  - [x] Gestion des réponses très longues (troncature à 50K)
  - [x] Fichiers binaires ignorés dans le contexte (file-utils.js)
  - [x] Caractères spéciaux dans les chemins de fichiers

---

## P1 - Fonctionnalités Core ✅

### Persistance

- [x] **Historique des conversations** ✅
  - [x] Sauvegarder les messages dans `~/.claude-code-nova/history/`
  - [x] Charger l'historique au démarrage de la sidebar
  - [x] Limite de rétention configurable (max 50 conversations)

- [x] **Sessions multiples** ✅
  - [x] UI pour switcher entre conversations (API ready)
  - [x] Nommage automatique basé sur le premier message
  - [x] Export de conversation (Markdown)

### UX

- [x] **Raccourcis clavier** ✅
  - [x] `Cmd+Shift+C` pour Ask about Selection
  - [x] `Cmd+K` pour nouvelle conversation
  - [x] `Escape` pour annuler la génération en cours
  - [x] `Cmd+Shift+L` pour ouvrir Claude Code

- [x] **Markdown avancé** ✅
  - [x] Syntax highlighting dans les blocs de code (JS, TS, Python, Swift, Bash)
  - [ ] Tables Markdown
  - [ ] Listes à cocher

- [x] **Actions sur le code généré** ✅
  - [x] Bouton "Copier" sur les blocs de code
  - [x] Bouton "Appliquer" pour remplacer la sélection
  - [x] Bouton "Insérer" au curseur

### Contexte

- [x] **Contexte multi-fichiers** ✅
  - [x] Permettre d'attacher plusieurs fichiers (max 10)
  - [x] File picker pour attacher des fichiers
  - [x] Gestion de la liste des fichiers attachés

- [x] **Contexte projet** ✅
  - [x] Détecter automatiquement `CLAUDE.md` à la racine
  - [x] Charger les instructions projet au démarrage
  - [x] Combiner avec les instructions workspace

---

## P2 - Améliorations ✅

### Performance

- [x] **Lazy loading** ✅
  - [x] Virtualisation de la liste des messages (si > 100)
  - [x] Visible range tracking avec buffer de 10 messages

- [x] **Cache intelligent** ✅
  - [x] Cacher les réponses identiques (même prompt + contexte)
  - [x] Invalidation sur changement de fichier
  - [x] TTL de 5 minutes, max 50 entrées

### Design

- [x] **Animations** ✅
  - [x] Transition fluide sur l'apparition des messages (slideIn 0.3s)
  - [x] Animation "typing" pendant la réflexion (dots bouncing)
  - [x] Skeleton loading pour les tools (shimmer effect)
  - [x] Fade out pour les éléments supprimés

- [x] **Accessibilité** ✅
  - [x] Support VoiceOver (ARIA labels, live regions)
  - [x] Contraste suffisant (WCAG AA) + high contrast mode
  - [x] Navigation clavier complète (/, Cmd+K, Escape)
  - [x] Screen reader announcer
  - [x] Respect prefers-reduced-motion

### Intégrations

- [x] **Git awareness** ✅
  - [x] `git-utils.js` - Module utilitaires git
  - [x] Afficher le diff dans le contexte
  - [x] Suggérer des commit messages (commande dédiée)
  - [x] Détecter les fichiers staged/unstaged/untracked
  - [x] Détection style de commits (conventional, emoji, ticket)
  - [x] Tests unitaires (16 tests, 83% coverage)

- [x] **Terminal Nova** ✅
  - [x] `terminal-utils.js` - Module utilitaires terminal
  - [x] Bouton "Run" sur les blocs bash/shell
  - [x] Exécuter les commandes suggérées par Claude
  - [x] Afficher les résultats dans la conversation
  - [x] Validation de sécurité des commandes
  - [x] "Run Anyway" pour les commandes bloquées
  - [x] Tests unitaires (19 tests)

---

## P3 - Vision Future

### Intelligence

- [ ] **Suggestions proactives**
  - [ ] Détecter les erreurs de syntaxe et proposer des fixes
  - [ ] Suggérer des refactorings automatiquement
  - [ ] Complétion inline (style Copilot)

- [ ] **Apprentissage local**
  - [ ] Mémoriser les préférences de style de code
  - [ ] Adapter le ton des réponses
  - [ ] Suggestions basées sur l'historique

### Collaboration

- [ ] **Partage de conversations**
  - [ ] Lien de partage (avec expiration)
  - [ ] Export vers Notion/Obsidian
  - [ ] Intégration Linear pour les bugs

### Écosystème

- [ ] **Plugin marketplace**
  - [ ] Publier sur Nova Extension Library
  - [ ] Page de documentation dédiée
  - [ ] Changelog automatique

- [ ] **Analytics (opt-in)**
  - [ ] Métriques d'usage anonymes
  - [ ] Feedback in-app
  - [ ] Détection de patterns d'erreurs

---

## Notes Techniques

### Prochaines étapes immédiates

1. ~~**Setup tests**~~ ✅ FAIT
   - `npm test` pour exécuter les 28 tests
   - `npm run test:coverage` pour la couverture

2. **Persistance basique** (estimé: 4-5h)
   - Implémenter le stockage local des messages
   - Ajouter le chargement à l'ouverture

3. **Bouton Copier** (estimé: 1h)
   - Ajouter le bouton sur les blocs de code
   - Feedback visuel "Copié!"

### Décisions en suspens

- **Format de stockage**: JSON simple vs SQLite pour l'historique?
- **Limite de contexte**: Combien de tokens max envoyer au CLI?
- **Modèle par défaut**: Sonnet 4 vs permettre de changer facilement?

---

## Changelog des tâches

| Date | Action | Tâches |
|------|--------|--------|
| 2026-01-31 | ✅ Complété | **P2 complet** : Animations, Accessibilité, Cache, Virtualisation, Terminal Nova |
| 2026-01-31 | ✅ Complété | Terminal Nova (terminal-utils.js, 19 tests, bouton Run) |
| 2026-01-31 | ✅ Complété | **P0 complet** : Tests intégration (11), Retry auto, Edge cases (file-utils.js) |
| 2026-01-31 | ✅ Complété | **P1 complet** : Persistance, CLAUDE.md, Multi-fichiers, Raccourcis, Syntax Highlight, Boutons Apply/Insert |
| 2026-01-31 | ✅ Complété | Git awareness (git-utils.js, 16 tests, 2 nouvelles commandes) |
| 2026-01-31 | ✅ Complété | Tests `commands.js` (23 tests) + Timeout configurable |
| 2026-01-31 | ✅ Complété | Setup Jest + 28 tests pour `claude-process.js` |
| 2026-01-31 | Création | Document initial généré par Bruce |
