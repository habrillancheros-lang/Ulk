---
titre: "Script vidéo — démo complète d'ulk"
type: video-script
date: 2026-04-25
auteur: math.drouet
duree_cible: 25-30 min
format: tutorial / live coding
projet_demo: "Instagram → Astro blog"
livrables:
  - video MP4 1080p
  - chapitres YouTube
  - thumbnail
sources:
  - /Users/izo/Dev/Docs/Ulk/CLAUDE.md
  - /Users/izo/Dev/Docs/Ulk/framework/agents/registry.json
  - /Users/izo/Dev/Docs/Ulk/framework/agents/frontend/58-stark.md
---

# Script vidéo — démo complète d'ulk

## Brief

Démonstration de bout en bout : **un seul prompt de départ**, de zéro à un produit déployé. Use case : *« un outil qui transforme un compte Instagram en blog Astro »*.

Objectif explicite : montrer **toute la puissance du framework**. Chaque grande famille d'agents passe à l'écran (orchestration, diagnostic, engineering, design, doc, code, checkpoint, audit, sécu, coût, contexte, mémoire, routine).

## Pourquoi ce projet de démo

- Brief réaliste, ambitieux mais réalisable.
- Touche au **scraping** (Instagram), au **statique** (Astro), au **design** (mise en forme du contenu visuel), au **déploiement** (Vercel/Netlify), aux **coûts cloud**.
- Justifie l'appel à **Stark (58)** — nouvel agent designer-en-chef ajouté en avril 2026 — pour produire un design system à partir de l'identité visuelle du compte Instagram.
- Permet d'enchaîner naturellement les 3 use cases (from-scratch → audit du résultat → routine quotidienne pour J+1).

## Cible

Tous : dev avancés, débutants Claude, tech leads. Le rythme accélère sur les briques évidentes et ralentit sur les agents.

## Avertissement légal à montrer brièvement

Instagram interdit le scraping non autorisé (cf. Terms). Pour la démo, utiliser :

- soit son **propre compte** (à fortiori en mode Creator qui expose une API officielle limitée),
- soit un compte de test public consenti,
- soit l'API officielle Meta Graph (recommandée pour la prod).

À mentionner à l'écran. La démo n'encourage pas le scraping non autorisé.

## Matériel à préparer

- Terminal full screen, police 18+.
- Repo vide `~/projets/insta-to-astro/`.
- Clé API Anthropic dans le keychain.
- Compte Vercel + GitHub configurés.
- Compte Instagram (perso ou test) prêt — un access token Meta Graph ou la lib `instaloader` à dispo.
- ulk déjà cloné mais **pas encore installé** pour montrer l'installation.
- Claude Code installé.
- OBS configuré.

## Chapitres (à publier en description YouTube)

| Timecode | Chapitre |
|---|---|
| 00:00 | Intro — un seul prompt |
| 01:30 | Installer ulk (1 commande) |
| 02:30 | Le prompt unique |
| 04:00 | Bruce : routage |
| 05:00 | Godspeed : diagnostic |
| 06:00 | Tony : stack + archi |
| 09:00 | Stark : design system depuis Instagram |
| 13:00 | Shuri : spec + todo |
| 15:00 | project-decomposer : 12 prompts auto-suffisants |
| 16:30 | Implémentation guidée |
| 20:00 | 2b3 : checkpoint propre |
| 21:00 | Sargeras : audit avant prod |
| 22:30 | Killbill : audit coûts |
| 23:30 | Xavier + déploiement Vercel |
| 25:00 | Routine 53 : cloud routines automatiques |
| 26:30 | J+1 : Lovecraft surface la mémoire |
| 28:00 | Récap — qui a fait quoi |

---

## Scène 1 — Intro (00:00 → 01:30)

**Caméra** : visage cadré, plan poitrine.

**Voix off** :

> « Un seul prompt. Aucun brief écrit. Aucune préparation. Je tape une phrase à Claude Code, ulk s'occupe du reste, et à la fin de la vidéo on a un blog Astro déployé en prod qui transforme un compte Instagram en site statique. 86 agents disponibles, design system généré automatiquement, audit sécu, contrôle des coûts, vérification de contexte, mémoire qui survit à la prochaine session. Démonstration. »

