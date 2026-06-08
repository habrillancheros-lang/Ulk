<!-- vault:begin -->
# Knowledge Vault — Digest (auto-généré par lovecraft)

> Synthèse des entrées pertinentes de `docs/_memory/`. Dernière MAJ : 2026-05-23.
> Ne pas éditer manuellement — régénéré à chaque `lovecraft memory distribute`.
> Chargé à la demande (pointé depuis `CLAUDE.md`), pas à chaque session — surface
> via godspeed (00) phase 1.5, bruce, ou lecture directe.

### 🔴 Lessons critiques (severity: critical)
- **[npm workspaces + peerDeps — conflit TypeScript silencieux](03-lessons/npm-workspaces-peerdeps-typescript-conflict.md)** — Dans un monorepo npm workspaces, `npm install` déclenche la résolution de tous les membres ; un `typescript@^6` dans un sous-package peut entrer en conflit avec le peerDep `typescript@^5` d'un autre — CI rouge chronique pendant des semaines.

### ⚠️ Lessons à retenir
- **[CI rouge chronique = signal mort](03-lessons/ci-rouge-chronique-signal-mort.md)** — Un CI cassé masque toutes les vraies régressions ; traiter comme urgence P0 même si ça tourne en prod.
- **[Installateur Go — interface Installable + 6 types concrets](03-lessons/installateur-go-interface-installable-6-types.md)** — `fsCopyFile` sans dryRun, `LoadCLIRegistry` fail-soft intentionnel, `compileAgents()` avant `createDirs()` — invariants critiques du CLI Go ulk.

### 🧩 Patterns recommandés
- **[CI hardening checklist — 4 lignes YAML à fort impact](04-patterns/ci-hardening-checklist-4-lignes-yaml.md)** — Quatre ajouts minimalistes qui éliminent ~30% des runs inutiles et bloquent les jobs runaway.
- **[Wrapper Bash → Go CLI (pattern minimal)](04-patterns/wrapper-bash-go-cli.md)** — 7 lignes : build local si binaire absent, exec propre, aucun PATH système requis.
<!-- vault:end -->
