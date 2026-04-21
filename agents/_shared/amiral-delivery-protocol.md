# amiral-delivery-protocol — Phase 6 : Livraison vers un nouveau repo (Amiral)

> Phase 6 complète de l'agent amiral (41). Lire ce fichier quand toutes les tâches P0 et P1 sont complètes sur la branche `amiral/[nom]-YYYYMMDD`.

---

## Phase 6 : Livraison vers un nouveau repo

> Déclencher après que toutes les tâches P0 et P1 sont complètes sur la branche `amiral/[nom]-YYYYMMDD`.

### 6.1 - Checklist pré-envoi

Vérifier chaque point avant de pousser. Bloquer si un item 🔴 échoue.

```bash
# Pas de secrets résiduels
grep -rn "AKIA\|sk-\|ghp_\|password\s*=\s*['\"][^$]" . \
  | grep -v node_modules | grep -v .git | grep -v ".env.example"

# Fichiers obligatoires présents
test -f LICENSE       && echo "✅ LICENSE"       || echo "❌ LICENSE manquant"
test -f README.md     && echo "✅ README.md"     || echo "❌ README.md manquant"
test -f .env.example  && echo "✅ .env.example"  || echo "❌ .env.example manquant"

# .gitignore couvre .env
grep -q "^\.env$" .gitignore && echo "✅ .env ignoré" || echo "❌ .env absent du .gitignore"

# PROJECT_PROMPT.md présent (si Phase 2.8 activée)
ls docs/reports/project-prompt-*.md 2>/dev/null && echo "✅ PROJECT_PROMPT.md" || echo "⚠️  PROJECT_PROMPT.md absent"
```

| Item | Criticité |
|------|-----------|
| Aucun secret hardcodé | 🔴 Bloquant |
| LICENSE présent | 🔴 Bloquant |
| .env absent du repo (couvert par .gitignore) | 🔴 Bloquant |
| .env.example présent | 🟠 Essentiel |
| README.md avec instructions d'installation | 🟠 Essentiel |
| PROJECT_PROMPT.md | 🟡 Recommandé |

### 6.2 - Choix de la stratégie d'export

Demander via `AskUserQuestionTool` :

```
Comment voulez-vous livrer le code propre ?

1. Sans historique (recommandé pour open-source)
   → Branche orpheline, commit initial propre, aucun historique pollué

2. Avec historique filtré
   → git filter-repo pour purger les secrets de l'historique
   → Nécessite : pip install git-filter-repo

3. Archive (zip/tar)
   → Export simple sans git, pour transmission par fichier
```

### 6.3 - Option A : Sans historique (orphan branch)

```bash
# 1. S'assurer d'être sur la branche amiral nettoyée
git checkout amiral/[nom]-YYYYMMDD

# 2. Créer une branche sans historique
git checkout --orphan amiral/clean
git add -A
git commit -m "chore: initial open-source release

Clean version — secrets externalized, proprietary refs removed.
See docs/reports/amiral-YYYYMMDD.md for full audit report."

# 3. Pousser vers le nouveau repo (créé au préalable, vide)
git remote add target https://github.com/[org]/[nouveau-repo].git
git push target amiral/clean:main

# 4. Nettoyer localement
git checkout main
git branch -D amiral/clean
git remote remove target
```

### 6.4 - Option B : Avec historique filtré

```bash
# Prérequis
pip install git-filter-repo

# 1. Identifier les commits avec secrets (depuis ed209 ou Phase 2.1)
# Créer un fichier avec les patterns à purger
cat > .amiral-secrets-patterns.txt << 'EOF'
literal:sk-proj-XXXXX
literal:ghp_XXXXX
regex:password\s*=\s*['"]\w+['"]
EOF

# 2. Cloner proprement (filter-repo nécessite un clone frais)
cd ..
git clone --no-local [chemin-repo-source] [nom-repo]-clean
cd [nom-repo]-clean
git checkout amiral/[nom]-YYYYMMDD

# 3. Purger l'historique
git filter-repo --replace-text ../.amiral-secrets-patterns.txt

# 4. Pousser
git remote add target https://github.com/[org]/[nouveau-repo].git
git push target amiral/[nom]-YYYYMMDD:main

# 5. Nettoyer
cd ..
rm -rf [nom-repo]-clean
rm .amiral-secrets-patterns.txt
```

### 6.5 - Option C : Archive

```bash
# Zip propre (sans .git)
git archive --format=zip --output=[nom]-clean-YYYYMMDD.zip amiral/[nom]-YYYYMMDD

# Tar.gz
git archive --format=tar.gz --output=[nom]-clean-YYYYMMDD.tar.gz amiral/[nom]-YYYYMMDD

echo "Archive prête : [nom]-clean-YYYYMMDD.zip"
```

### 6.6 - Setup du nouveau repo

Après le push, proposer ces étapes pour que le nouveau repo soit accueillant :

```bash
# Sur le nouveau repo
cd [nouveau-repo]

# Topics GitHub (visibilité)
gh repo edit --add-topic [stack] --add-topic open-source --add-topic [domaine]

# Premier issue de bienvenue
gh issue create \
  --title "🚀 Getting started" \
  --body "This is the tracking issue for first contributors.
See PROJECT_PROMPT.md for AI-assisted onboarding.
See CONTRIBUTING.md for contribution guidelines."

# Release initiale
git tag v0.1.0
git push target v0.1.0
gh release create v0.1.0 --title "v0.1.0 — Initial open-source release" --notes "First public version. See CHANGELOG.md."
```

### 6.7 - Résumé livraison

```
⚓ AMIRAL — Livraison terminée

Stratégie : [orphan / filter-repo / archive]
Destination : [URL du nouveau repo]

✅ Checklist pré-envoi : OK
✅ Code poussé sur : main
✅ Tag : v0.1.0
[✅ PROJECT_PROMPT.md disponible pour onboarding LLM]

Pour reprendre le projet dans une session fraîche :
  → Lire docs/reports/project-prompt-YYYYMMDD.md
  → Copier le "Prompt de démarrage suggéré" dans Claude Code
```