**Capture d'écran** : `framework/agents/registry.json` ouvert, scrollable. Surligner `count: 86`.

**Texte à l'écran** : `ulk · 86 agents · 1 seul prompt · Instagram → Astro blog en prod`.

---

## Scène 2 — Installer ulk (01:30 → 02:30)

**Terminal** :

```bash
cd ~/projets/ulk
./install.sh --check
./install.sh
```

**Voix off** :

> « `--check` vérifie ce qui est déjà en place. `./install.sh` copie les agents dans `~/.claude/agents/`, les commandes dans `~/.claude/commands/`, et les skills tierces dans `~/.claude/skills/`. La CLI Go native est en beta dans `framework/cli/` (phases 0-2 livrées). À terme, ce sera `brew install izo/tap/ulk`. Pour l'instant, bash. »

**Capture** : sortie de `./install.sh` jusqu'à `✓ ulk installé`.

**Insert texte** : `~/.claude/agents/ — 86 agents disponibles`.

---

## Scène 3 — Le prompt unique (02:30 → 04:00)

**Terminal** :

```bash
mkdir -p ~/projets/insta-to-astro && cd $_
claude
```

**Dans Claude — un seul prompt, pas de pré-brief** :

```
/ulk:bruce je veux construire un outil qui transforme un compte Instagram
en blog Astro déployable. Brief, archi, design system depuis le visuel
du compte, code, audit, déploiement Vercel. Tu pilotes tout.
```

**Voix off** :

> « Une phrase. Bruce reçoit, Bruce répartit. Pas de questionnaire de cadrage en amont — c'est ulk qui me posera les bonnes questions au bon moment, agent par agent. »

**Insert texte** : `1 prompt → 86 agents disponibles`.

---

## Scène 4 — Bruce : routage (04:00 → 05:00)

**Voix off** :

> « Bruce commence par invoquer Godspeed pour le diagnostic — repo vide. Puis il dresse le plan de bataille. »

**Capture** : sortie de Bruce :

```
[Godspeed] repo vide, projet from-scratch détecté
[Bruce] plan d'action :
  1. Tony (50)            — stack + archi + timing
  2. Stark (58)           — design system depuis Instagram
  3. Shuri (01)           — spec + todo + sync
  4. project-decomposer   — 12 prompts auto-suffisants
  5. implémentation
  6. 2b3 (08)             — checkpoint propre
  7. Sargeras (45)        — audit avant prod
  8. Killbill (56)        — audit coûts
  9. Xavier (57)          — vérif comptes
  10. déploiement Vercel
  11. Routine (53)        — programmer routines cloud
Confirmer ? [Y/n]
```

**Voix off** :

> « Onze étapes. Je valide. »

**Insert texte** : `Bruce → Godspeed → Tony → Stark → Shuri → ...`

---

## Scène 5 — Godspeed : diagnostic (05:00 → 06:00)

**Voix off** :

> « Godspeed scanne ce qui existe — rien. Mais il vérifie aussi le contexte de travail : machine, comptes connectés, CLI disponibles. »

**Capture** :

```
[Godspeed]
Repo            : /Users/math/projets/insta-to-astro (vide)
Stack détectée  : aucune
CLIs OK         : gh ✓, vercel ✓, node 20 ✓, claude ✓
CLI manquants   : netlify, neonctl (non bloquants pour ce projet)
Skills locales  : context-audit ✓, figma-* ✓, swift-* ✓, flutter-* ✓
LLM local       : ollama gemma3:1b ✓ (apfel non installé)
Mémoire vault   : aucun fichier docs/_memory/
```

**Voix off** :

> « ollama est dispo, donc 2b3 utilisera le LLM local pour les commit messages. Zéro token Claude sur ces micro-tâches. »

**Insert texte** : `Godspeed (00) — modèle Sonnet — diagnostic en 8 sec`

---

## Scène 6 — Tony : stack + archi (06:00 → 09:00)

