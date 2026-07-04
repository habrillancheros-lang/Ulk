# routines-protocol.md — Patterns pour Claude Code Routines

> Référencé par : `53-routine.md` · `54-ci-guard.md`  
> Docs officielles : `https://code.claude.com/docs/en/routines`

---

## `/loop` natif vs Routines cloud — Table de décision (ULK-208)

> Évaluation : CC 2.1.71 introduit `/loop` pour prompts récurrents.
> **Conclusion : les deux sont complémentaires, pas concurrents.** Routine (53) reste pertinent.

| Critère | `/loop` (intra-session) | Routine cloud (53) |
|---------|------------------------|--------------------|
| Infra | Machine locale + session CC active | Anthropic cloud, sans machine locale |
| Trigger | Timer dans la session courante | cron / GitHub event / API |
| Durée | Session-only (7j max via CronCreate) | Permanente |
| Supervision | Machine allumée + CC ouvert requis | Zéro supervision |
| Use case | Polling dev, rappels, vérifications locales | Audits récurrents, CI-fix, checkpoints nocturnes |
| Implémentation ulk | `CronCreate` tool, `ScheduleWakeup` | `53-routine.md` → `claude.ai/routines` |

### Règle de choix

```
/loop / CronCreate  → tâche utile PENDANT qu'on travaille (je suis là)
Routine cloud (53)  → tâche utile QUAND je ne suis PAS là
```

### Exemples concrets

| Tâche | Outil recommandé |
|-------|-----------------|
| "Rappelle-moi dans 2 semaines de vérifier X" | `CronCreate` (session) |
| "Audit sargeras chaque lundi 9h" | Routine cloud (53) |
| "Vérifier toutes les 5min si le build passe" | `/loop` natif |
| "CI échoue → robocop corrige automatiquement" | Routine cloud — GitHub trigger |
| "Checkpoint quotidien 18h" | Routine cloud (53) |

---

## Qu'est-ce qu'une Routine ?

Une Routine est une session Claude Code cloud autonome avec :
- **Infra Anthropic** — tourne sans machine locale
- **Pas d'approbation humaine** — zéro prompt interactif
- **3 types de trigger** : Schedule · API · GitHub event
- **Branches `claude/`-préfixées** par défaut (ou unrestricted si configuré)

---

## Contrainte fondamentale : Self-Containment

Le prompt d'une routine doit être **entièrement auto-suffisant**. Contrairement à une session interactive, la routine ne peut pas poser de questions.

### Checklist prompt auto-suffisant

```
[ ] Objectif explicite (ce que Claude doit accomplir)
[ ] Critères de succès mesurables (comment sait-on que c'est réussi ?)
[ ] Périmètre défini (quels fichiers, branches, repos ?)
[ ] Limites claires (ce que Claude NE doit PAS faire)
[ ] Gestion des cas limites (que faire si rien à faire ?)
[ ] Naming de branches (claude/<routine-name>-<YYYY-MM-DD>)
[ ] Comportement en cas d'erreur (continuer, ignorer, ouvrir issue ?)
```

---

## Templates de prompts par type de routine

### Template Schedule (audit/maintenance)

```
Tu es <NOM_AGENT> dans le projet <NOM_PROJET>.

OBJECTIF : <action précise>

PÉRIMÈTRE :
- Fichiers : <glob patterns>
- Branche source : <branch>
- Branche de travail : claude/<routine-name>-$(date +%Y-%m-%d)

ÉTAPES :
1. <étape 1>
2. <étape 2>
3. <étape 3>

SUCCÈS = <critère mesurable>

SI RIEN À FAIRE : Écrire "Rien à faire — <raison>" dans docs/routines/<routine-name>-log.md et terminer.

LIMITES ABSOLUES :
- Ne pas modifier main/master directement
- Ne pas supprimer de fichiers sans backup
- Ne pas ouvrir plus de <N> PRs par run
```

### Template GitHub Trigger (réaction à événement)

```
Tu es <NOM_AGENT> réagissant à un événement GitHub.

ÉVÉNEMENT : <type> sur <repo>
CONTEXTE : {{text}} (injecté par le trigger)

OBJECTIF : <action précise liée à l'événement>

RECONNAISSANCE :
1. Lire le contexte de l'événement
2. Identifier les fichiers impactés
3. Vérifier l'état actuel du repo

ACTION :
<instructions précises>

SORTIE ATTENDUE :
- Si action nécessaire : <output attendu>
- Si pas d'action : laisser un commentaire "No action needed — <raison>"

LIMITES :
- Une seule PR par événement
- Ne jamais force-push
- Branches : claude/<event-type>-<timestamp>
```

### Template API Trigger (pipeline CI/CD)

