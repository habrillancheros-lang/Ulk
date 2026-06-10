---
name: resend-protocol
type: protocol
description: Protocole partagé Resend — envoi email transactionnel + broadcasts + webhooks. Cascade CLI > Skills > MCP, garde-fous obligatoires (whoami → doctor → dry-run → confirmation) avant tout envoi réel.
---

# Resend Protocol

> Source : https://resend.com · CLI https://github.com/resend/resend-cli (MIT) · Skills https://github.com/resend/resend-skills (MIT) · MCP https://github.com/resend/resend-mcp (MIT) · Plugin officiel Anthropic https://claude.com/plugins/resend (mai 2026).

## Quand l'invoquer

Dès qu'un agent doit :

- envoyer un email transactionnel (alertes, rapports, notifications, confirmations)
- planifier ou expédier un broadcast (newsletter, annonce produit)
- gérer une boîte de réception agent (Resend Inbound, agent-email-inbox)
- vérifier un domaine, lister/créer des contacts, écouter des webhooks

Agents primaires : **brigitte (24)**.
Hints secondaires : **routine (53)** digests planifiés · **picsou (56)** alertes coût · **ci-guard (54)** notifications CI · **ed209 (52)** notifications sécurité critiques · **obiwan (61)** rapports produit · **lovecraft (47)** capture emails entrants → vault.

## Cascade canonique : CLI → Skills → MCP

Conforme à la règle ulk *« CLI available → use it (0 tokens). No CLI + MCP configured → use MCP. »* (cf. `cli-tools-protocol.md`).

| Niveau | Outil | Couverture | Coût contexte |
|--------|-------|-----------|---------------|
| **1. CLI native** | `resend` (registry, priority `recommended`) | emails send + webhooks (CRUD + listen) + doctor ; domains/contacts/broadcasts/templates partiels | 0 token (sortie capturée) |
| **2. Skill `resend-cli`** | `resend/resend-skills#resend-cli` | Guide les agents pour scripter la CLI proprement (idempotence, dry-run, erreurs) | ~2K tokens (chargement skill) |
| **3. Skill `resend`** | `resend/resend-skills#resend` | SDK + couverture API complète quand la CLI ne suffit pas — sans MCP | ~3K tokens |
| **4. MCP `resend-mcp` / plugin Anthropic** | `claude plugin install resend@claude-plugins-official` | API complète + Inbound (templates, segments, topics, contact properties, API keys, webhooks) | **+25-30 tools sur `tools/list`** → cache write significatif (mitiger avec `--with-caveman-shrink`) |

**Règle** : épuiser le niveau 1 avant le 2, et ainsi de suite. Le MCP n'est activé que si l'utilisateur l'a explicitement opté in.

## Garde-fous obligatoires (avant tout envoi réel)

L'envoi d'email est **destructif et observable de l'extérieur** (cf. règle ulk *« actions visibles aux autres »* dans le system prompt). Toujours respecter cette séquence :

1. **Authentification** — vérifier `RESEND_API_KEY` (env) ou exécuter `resend login`. Si absent : ne pas générer l'email, prévenir l'utilisateur.
2. **`resend whoami`** — confirme l'identité du workspace Resend actif (évite les envois cross-projet façon Vercel scope).
3. **`resend doctor`** — diagnostic env (domaine vérifié, DNS, quota). Bloquer si rouge.
4. **Dry-run / preview** — `resend emails send --dry-run` (si supporté par la version) OU générer le payload JSON dans `.ulk-reports/resend-preview-<ts>.json` et le présenter à l'utilisateur.
5. **Confirmation explicite** — `AskUserQuestion` avec les destinataires (count exact, premier + dernier), sujet, expéditeur. **Jamais** d'envoi automatique en boucle ou sans interaction.
6. **Envoi unitaire avant batch** — pour les broadcasts, envoyer un test à `SENDER_EMAIL_ADDRESS` (env) avant le batch complet.
7. **Logger** dans `.ulk-reports/resend-log.jsonl` (timestamp, agent, action, count, message_id). Permet l'audit et la non-régression.

### Interdictions strictes

- ❌ **Jamais** d'envoi en boucle automatique sans whitelist d'emails (`.ulk/config.json#resend.whitelist`).
- ❌ **Jamais** d'envoi à une liste de contacts > 10 destinataires sans confirmation explicite, même via broadcast.
- ❌ **Jamais** envoyer depuis un domaine non vérifié (`resend doctor` bloque).
- ❌ **Jamais** logger le contenu HTML/text de l'email dans `.ulk-reports/` (PII potentiel) — uniquement métadonnées (`from`, `to[count]`, `subject`, `message_id`).
- ❌ **Jamais** réutiliser une `RESEND_API_KEY` de prod en dev (séparer `resend.test.key` / `resend.prod.key`).

## Authentification

