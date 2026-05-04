---
titre: "Vidéo de présentation ulk — TODO de tournage"
type: video-todo
date: 2026-05-04
auteur: math.drouet
duree_cible: 35-45 min (vidéo longue, tout couvrir)
format: présentation pédagogique + démo live
projet_demo_optionnel: "Instagram → Astro blog (use case from-scratch)"
livrables:
  - vidéo MP4 1080p YouTube
  - chapitres YouTube
  - extrait LinkedIn 90 s
  - extrait X / Twitter 30 s
  - extrait TikTok / Shorts 60 s
  - thumbnail
  - article newsletter / blog post résumé
sources:
  - CLAUDE.md
  - framework/agents/registry.json
  - framework/agents/_shared/phase-grid.md
  - framework/agents/_shared/managed-agents-protocol.md
  - framework/agents/_shared/local-llm-protocol.md
  - framework/agents/_shared/obsidian-doc-protocol.md
  - framework/agents/_shared/context-hygiene-protocol.md
  - framework/accountability/protocol.md
  - .claude/rules/session-practices.md
---

# Vidéo de présentation ulk — TODO de tournage

Objectif : présenter ulk **complètement et sans rien sauter** (origine, architecture, agents un par un, démo, superpouvoirs, vie quotidienne, limites, install). Format volontairement long. Découpé ensuite en extraits courts.

État du repo au tournage : `framework/agents/registry.json` doit afficher `count: 86`. Si différent, mettre à jour le compteur partout dans le script et dans les inserts visuels.

## 0. Pré-tournage — vérifications obligatoires

- [ ] `ulk --version` → afficher v5.x
- [ ] `cat framework/agents/registry.json | jq .count` → confirmer **86**
- [ ] `ls framework/managed-agents/orchestrators/` → confirmer 5 agents portés (ed209, sargeras, 2b3, ci-guard, lovecraft-memory-capture)
- [ ] CLIs obligatoires installés : `gh`, `vercel`, `notesmd-cli`, `defuddle`, `pandoc`, `rtk`, `ollama`
- [ ] LLM local fonctionnel : `ollama run gemma3:1b "test"` → réponse <2 s
- [ ] (macOS 26+) `apfel --version` si dispo
- [ ] Compte démo prêt : Vercel, GitHub, Meta Graph token (read-only), repo Instagram public consenti
- [ ] Issue test ouverte sur le repo de démo (pour scène jean-claude)
- [ ] Branche de démo prête, repo vide
- [ ] Backup d'écran (captures pré-faites) si une scène rate au tournage
- [ ] OBS configuré : 1080p, audio testé, terminal police 18+, navigateur en split view
- [ ] Présentation slides Marp exportée en PDF, ouverte sur 2e écran

---

## 1. Intro — poser le contexte

- [ ] Hook d'ouverture en 1 phrase : *« Un seul prompt, 86 agents IA disponibles, un produit en prod à la fin de la vidéo »*
- [ ] Annoncer la durée et la structure (les 8 parties à venir)
- [ ] Annoncer la cible : dev solo, équipes, tech leads, débutants Claude Code
- [ ] Avertissement Instagram TOS (overlay 5 sec)
- [ ] Promesse explicite : à la fin, le viewer saura **ce que c'est, pourquoi, comment et combien ça coûte**

---

## 2. Comprendre Claude Code (5-7 min)

Pré-requis indispensable : le viewer doit comprendre Claude Code avant de comprendre ulk.

- [ ] Définir Claude Code : CLI Anthropic, délégation tâches de codage depuis terminal
- [ ] Expliquer le **contexte (context window)** : limité, à protéger, dérive après 50 %
- [ ] Expliquer les **outils** : Read, Write, Edit, Bash, Glob, Grep, Task (sub-agent)
- [ ] Expliquer les **sub-agents** : contexte propre, retournent une synthèse — outil principal anti-saturation
- [ ] Expliquer les **slash-commands** : `/clear`, `/compact`, `/rewind`
- [ ] Expliquer les **skills** : dossiers `SKILL.md` lus avant exécution
- [ ] Expliquer les **plugins** : bundles installables (skills + commandes + MCP)
- [ ] Expliquer **MCP** (Model Context Protocol) : connecter à Figma, Linear, Notion, Vercel, Cloudflare
- [ ] Expliquer **Managed Agents** (beta) : sessions Claude Code exécutées dans le cloud Anthropic, sans machine locale
- [ ] Expliquer les **LLM locaux** : apfel (macOS 26+) + ollama gemma3:1b — micro-tâches gratuites, 0 token Claude
- [ ] Présenter les **4 règles d'hygiène de contexte** : `/rewind`, `/clear`, sub-agents, `/compact` proactif à 50-60 %
- [ ] Conclure : Claude Code est puissant mais générique → **manque un framework qui structure les usages répétés** → c'est ulk