**Voix off** :

> « Tony, l'engineer-in-chief, pose un questionnaire court. »

**Capture** : Tony pose les questions :

- Volume de posts attendu (10, 100, 1000, 10000+) ?
- Source : API officielle Meta Graph ou lib `instaloader` ?
- Régénération : à la demande, scheduled, ou en temps réel ?
- Hosting des images : Instagram CDN, Vercel, Cloudflare R2 ?
- Multi-comptes ou single-account ?

**Réponses tapées en direct à l'écran** :

> *« 500 posts max. API Meta Graph. Scheduled daily. Vercel pour les images aussi. Single-account pour la v1. »*

**Capture** : Tony recommande :

```
Stack
  - Astro 5 (statique, mode SSG, content collections)
  - TypeScript strict
  - @astrojs/image pour optimisation
  - meta-graph-api (officielle, free tier 200 req/h)
  - tailwind v4 (Stark imposera ses tokens)

Archi
  monorepo simple, 1 app
  src/
    integrations/instagram/    # client API Meta Graph
    content/posts/             # markdown auto-générés
    pages/                     # routing Astro
    components/                # design Stark
  scripts/
    sync.ts                    # cron : Insta → markdown
  .github/workflows/
    sync.yml                   # cron daily 06:00 UTC

Timing
  Phase 1 (intégration Insta + cron sync)     — 0.5 jour
  Phase 2 (design system Stark + components)  — 0.5 jour
  Phase 3 (pages Astro + routing)             — 0.5 jour
  Phase 4 (déploiement + monitoring)          — 0.5 jour
  Total                                        — 2 jours dev solo

Handoff : Stark (58) pour le design.
```

**Voix off** :

> « Tony connaît Astro, connaît la limite de l'API Meta. Et il sait qu'il doit passer la main à Stark avant Shuri — parce que la doc va dépendre du design system. »

**Insert texte** : `Tony (50) → handoff → Stark (58)`

---

## Scène 7 — Stark : design system depuis Instagram (09:00 → 13:00)

**Voix off** :

> « Stark, ajouté en avril 2026, c'est le designer en chef. Il transforme un brief de marque, une URL, des screenshots ou un compte Instagram en système de design complet. Pile ce qu'il nous faut : extraire l'identité visuelle du compte source. »

**Capture** : invocation automatique :

```
[Stark]
Source acceptée : URL Instagram, screenshots, brand brief
Quelle source pour @<compte> ?
> URL : instagram.com/le-compte-de-demo/
> Mode : audit visuel + extraction
```

**Voix off** :

> « Stark s'appuie sur la skill Hue, bundlée dans ulk. Hue génère un design language complet. »

**Capture** : Stark produit `design-model.yaml` :

```yaml
brand_voice: warm, instagram-native, mobile-first
palette:
  primary: "#E4405F"   # rose Instagram extrait du gradient le plus présent
  accent:  "#F77737"
  surface: "#FAFAFA"
  ink:     "#262626"
typography:
  display: "Söhne, system-ui"
  body:    "Inter, system-ui"
  scale:   "1.250 — major third"
spacing:
  base: 4
  scale: [4, 8, 12, 16, 24, 32, 48, 64, 96]
radii:
  sm: 8
  md: 12
  lg: 24
components_targets:
  - PostCard
  - PostGrid
  - PostDetail
  - StoryStrip
  - HeaderProfile
  - FooterMinimal
```

**Capture** (split) :

- Gauche : VS Code qui ouvre `design-model.yaml`, `tokens.css`, 6 fichiers `*.preview.html`.
- Droite : navigateur qui affiche les previews HTML des composants.

**Voix off** :

> « 6 composants prévisualisés en HTML statique avant qu'on écrive une ligne de TypeScript. Tokens CSS, variables Tailwind v4, SKILL.md générée pour que Brique (01) puisse les implémenter en composants Astro réels. »

**Insert texte** : `Stark (58) — design system généré · handoff → Shuri (01)`

---

## Scène 8 — Shuri : spec + todo (13:00 → 15:00)