```
Tu es <NOM_AGENT> déclenché par un appel API.

CONTEXTE INJECTÉ : {{text}}
(Contient : <description de ce que text va contenir>)

OBJECTIF : <action précise>

ÉTAPES :
1. Parser le contexte injecté
2. <étape métier>
3. <étape métier>
4. Reporter le résultat

SUCCÈS = <critère>
ÉCHEC = <critère> → ouvrir issue avec label "routine-failure"

SORTIE :
- Fichier log : docs/routines/<nom>-<timestamp>.md
- (optionnel) PR draft avec les changements
- (optionnel) Commentaire sur issue/PR concernée
```

---

## Mapping Agents ULK → Trigger optimal

| Agent ULK | Trigger | Fréquence/Event | Notes |
|-----------|---------|-----------------|-------|
| `godspeed` (00) | Schedule | Weekly + GitHub push | Diagnostic projet |
| `2b3` (08) | Schedule | Daily 18h | Checkpoint automatique |
| `robocop` (11) | GitHub | `check_run.completed` (failed) | CI auto-fix |
| `strange` (16) | GitHub | `pull_request.closed` (merged) | Reverse doc post-merge |
| `shuri` (01) mode=sync | GitHub | `pull_request.closed` (merged) | CLAUDE.md sync |
| `sargeras` (45) | Schedule | Weekly Monday 9h | Audit 10-axes |
| `vision` (05) mode=audit | Schedule | Weekly | Code quality |
| `lovecraft` (47) memory | Schedule | Daily 8h | Memory loop |
| `ci-guard` (54) | GitHub | `check_suite.completed` (failed) | Corrèle + ouvre PR |
| `ed209` (52) | Schedule | Monthly | Security audit |

---

## Idempotence

Les routines peuvent être déclenchées plusieurs fois. Écrire des prompts idempotents :

```
# Pattern idempotent
SI branche claude/<nom> existe déjà :
  - Mettre à jour la branche existante (pas de doublon)
  - Ne pas créer de PR si une PR ouverte existe déjà pour cette branche

# Anti-pattern
❌ Créer une nouvelle branche à chaque run sans vérification
✅ Vérifier git branch -r | grep "claude/<nom>" avant de créer
```

---

## Gestion du `text` (API trigger)

Le champ `text` du POST `/fire` est **appendé comme user turn** au prompt. Il permet d'injecter du contexte dynamique :

```bash
# Exemple : alert monitoring
curl -X POST <url> -d '{"text": "Error rate > 5% since 14:32 UTC. Service: api-gateway. Last deploy: abc1234."}'

# Le prompt reçoit en contexte supplémentaire :
# "Error rate > 5% since 14:32 UTC. Service: api-gateway. Last deploy: abc1234."
```

**Pattern recommandé dans le prompt** :

```
CONTEXTE DYNAMIQUE (si présent) :
Le contexte additionnel injecté est disponible comme dernier message utilisateur.
Parser ce contexte pour extraire : <champs attendus>.
Si absent : utiliser les valeurs par défaut.
```

---

## Sécurité et périmètre

- Routines héritent des droits GitHub du compte utilisateur
- Commits/PRs apparaissent **sous l'identité de l'utilisateur**
- **Limiter les connectors** au strict nécessaire
- **Unrestricted branch push** : activer seulement si requis

---

## Trigger handlers Managed Agents (ROUT-MA-002)

Pour les agents portés sur Managed Agents (`framework/managed-agents/orchestrators/`), utiliser
les templates de trigger plutôt que les Routines Claude Code :

| Template | Usage | Déploiement |
|----------|-------|-------------|
| `framework/managed-agents/triggers/cron-daily.ts` | Schedule récurrent (cron) | Vercel Cron / AWS Lambda + EventBridge |
| `framework/managed-agents/triggers/webhook-github.ts` | Événement GitHub (check_run, PR…) | Vercel Function / AWS Lambda + API Gateway |

**Prérequis communs :**
- `ANTHROPIC_API_KEY` en variable d'environnement
- `ULK_IDS_JSON` — contenu de `.ulk/managed-agents/ids.json` (JSON ou base64)
- `GITHUB_WEBHOOK_SECRET` — pour `webhook-github.ts` uniquement

**Copier → adapter → déployer :**
```bash
cp framework/managed-agents/triggers/cron-daily.ts api/routines/my-routine.ts
# Modifier AGENT_NAME, PROMPT, CRON_SCHEDULE
vercel deploy
```

Voir `_shared/managed-agents-protocol.md` pour la checklist de portage complète.

---

## Routine sur Vibe (ROUT-VIBE-001) — alternative souveraine

Pour les tâches **non-critiques** (veille, rapports, classification), le mode
programmatique de Mistral Vibe est une alternative souveraine aux Managed Agents —
coût ~0 sur les modèles Mistral, données hors périmètre Anthropic/OpenAI :

```bash
# cron → vibe -p → parse JSON
OUT=$(timeout 600 vibe -p "<prompt>" --output json --trust --max-turns 10 --max-price 0.50)
echo "$OUT" | jq -r '.[] | select(.role=="assistant") | .content' | tail -1
```