---

## 3. Présentation d'ulk — l'identité du framework (3-5 min)

- [ ] La phrase canonique : *« ulk est un monorepo qui ajoute à Claude Code 86 agents IA pré-configurés, des protocoles partagés et une CLI Go native »*
- [ ] L'origine du nom : *Ulk* est le nom du chien de l'auteur. *Bruce* (agent 25, orchestrateur principal) est son second prénom
- [ ] Vue racine du repo (capture VS Code, arbre de fichiers) :
  - `framework/agents/` (86 fichiers .md)
  - `framework/managed-agents/` (5 agents portés)
  - `framework/accountability/` (audit trail)
  - `framework/packages/` (core TS, status-board)
  - `framework/schemas/` (JSON Schemas)
  - `framework/cheatheet/` (générateur doc, zéro dép)
  - `framework/community-skills/` (skills tierces bundlées)
  - `framework/cli/` (CLI Go v5 — cobra + bubbletea + lipgloss)
  - `framework/tools/` (cli-registry, llm-local, linear)
  - `site/` (doc Astro, GitHub Pages)
  - `CLAUDE.md` (instructions du repo)
- [ ] Annoncer la **CLI Go v5** livrée avril 2026 : `install.sh` est devenu un wrapper, `ulk install` est canonique
- [ ] Annoncer la **distribution Homebrew** (`brew install izo/tap/ulk`)
- [ ] Pas un fork de Claude Code, pas un produit fermé, pas de SaaS — surcouche Markdown + binaire Go

---

## 4. Présentation des agents — le moment dédié (10-15 min)

Section explicite. Aller dans le détail. Ne pas survoler.

### 4.1 Vue d'ensemble

- [ ] Capture `framework/agents/registry.json` scrollable, surligner `count: 86`
- [ ] Tableau des **12 catégories** : orchestrators (6), docs (6), audit (17), session (10), mobile (3), sync (2), routines (2), analyze (5), deploy (6), test (2), frontend (10), vps (17 opt-in)
- [ ] Tableau des **7 phases** (frontmatter `phase:`) : `define`, `plan`, `build`, `verify`, `review`, `ship`, `orchestrator`
- [ ] Référence : `framework/agents/_shared/phase-grid.md`

### 4.2 Top 10 agents — un par un (avec référence culturelle)

Pour chaque : nom, numéro, catégorie, modèle, rôle, invocation, sortie type, quand l'utiliser, **origine du nom**.

- [ ] **Bruce (25)** — orchestrators, opus — point d'entrée. Origine : second prénom du chien de l'auteur (Ulk)
- [ ] **Godspeed (00)** — session, sonnet — diagnostic projet. Origine : groupe post-rock *Godspeed You! Black Emperor*
- [ ] **Tony (50)** — orchestrators, opus — engineer-in-chief (brief → stack + archi + timing). Origine non confirmée (PAS Iron Man)
- [ ] **2b3 (08)** — session, sonnet — checkpoint commit. Origine : boy band français *2 Be 3* (refrain *« Partir un jour, sans retour »*)
- [ ] **Sargeras (45)** — audit, opus — audit omniscient 10 axes. Origine : Titan déchu, *Warcraft* / Blizzard
- [ ] **Shuri (01)** — docs, sonnet — pipeline doc. Origine : princesse du Wakanda, *Black Panther* Marvel (génie qui documente tout)
- [ ] **Robocop (11)** — session, opus — fix d'erreurs. Origine : RoboCop (Verhoeven, 1987)
- [ ] **Lovecraft (47)** — orchestrators, opus — vault Obsidian + Knowledge Vault Loop. Origine : H.P. Lovecraft, livres interdits / vaults de connaissance
- [ ] **Xavier (57)** — session, sonnet — vérificateur de contexte. Origine : Professeur Xavier *X-Men* (lit les esprits)
- [ ] **Killbill (56)** — audit, opus — cost killer Vercel/GitHub avec killswitch. Origine : *Kill Bill* (Tarantino)

### 4.3 Strate 2026 — les agents récents (à présenter explicitement)