**Voix off** :

> « Shuri reprend Tony et Stark, et produit la doc projet. »

**Capture split** :

- Gauche : Claude qui exécute Shuri.
- Droite : VS Code qui ouvre `docs/spec.md` puis `docs/todo.md` à mesure qu'ils se créent.

**Insert texte** : `spec.md (frontmatter + 9 sections) · todo.md (Backlog · Now · Doing · Done)`

**Capture** de `docs/todo.md` (extrait Now) :

```
## Now
- [ ] #INSTA-01  Setup Astro 5 + content collections
- [ ] #INSTA-02  Client Meta Graph (token + rate-limit)
- [ ] #INSTA-03  Script sync.ts (post → frontmatter md)
- [ ] #INSTA-04  Pipeline images (download → @astrojs/image)
- [ ] #INSTA-05  Composants design (Stark) → Astro
- [ ] #INSTA-06  Pages : index, [slug], rss.xml
- [ ] #INSTA-07  GitHub Action sync daily 06:00 UTC
- [ ] #INSTA-08  README + .env.example
```

**Voix off** :

> « 8 items dans Now, plus Backlog pour la suite. CLAUDE.md et README synchronisés automatiquement. »

---

## Scène 9 — project-decomposer : 12 prompts auto-suffisants (15:00 → 16:30)

**Voix off** :

> « Pour ne pas faire toute l'implémentation à l'écran, je délègue à project-decomposer. Il transforme le todo en 12 prompts Claude Code auto-suffisants. »

**Capture** :

```
/ulk:project-decomposer
```

→ Génère `docs/prompts.md`.

**Voix off** :

> « Chaque prompt fonctionne même sans contexte préalable. Si je fais `/clear` au milieu, le suivant tourne quand même. C'est l'assurance contre la dérive de contexte. »

**Insert texte** : `12 prompts · 1 fichier .md · auto-suffisants`

---

## Scène 10 — Implémentation guidée (16:30 → 20:00)

**Voix off** :

> « Timelapse — j'exécute les 12 prompts. Astro setup, client Meta Graph, sync.ts, composants Stark portés en .astro, pages, GitHub Action. À chaque prompt, sub-agent Explore pour les dépendances lourdes — règle 3 d'hygiène de contexte. »

**Capture timelapse ×6** : code apparaît en accéléré.

**Pause à la fin** :

```bash
npm run sync
npm run build
npm run preview
```

**Capture** : navigateur localhost:4321 → blog Astro fonctionnel, posts du compte Instagram affichés en grid avec le design system Stark.

---

## Scène 11 — 2b3 : checkpoint propre (20:00 → 21:00)

**Voix off** :

> « 2b3 — vérifie le code, met à jour le todo, capture la mémoire, propose un message de commit via ollama. Zéro token Claude pour le commit. »

**Capture** :

```
/ulk:2b3
```

Sortie :

```
✓ tsc strict     — 0 erreur
✓ lint           — 0 violation
✓ tests          — 14/14 passent (vitest)
✓ secrets        — META_GRAPH_TOKEN bien dans .env, pas committé
✓ git status     — propre
✓ docs/todo.md   — Doing → Done : 8 items, Backlog : 6 items
✓ MEMORY.md      — capturé → docs/_memory/architecture/insta-pipeline.md
✓ commit suggéré (ollama gemma3:1b local) :
  "feat(v1): blog Astro depuis compte Insta + design Stark + cron daily"
[Commit ? Y/n]
```

**Voix off** :

> « 14 tests générés en cours de route, c'est le plugin officiel `/feature-dev` qui en a écrit la moitié — ulk délègue, ne réinvente pas. »

---

## Scène 12 — Sargeras : audit avant prod (21:00 → 22:30)

**Voix off** :

> « Sargeras, 10 axes. »

**Capture** :

```
/ulk:sargeras
```

Sortie tronquée :