Règles (voir `_shared/vibe-protocol.md` § Mode programmatique) :
- **Toujours** borner : `--max-turns` + `--max-price` + `timeout(1)` shell —
  une clé API morte fait pendre `vibe -p` (retry/backoff 720s, pas de fail-fast).
- `--trust` obligatoire sinon aucun contexte projet (échec silencieux).
- `--auto-approve` si la routine exécute du bash hors allowlist.
- Réserver aux tâches non-critiques : tool calling moins mature que Claude Code.

---

## Migration vers Managed Agents (ROUT-MA-003)

Les routines Claude Code locales (CC Routine, `/schedule`) des agents portés en Managed Agents
sont remplacées par des triggers spécialisés dans `framework/managed-agents/triggers/routines/`.

### Flag `routines.local: true` (rétrocompatibilité)

Pour les agents qui doivent conserver leur routine CC locale en parallèle du trigger MA,
ajouter `routines.local: true` dans `.ulk/config.json` :

```json
{
  "managed-agents": {
    "agents": {
      "sargeras": { "routines.local": false },
      "ed209":    { "routines.local": false },
      "lovecraft": { "routines.local": false },
      "2b3":      { "routines.local": false },
      "ci-guard": { "routines.local": false }
    }
  }
}
```

`routines.local: false` (défaut) — la routine CC locale est désactivée, le trigger MA prend le relai.
`routines.local: true` — les deux coexistent (CC Routine locale + trigger MA).

### Tableau de mapping — Agent → Trigger → Schedule → Env vars

| Agent | Trigger file | Schedule (cron UTC) | Env vars spécifiques |
|-------|-------------|---------------------|----------------------|
| `sargeras` (45) | `triggers/routines/sargeras-weekly.ts` | `0 9 * * 1` (lundi 9h) | `SARGERAS_REPO`, `SARGERAS_BRANCH` |
| `ed209` (52) | `triggers/routines/ed209-monthly.ts` | `0 3 1 * *` (1er du mois 3h) | `ED209_REPO`, `ED209_BRANCH`, `ED209_SCOPE` |
| `lovecraft` (47) | `triggers/routines/lovecraft-daily.ts` | `0 8 * * *` (quotidien 8h) | `MEMORY_STORE_ID`, `LOVECRAFT_MEMORY_MD` |
| `2b3` (08) | `triggers/routines/2b3-daily.ts` | `0 18 * * *` (quotidien 18h) | `GH_TOKEN`, `CHECKPOINT_BRANCH`, `CHECKPOINT_REPO` |
| `ci-guard` (54) | `triggers/routines/ci-guard-on-failure.ts` | webhook `check_suite.completed` | `GITHUB_WEBHOOK_SECRET`, `GH_TOKEN`, `CI_GUARD_BASE_BRANCH` |

Env vars communes à tous : `ANTHROPIC_API_KEY` + `ULK_IDS_JSON`.

### Instructions de déploiement

**Vercel (recommandé pour sargeras, ed209, lovecraft, 2b3) :**

```bash
# 1. Copier le trigger dans votre projet
cp framework/managed-agents/triggers/routines/sargeras-weekly.ts api/routines/sargeras-weekly.ts

# 2. Set les env vars
vercel env add ANTHROPIC_API_KEY
vercel env add ULK_IDS_JSON          # contenu de .ulk/managed-agents/ids.json
vercel env add SARGERAS_REPO         # ex: https://github.com/org/repo

# 3. Ajouter dans vercel.json
# { "crons": [{ "path": "/api/routines/sargeras-weekly", "schedule": "0 9 * * 1" }] }

# 4. Déployer
vercel deploy
```

**Vercel + GitHub Webhook (ci-guard) :**

```bash
# 1. Copier le trigger
cp framework/managed-agents/triggers/routines/ci-guard-on-failure.ts api/routines/ci-guard-on-failure.ts

# 2. Set les env vars
vercel env add ANTHROPIC_API_KEY
vercel env add ULK_IDS_JSON
vercel env add GITHUB_WEBHOOK_SECRET  # générer avec: openssl rand -hex 32
vercel env add GH_TOKEN               # token GitHub avec scope repo

# 3. Déployer
vercel deploy

# 4. Configurer le webhook GitHub
# → Settings → Webhooks → Add webhook
#   URL     : https://<your-domain>/api/routines/ci-guard-on-failure
#   Content : application/json
#   Secret  : valeur de GITHUB_WEBHOOK_SECRET
#   Events  : "Check suites"
```

**AWS Lambda + EventBridge (alternative) :**

```bash
# Déployer avec le handler lambdaHandler exporté
# Schedule EventBridge : cron(0 9 ? * MON *) pour sargeras-weekly
# API Gateway pour ci-guard-on-failure (webhook)
```

---

## Vérification avant déploiement

```bash
# Tester le prompt en session interactive avant de créer la routine
# 1. Ouvrir une session Claude Code
# 2. Coller le prompt exact
# 3. Vérifier le comportement sur un repo test
# 4. Uniquement si OK → déployer le trigger
```