- [ ] **Stark (58)** — frontend — designer-en-chef. Brief / URL / screenshots / codebase → design system complet via skill **Hue**. Sortie : `design-model.yaml`, `tokens.css`, 6 composants HTML statiques. Handoff vers Brique (01 frontend)
- [ ] **Alex (59)** — conseiller-auditeur musitech (Laravel + IA + APIs musicales)
- [ ] **Agathe (60)** — DA garante du goût, du design system et de la mise en page
- [ ] **mdr (61)** — Senior Product Strategist (audit/advise/llm-integration/roadmap). Strate produit/business/UX, complémentaire à Tony et Stark
- [ ] **Frodo (62)** — auditeur générationnel (5 cohortes Boomers → Gen Alpha × 5 dimensions UX). Skill canonique `docs/generational-audit/`
- [ ] **jean-claude (63)** — agent support virtuel — triage GitHub Issues (`gh`) + Linear (`linear.sh` / MCP). Wiré dans Bruce et 2b3

### 4.4 Hors top 10 mais à connaître

- [ ] **Strange (16)** — reverse doc + reverse-engineering de prompts. Origine : *Doctor Strange* Marvel
- [ ] **Blackemperor (18)** — multi-modes (audit, legacy, release, review, ship). Origine probable : seconde moitié de *Godspeed You! Black Emperor*
- [ ] **ED-209 (52)** — audit sécurité dédié OWASP. Origine : bipède de combat *RoboCop*
- [ ] **Routine (53)** — architecte cloud routines
- [ ] **CI Guard (54)** — CI/CD auto-fix
- [ ] **Context Audit (55)** — token waste + health score 0-100
- [ ] **Gandalf (34)** — gardien des 4 règles d'hygiène. Origine : *Le Seigneur des Anneaux* (*« You shall not pass »*)
- [ ] **Bifrost (21)** — sync entre Linear, Notion. Origine : pont d'Asgard
- [ ] **Rodin (46)** — méthode socratique. Origine : *Le Penseur* d'Auguste Rodin
- [ ] **Sensei (38)** — mode apprentissage / explication code

### 4.5 La grammaire commune

- [ ] Invocation slash : `/ulk:bruce`, `/ulk:sargeras`, etc.
- [ ] Invocation alias langage naturel : `"bruce"`, `"audit omniscient"`, `"checkpoint"`
- [ ] Numérotation préservée : prochain libre = **64**
- [ ] Registre auto-généré : `node framework/cheatheet/generate-registry.cjs`

---

## 5. Démo from-scratch — Instagram → Astro blog (10-12 min)

Use case réel, exécuté à l'écran.

- [ ] **Le prompt unique** : `/ulk:bruce je veux construire un outil qui transforme un compte Instagram en blog Astro déployable. Brief, archi, design system depuis le visuel du compte, code, audit, déploiement Vercel. Tu pilotes tout.`
- [ ] **Bruce (25)** — invoque Godspeed, dresse le plan en 11 étapes, demande validation
- [ ] **Godspeed (00)** — diagnostic : repo vide, CLIs disponibles, LLM local détecté
- [ ] **Tony (50)** — questionnaire (volume, source API, régénération, hosting images, multi-comptes), recommandation Astro 5 SSG + content collections + TS strict + Meta Graph + Tailwind v4 + cron daily
- [ ] **Stark (58)** — analyse URL Instagram, produit `design-model.yaml`, `tokens.css`, 6 composants HTML statiques (PostCard, PostGrid, PostDetail, StoryStrip, HeaderProfile, FooterMinimal)
- [ ] **Shuri (01)** — `docs/spec.md` (frontmatter Obsidian + 9 sections), `docs/todo.md` (Kanban Obsidian, 8 items Now)
- [ ] **project-decomposer (35)** — transforme le todo en 12 prompts auto-suffisants
- [ ] **Implémentation guidée** (timelapse ×6) — 12 prompts exécutés, sub-agent Explore pour les dépendances lourdes, plugin officiel `/feature-dev` pour la moitié des tests vitest
- [ ] Vérification fonctionnelle : `npm run sync && npm run build && npm run preview`
- [ ] **2b3 (08)** — typecheck, lint, tests 14/14, scan secrets, todo Done, mémoire capturée, **commit message via ollama gemma3:1b local — 0 token Claude**
- [ ] **Sargeras (45)** — audit 10 axes : sécurité 92, perf 88, archi 90, tests 78, doc 95, code quality 85, CI/CD 80, a11y 86, coûts (delegate Killbill), conformité (delegate ED-209)
- [ ] **Killbill (56)** — audit Vercel + Meta Graph rate, plan d'économies dry-run
- [ ] **Xavier (57)** — vérification repo / comptes / token Meta Graph
- [ ] `vercel --prod` → URL Vercel ouverte, blog déployé en ~38 s
- [ ] Insert texte : `~24 min depuis le prompt initial`