```
Sécurité       : 92/100  ✓ token Meta dans .env, pas dans le bundle ; CSP headers ✓
Performance    : 88/100  ✓ images optimisées, RSS gzip, build < 4 s pour 500 posts
Architecture   : 90/100
Tests          : 78/100  ⚠️ couverture sur sync.ts à 62 %
Doc            : 95/100  ✓ spec.md, todo.md, README, CLAUDE.md à jour
Code quality   : 85/100
CI/CD          : 80/100  ✓ workflow sync.yml en place ; manque déploiement preview
A11y           : 86/100  ⚠️ alt manquants sur 4 carousels Stories
Coûts cloud    : voir Killbill (56)
Conformité     : voir ED-209 (52)  — Insta TOS rappelée
```

**Voix off** :

> « Trois warnings : couverture sync.ts, deploy preview manquant, alts manquants. Ajoutés au todo Backlog. Pas bloquant pour la prod. »

---

## Scène 13 — Killbill : audit coûts (22:30 → 23:30)

**Voix off** :

> « Killbill audite Vercel, GitHub, Neon — et l'API Meta. »

**Capture** :

```
/ulk:killbill
```

Sortie :

```
Vercel       : ce projet → 0 $ (free tier OK pour 500 posts statiques)
              autres projets : 3 dormants → $42/mois économisables
GitHub       : runners autohostés actifs → $18/mois
Neon         : pas utilisé sur ce projet
Meta Graph   : 200 req/h free → ~24 req/jour pour 1 sync, marge x8

TOTAL gaspillé identifié sur le compte global : $60/mois
[DRY RUN — relancer avec --execute pour killer les dormants]
```

**Voix off** :

> « 60 dollars repérés en 30 secondes. Sur ce projet précis, on est sur du gratuit pur. À l'avenir, ULK-184/185 implémentera le suivi des tokens API Claude eux-mêmes — c'est en backlog. »

---

## Scène 14 — Xavier + déploiement (23:30 → 25:00)

**Voix off** :

> « Xavier vérifie que je suis sur le bon compte avant de pousser. »

**Capture** :

```
/ulk:xavier
```

Sortie :

```
Repo       : insta-to-astro (origin: github.com/izo/insta-to-astro) ✓
GitHub     : izo (compte attendu) ✓
Vercel     : math-drouet (perso, intentionnel pour la démo) ⚠️
Meta Graph : token de test (read-only) ✓
Machine    : MacBook Pro M3 ✓
```

**Terminal** :

```bash
vercel --prod
```

**Capture** : URL Vercel s'ouvre, blog déployé, vraies images du compte Instagram, design Stark.

**Insert texte** : `Déployé en 38 secondes. ~24 min depuis le prompt initial.`

---

## Scène 15 — Routine 53 : cloud routines automatiques (25:00 → 26:30)

**Voix off** :

> « Avant de fermer, je programme les routines cloud. Pas de machine locale nécessaire pour les exécuter, elles tournent dans le cloud Anthropic. »

**Capture** :

```
/ulk:routine
```

Routine propose le bouquet recommandé :

```
[ ] 2b3            daily 18:00     auto-checkpoint si modifs
[ ] godspeed       weekly Mon 08:00 état du projet
[ ] sargeras       weekly Mon 09:00 audit complet
[ ] robocop        check_suite.completed (failed) auto-fix CI rouge
[ ] lovecraft      daily 08:00     surface mémoire
[ ] killbill       monthly 1st     audit coûts
[ ] ed209          monthly 15th    audit sécu
[ ] insta-sync     daily 06:00 UTC GitHub Action (déjà OK)
```

**Voix off** :

> « Je coche tout, validation, c'est en place. À partir de maintenant, le blog se met à jour tout seul tous les jours, et chaque lundi matin j'ai un audit Sargeras dans mes notifs. »

---

## Scène 16 — J+1 : Lovecraft surface la mémoire (26:30 → 28:00)

**Voix off** :

> « Lendemain. Je reprends. Routine matinale : Xavier, surface mémoire Lovecraft, Godspeed pulse. Trois commandes, 30 secondes. »

**Capture** (séquence rapide) :

```
/ulk:xavier
/ulk:lovecraft memory surface
/ulk:godspeed
```

