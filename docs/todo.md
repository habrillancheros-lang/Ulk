---
title: TODO - ulk
updated: 2026-02-07
version: 3.1.0
---

# TODO - ulk

## Complété (session 2026-02-07)

- [x] Activer Agent Teams dans `.claude/settings.local.json`
- [x] Ajouter flag `--with-teams` à `install.sh` (activation via python3 → `~/.claude/settings.json`)
- [x] Ajouter instructions Agent Teams à `install-remote.sh`
- [x] Mettre à jour `site/index.html` : section Agent Teams enrichie (installateur + display modes)
- [x] Mettre à jour `CLAUDE.md` : flag `--with-teams` + statut activation
- [x] Commit + push + déploiement GitHub Pages

## En cours

- [ ] Créer `docs/todo.md` pour persister l'état du projet

## Backlog

### Agents

- [ ] Tester Agent Teams end-to-end avec blackemperor mode=audit (3 reviewers)
- [ ] Tester Agent Teams avec bruce (feature multi-layer)
- [ ] Ajouter `teammateMode` configurable dans l'installateur (`--teammate-mode=in-process|split|auto`)

### Site

- [ ] Optimiser `ulk.png` (1.8MB → WebP ou PNG compressé)
- [ ] Ajouter compteur d'agents dynamique dans le hero (actuellement hardcodé "59")

### Packages

- [ ] `@ulk/apple` : finaliser l'intégration Agent Teams dans l'UI macOS
- [ ] `@ulk/vscode` : démarrer l'extension VS Code (planned)
- [ ] `@ulk/nova` : démarrer l'extension Nova (planned)

### Documentation

- [ ] Documenter les patterns Agent Teams testés avec retours d'expérience
- [ ] Ajouter guide "Getting Started" pour nouveaux contributeurs

### Infrastructure

- [ ] Ajouter tests CI pour valider la syntaxe des agents markdown
- [ ] Ajouter linting des fichiers JSON (commands.json, schemas/)

## Décisions

| Date | Décision | Contexte |
|------|----------|----------|
| 2026-02-07 | Agent Teams activé par défaut dans le projet | `.claude/settings.local.json` (gitignored) |
| 2026-02-07 | Flag `--with-teams` opt-in dans l'installateur | Ne modifie pas les settings globaux sans demande explicite |
| 2026-02-07 | python3 pour manipuler settings.json | Disponible sur macOS/Linux, pas de dépendance jq |