---

## 6. Les superpouvoirs cachés (5-7 min)

Ce qui n'est pas évident en surface mais fait la différence.

- [ ] **Skills bundlées** : Figma (7), Swift (7), Flutter (2), Obsidian/kepano (5), `/symbols` LSP (-74 % tokens), `/caveman` (-79 % tokens rapports), context-audit, cwb-app-icon, Anthropic core (xlsx, pptx, docx, pdf)
- [ ] **Plugins officiels Anthropic délégués** : `/feature-dev`, `/simplify`, `/commit`, `/pr-review-toolkit:review-pr`, `/frontend-design`, `/claude-md-improver` — ulk **ne réinvente pas**
- [ ] **CLI > MCP** (règle canonique) : `gh`, `vercel`, `neonctl`, `gws`, `resend`, `notesmd-cli`, `defuddle`, `pandoc`, `rtk` préférés au MCP réseau (0 token réseau)
- [ ] **LLM locaux gratuits** : apfel (macOS 26+) pour fichiers <4K, ollama gemma3:1b (multiplateforme) pour diffs <128K. Agents bénéficiaires : 2b3, godspeed, ci-guard, shuri, task-runner. Gain : ~355 à 795 output tokens/session + latence réduite
- [ ] **Managed Agents Anthropic (beta)** : 5 agents portés (ed209, sargeras, 2b3, ci-guard, lovecraft-memory-capture). Invocation : `ulk ma sargeras "audit ..."`. **Sessions cloud autonomes sans machine locale**
- [ ] **Accountability hook** (`ulk install --with-accountability`) : audit trail JSONL des mutations agents → `.ulk-reports/accountability.jsonl`. Lecture : `accountability-report.sh`
- [ ] **Context Mode** (`ulk install --with-context-mode`) : intercepte les outputs >2000 tokens, stocke en SQLite, retourne pointeur compact. **Économie chiffrée : -$8 à -$24/mois** sur les output tokens
- [ ] **Cloud routines** (Routine 53) : sessions autonomes triggers cron / webhook. Bouquet recommandé documenté
- [ ] **Doc canonique Obsidian-compatible** : `docs/spec.md` (frontmatter + wikilinks + callouts), `docs/spec.base` (Bases Obsidian), `docs/todo.md` (plugin Obsidian Kanban). CLI `notesmd-cli` headless
- [ ] **Faru** (kanban git-natif) : alternative/complément, opt-in via `doc-mode: faru` ou `coexist`
- [ ] **Knowledge Vault Loop** (Lovecraft 47) : `memory capture` / `distribute` / `surface` — mémoire entre sessions automatique

---

## 7. Vie quotidienne avec ulk — J+1, J+30 (3-5 min)

Montrer que ulk n'est pas qu'une démo from-scratch.

- [ ] **Routine matinale** (3 commandes, 30 s) : `/ulk:xavier` (vérif contexte) + `/ulk:lovecraft memory surface` (mémoire de la veille) + `/ulk:godspeed` (pulse projet)
- [ ] **Pendant la journée** : 1 tâche par session, sub-agents pour explorations lourdes (règle 3), `/compact` proactif à 50-60 % avec instruction explicite (règle 4), Robocop sur erreur
- [ ] **Fin de session** : `/ulk:2b3` (checkpoint + commit local via ollama) → `/clear` (règle 2)
- [ ] **Triage des issues entrantes** : `/ulk:jean-claude` (GitHub Issues + Linear, CLI-first)
- [ ] **Routines cloud actives** : on dort, ulk audite (`ulk ma sargeras`, `ulk ma ed209`)
- [ ] **Doc qui se synchronise toute seule** : Shuri sync vers CLAUDE.md / README.md, Lovecraft surface la mémoire en début de session

---

## 8. Avantages, limites, quand utiliser (3-4 min)

Honnêteté éditoriale — ne pas survendre.