**Capture de la sortie de Lovecraft** :

```
[Lovecraft] Mémoire des sessions précédentes :

📁 architecture
  - Choix : Astro 5 SSG + content collections (vs Next ISR)
    Raison : 500 posts max, statique suffisant, build < 4s
  - Choix : Vercel images plutôt que CDN Insta
    Raison : Insta CDN expire les URLs après ~30 jours

📁 design
  - Stark a extrait le rose Instagram (#E4405F) du gradient le plus présent
  - Tokens CSS dans tokens.css, pas dans Tailwind directement
    (compatibilité Tailwind v4 mode @import)

📁 dette
  - sync.ts couverture à 62 % — todo Backlog #INSTA-09
  - alts manquants 4 carousels Stories — todo Backlog #INSTA-10
```

**Voix off** :

> « 30 secondes. Je connais l'état exact, je connais la dette qui m'attend, je sais quelle décision archi a été prise hier et pourquoi. Je n'ai relu aucun document. »

---

## Scène 17 — Récap (28:00 → 30:00)

**Caméra** : visage.

**Voix off** :

> « Bilan. Un seul prompt initial. 11 agents enchaînés. 1 plugin officiel Anthropic appelé en sous-main. 1 design system généré depuis un compte Instagram. 14 tests écrits. 1 audit de sécurité, 1 audit de coût, 1 vérification de contexte, 1 mémoire persistante. 8 cloud routines programmées pour la suite. Site en prod. Tout ça en 24 minutes de tournage réel — bien moins en accéléré. »

**Insert récap visuel agents utilisés** :

```
Bruce (25)             — orchestrateur principal
Godspeed (00)          — diagnostic initial
Tony (50)              — stack + archi + timing
Stark (58)             — design system depuis Instagram (NOUVEAU)
Shuri (01)             — spec + todo + sync
project-decomposer (35)— 12 prompts auto-suffisants
Brique (01 frontend)   — composants Astro depuis Stark
2b3 (08)               — checkpoint + commit local
Sargeras (45)          — audit 10 axes
Killbill (56)          — audit coûts + Meta Graph rate
Xavier (57)            — vérif comptes
Routine (53)           — programmation cloud routines
Lovecraft (47)         — mémoire J+1
```

**Voix off (fin)** :

> « Le repo est sur izo.github.io/ulk. Six billets de blog détaillent chaque agent et donnent les pour/contre. Lien en description. À bientôt. »

---

## Annexes

### Captures à préparer en avance

- `framework/agents/registry.json` (scrollable, surligner `count: 86`).
- `framework/agents/frontend/58-stark.md` (l'agent Stark, ouvrir au moins 30 sec).
- Sortie type de chaque agent (peut être triché si une vraie exécution est trop longue à filmer).
- Schéma d'archi visuel : Bruce → Godspeed → Tony → Stark → Shuri → project-decomposer → 2b3 → Sargeras → Killbill → Xavier → deploy.
- Visuel des 4 règles d'hygiène.
- Avertissement Instagram TOS (overlay 5 sec à la scène 3).

### Pièges à éviter en tournage

- Ne pas exposer le META_GRAPH_TOKEN.
- Ne jamais filmer un compte Instagram sans consentement explicite.
- Vérifier que les comptes affichés (Vercel, GitHub) sont OK pour public.
- Avoir un fallback si Killbill renvoie un compte vide (capture pré-faite).
- Pour l'agent Stark, valider que la skill Hue est bien installée — sinon `./install.sh --with-hue-skill`.

### Post-prod

- Sous-titres FR (auto + relecture).
- Chapitres YouTube (cf. tableau plus haut).
- Thumbnail : titre `1 prompt → blog Astro depuis Instagram` + capture du diagnostic Bruce + logo Astro + logo Instagram (avec mention « démo »).

### Distribution

- YouTube (chaîne perso).
- LinkedIn (extrait 90 s : la scène Stark est la plus marquante).
- Twitter/X (extrait 30 s : timelapse code + URL Vercel).
- Blog post #5 (use cases) : aligner le use case #1 sur ce projet.