```bash
# Méthode 1 : login interactif (stocke un token local)
resend login

# Méthode 2 : env var (préféré en CI / hooks)
export RESEND_API_KEY="re_xxxxxxxxx"

# Optionnel — défauts confortables
export SENDER_EMAIL_ADDRESS="bot@yourdomain.com"
export REPLY_TO_EMAIL_ADDRESSES="support@yourdomain.com"

# Vérification
resend whoami
resend doctor
```

Pour récupérer / créer une clé : https://resend.com/api-keys

## Examples canoniques

### Niveau 1 — CLI (cas le plus fréquent)

```bash
# Envoi transactionnel simple (préféré pour 80% des cas)
resend emails send \
  --from "Team <team@yourdomain.com>" \
  --to "user@example.com" \
  --subject "Update on your project" \
  --html "<p>Bonjour,</p><p>Voici le récap…</p>"

# Écoute de webhooks en local (dev)
resend webhooks listen --forward-to http://localhost:3000/webhooks/resend

# Liste broadcasts récents (audit)
resend broadcasts list --limit 5
```

### Niveau 2 — Skill `resend-cli` (script complexe)

L'agent charge la skill pour obtenir les patterns idempotents (déduplication via `idempotency_key`, gestion des erreurs HTTP, retry exponentiel, segmentation broadcast).

### Niveau 3 — Skill `resend` (SDK Node/Python)

Quand la CLI ne couvre pas le cas (création d'un segment dynamique, gestion fine de templates, API keys rotation). L'agent génère un script ad-hoc utilisant le SDK officiel sans nécessiter le MCP.

### Niveau 4 — MCP `resend-mcp` (couverture complète)

```bash
# Installation explicite (opt-in)
claude plugin install resend@claude-plugins-official
```

Active la couverture API complète (~25-30 tools). **Activer uniquement** si l'agent en a vraiment besoin (Inbound, templates, segments, contact properties). Coût cache write significatif — coupler avec `./install.sh --with-caveman-shrink` pour atténuer.

## Templates (React Email)

Pour générer un email HTML responsif et cross-clients :

1. Charger la skill `react-email` (`framework/skills-sources.json#react-email`)
2. Composer le template en React (`Email.tsx`) — composants `<Heading>`, `<Text>`, `<Button>`, `<Hr>`
3. Compiler : `npx react-email export` → HTML + texte brut auto-générés
4. Envoyer via `resend emails send --html @./out/email.html --text @./out/email.txt`

Stark (58) et Agathe (60) peuvent contribuer aux templates pour conformité design system (couleurs, typo, tone) — voir `_shared/design-source-protocol.md`.

## Inbound (agent-email-inbox)

Pour qu'un agent reçoive des emails :

1. Provisionner une adresse Resend Inbound (`resend.com/inbound`)
2. Charger la skill `agent-email-inbox` (`framework/skills-sources.json#agent-email-inbox`)
3. Configurer le webhook → endpoint local (route HTTP qui écrit dans `docs/_memory/inbound/` ou `.ulk-reports/inbox.jsonl`)
4. Lovecraft (47) peut consommer l'inbox pour la capture mémoire automatique
5. Routine (53) peut planifier le check d'inbox (digest quotidien)

## Conformité & deliverability

Avant chaque envoi de broadcast ou template récurrent :

- Charger la skill `email-best-practices` (`framework/skills-sources.json#email-best-practices`)
- Vérifier : SPF, DKIM, DMARC du domaine (`resend doctor`)
- Inclure : header `List-Unsubscribe`, lien unsubscribe one-click, identification claire de l'expéditeur
- Tester deliverability avant batch : envoi unitaire vers Gmail/Outlook + vérification spam folder
- Pour audit conformité GDPR/CCPA : déléguer à ed209 (52)

## Activation dans ulk

| Composant | Activation |
|-----------|-----------|
| CLI `resend` | Auto via `ulk install-deps` (priority `recommended`). Manuel : `brew install resend/cli/resend` ou `npm i -g resend-cli` |
| Skills (registry) | `ulk skills update` — fetch les 5 skills `resend/resend-skills` |
| Plugin officiel Anthropic (MCP + skills bundle) | `claude plugin install resend@claude-plugins-official` — opt-in explicite, ajoute le MCP |

## Fallback dégradé

Si **aucun** des niveaux 1-4 n'est disponible (offline, pas de clé, environnement contraint) :

- Générer le contenu de l'email en **Markdown** dans `docs/communications/<ts>-<slug>.md`
- Inclure les destinataires en frontmatter (`to:`, `cc:`, `subject:`, `from:`)
- Présenter à l'utilisateur pour envoi manuel
- **Ne jamais** essayer d'envoyer via `mail`, `sendmail`, `smtplib` ou SMTP brut (configuration cassée, deliverability nulle, risque spam)

## Changelog

- **2026-06-09** — Mise à jour roster post-archivage : agent primaire = brigitte (24) ; hints routine/picsou/ci-guard/ed209/obiwan/lovecraft.
- **2026-05-28** — Création du protocole. Cascade CLI > Skills > MCP officialisée. Garde-fous (whoami → doctor → dry-run → confirmation) rendus obligatoires.