- [ ] **Avantages chiffrés** : Context Mode -$8 à -$24/mois ; LLM local -355 à -795 tokens/session ; skill `/symbols` -74 % tokens ; skill `/caveman` -79 % tokens rapports ; `rtk proxy` -60 à -90 % tokens output commandes
- [ ] **Avantages structurels** : vocabulaire partagé, reproductibilité, audits formalisés, mémoire entre sessions, hygiène de contexte enseignée, zéro lock-in
- [ ] **Limites honnêtes** :
  - Courbe d'apprentissage (86 agents, 12 catégories, 7 phases)
  - Noms parfois opaques (Sargeras, 2b3 hors France)
  - Dépendance à Claude Code (Anthropic)
  - Coûts API Claude pas encore mesurés directement (ULK-184/185/186 en backlog)
  - Tests structurels uniquement (golden files), pas comportementaux
  - Communauté limitée (auteur unique pour l'instant)
  - macOS-friendly avant tout (apfel macOS-only, hooks testés sur macOS)
- [ ] **Quand utiliser** : dev solo multi-projets, équipe vocabulaire IA partagé, projet en prod avec coûts cloud à surveiller, audits récurrents, création from-scratch
- [ ] **Quand passer son chemin** : pas Claude Code (Cursor / Aider / Copilot), très débutant Claude Code, projet de 200 lignes, exigence de déterminisme strict (SOC2)

---

## 9. Démarrer — install + premier prompt (2 min)

- [ ] `brew install izo/tap/ulk`
- [ ] `ulk install --audit-only` (rapport sans écriture)
- [ ] `ulk install --with-managed-agents --with-accountability --with-context-mode --with-memory-loop`
- [ ] `ulk doctor --fix` (auto-diagnostic)
- [ ] `ulk status` (vérif install)
- [ ] Premier `/ulk:bruce` dans Claude Code
- [ ] Annoncer le repo : `https://izo.github.io/ulk/`
- [ ] Annoncer les billets de blog complémentaires

---

## 10. Outro

- [ ] Récap chiffres clés à l'écran :
  - 86 agents · 12 catégories · 7 phases
  - 1 prompt → 1 produit déployé
  - 5 agents en cloud autonome (Managed Agents)
  - 0 token Claude sur les commit messages (LLM local)
  - -$8 à -$24/mois (Context Mode)
- [ ] Appel à l'action : installer, essayer Bruce, donner du feedback (issues triagées par jean-claude)
- [ ] Lien repo + lien blog en description
- [ ] Crédits : Anthropic (Claude Code, plugins officiels, Managed Agents), kepano (skills Obsidian), nextlevelbuilder (ui-ux-pro-max-skill), Yakitrak (notesmd-cli), Julius Brussee (caveman), rtk-ai (rtk)

---

## Post-tournage

### Découpe et publication

- [ ] Chapitres YouTube générés depuis cette TODO (1 partie = 1 chapitre)
- [ ] Description YouTube : chapitres + lien repo + liens blog #1 à #6 + crédits
- [ ] Thumbnail : titre court (« 86 agents IA pour Claude Code ») + capture diagnostic Bruce + logo Astro + logo Instagram (mention « démo »)
- [ ] Sous-titres FR (auto + relecture)

### Extraits courts

- [ ] **LinkedIn 90 s** : extrait scène Stark. Hook : *« 1 prompt → design system généré + blog Astro déployé »*
- [ ] **X / Twitter 30 s** : timelapse code + URL Vercel finale. Hook : *« 86 agents IA enchaînés en 1 prompt »*
- [ ] **TikTok / Shorts 60 s** : Managed Agents — démo `ulk ma sargeras`. Hook : *« mes audits tournent pendant que je dors »*
- [ ] **Newsletter / blog post résumé** : version écrite + embed YouTube + extrait LinkedIn

### Pièges à éviter

- [ ] Ne jamais exposer `META_GRAPH_TOKEN`, `ANTHROPIC_API_KEY`, `LINEAR_API_KEY`, `VERCEL_TOKEN`
- [ ] Ne jamais filmer un compte Instagram sans consentement explicite
- [ ] Vérifier que les comptes affichés sont OK pour public
- [ ] Avoir un fallback (capture pré-faite) si Killbill renvoie un compte vide
- [ ] Pour Stark : valider que la skill Hue est installée — sinon `ulk install --with-hue-skill`

### Validations finales avant publication

- [ ] Re-lire la transcription auto-générée pour erreurs factuelles
- [ ] Vérifier compteur agents dans la vidéo finale = compteur registry au moment de la publication
- [ ] Tester les liens en description
- [ ] Vérifier que la vidéo passe sur mobile (sous-titres lisibles)
- [ ] Programmer la publication (jour + heure optimaux)
