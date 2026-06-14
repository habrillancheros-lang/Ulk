# Note de synthèse — « Building with Claude on Google Cloud » (Ivan Nardini)

## 1. Identification

| Élément | Détail |
|---|---|
| **Titre** | Building with Claude on Google Cloud |
| **Intervenant** | Ivan Nardini |
| **Fonction** | Developer Relations Engineer (AI/ML), Google Cloud |
| **Événement** | Code w/ Claude 2026 (conférence développeurs d'Anthropic), enregistré à San Francisco ; session aussi tenue à Londres le 19 mai 2026, 16h05–16h35 |
| **Format** | Live build : de zéro à déployé en trente minutes, app de feedback couvrant cinq rôles et tout le cycle de vie logiciel, avec sub-agents, MCP servers et skills custom |
| **Vidéo** | youtube.com/watch?v=l8fxVYIP4HQ |
| **Page session** | claude.com/code-with-claude/session/ldn-building-with-claude-on-google-cloud |

Profil d'Ivan Nardini : AI/ML DevRel Engineer chez Google Cloud, aide les développeurs à construire des applications IA/ML sur Vertex AI. Comptes GitHub : `inardini` / `IvanNardini` ; blog Medium `ivnardini`.

---

## 2. Thèse de la présentation

Deux messages :
1. **Claude Code** (l'agent de codage d'Anthropic) couvre tout le cycle de développement — prototypage, implémentation, sécurité, déploiement, analytique.
2. **Claude tourne nativement sur Google Cloud** (via Vertex AI), de façon « frictionless », et GCP héberge aussi l'application produite.

Le fil narratif : un seul développeur, assisté par Claude Code, joue successivement **cinq rôles** d'une équipe produit pour livrer une app de feedback.

---

## 3. Le fil conducteur : 5 rôles

1. **Product Manager** — dessine une idée à la main, demande à Claude de la transformer en wireframe, poussé en PR sur GitHub (alors que « le PM ne sait pas utiliser Git »).
2. **UI/UX Engineer** — convertit le wireframe en interface de production (4 pages : landing → page de remerciement + dashboard), via le **plan mode** de Claude Code.
3. **Software Engineer** — conçoit l'architecture back-end et la déploie en parallèle via des **sub-agents** (API / pipeline d'ingestion / dashboard), avec pipeline CI/CD.
4. **Security Engineer** — lance une revue de sécurité (validation d'input, principe de moindre privilège sur le *service account*), correction automatique, puis promotion en production.
5. **Data/PM** — analyse les données collectées (temps de réponse, scores) dans BigQuery et restitue un dashboard Looker.

---

## 4. Claude sur Google Cloud : arguments avancés

Selon la présentation :
- **Paiement au token**, sans plafond de messages.
- **Provisioned throughput** disponible pour la capacité en production.
- **Pas de gestion de clé API** : accès aux modèles depuis un projet GCP dédié.
- **Données isolées dans le projet** (politiques propres).
- **Multi-région / endpoints globaux** pour la haute disponibilité.
- Setup le plus simple : **Application Default Credentials** + assistant qui détecte projet, région et modèles disponibles.

*(Ces points sont cohérents avec le fonctionnement de Claude sur Vertex AI ; ce sont des arguments commerciaux de l'intervenant, non une évaluation indépendante.)*

---

## 5. Briques techniques utilisées — vérifiées

### Composants Claude Code
- **Plan mode** : Claude réfléchit et propose un plan avant de coder.
- **Sub-agents** : parallélisation de tâches (un agent par composant).
- **Skills** : compétences `SKILL.md` réutilisables.
- **MCP servers** : connexion à des sources externes.
- **Plugins** : ici, une revue de sécurité custom.
- **CLAUDE.md** : fichier de contexte/rôle.

### Produits & services Google Cloud cités (tous réels)

| Cité dans la vidéo | Réalité vérifiée | Source |
|---|---|---|
| **Developer Knowledge API + MCP server** | Donne à l'agent accès à l'intégralité de la documentation technique officielle Google (Cloud, Firebase, Android, SecOps) ; corpus rafraîchi, ancrage contre les hallucinations | developers.google.com/knowledge/mcp |
| **Google Cloud skills** | Dépôt open-source officiel de skills (github.com/google/skills), annoncé à Cloud Next 2026 ; packages SKILL.md couvrant BigQuery, GKE, Cloud Run, Firebase…, sous Apache 2.0 ; pour Claude Code, on copie le SKILL.md dans .claude/skills/ | github.com/google/skills |
| **Agent Platform / Agent Registry** | À Google Cloud Next '26, Vertex AI a été annoncé comme évoluant vers la Gemini Enterprise Agent Platform (Agent Identity / Registry / Runtime / Gateway / Sandbox) ; les MCP servers Google Cloud sont enregistrés dans l'Agent Registry à l'activation du service *(annonce Cloud Next '26 — à confirmer)* | docs.cloud.google.com/mcp |
| **MCP Toolbox for Databases** | Serveur MCP open-source (googleapis/mcp-toolbox) qui connecte agents/IDE aux bases d'entreprise ; supporte BigQuery, Firestore, AlloyDB, Cloud SQL, Spanner… ; intègre un serveur MCP Looker, lancé en août 2025 ; version 1.0 stable annoncée en avril 2026 *(à confirmer)*, plus de 40 sources de données | github.com/googleapis/mcp-toolbox |
| **Cloud Run** | Service serverless de déploiement de conteneurs (établi) | — |
| **Cloud Build / Cloud Deploy** | CI / CD managés (établis) | — |
| **BigQuery** | Entrepôt analytique (établi) | — |
| **Looker** | Outil de dashboard/BI (établi) | — |
| **Firestore** | Base NoSQL (établi) | — |

---

## 6. Chaîne de déploiement démontrée

```
Croquis PM → wireframe (PR GitHub)
   → interface prod (plan mode)
   → architecture + API spec (Developer Knowledge MCP + skills)
   → implémentation parallèle (sub-agents)
   → CI/CD (Cloud Build + Cloud Deploy)
   → déploiement dev (Cloud Run)
   → revue sécurité (plugin custom : input validation + service account)
   → promotion prod
   → analytique (BigQuery MCP) → dashboard (Looker MCP / MCP Toolbox)
```

---

## 7. À retenir

- **Pattern central** : un développeur + Claude Code remplace une équipe pluridisciplinaire sur un cas simple, en gardant les garde-fous habituels (PR, revue, CI/CD, promotion).
- **Découplage des connaissances** : MCP « developer knowledge » + skills servent à **ancrer l'agent dans la doc Google à jour** plutôt que sur ses connaissances d'entraînement — l'argument clé de Google contre les hallucinations sur les API.
- **Sécurité non triviale** : l'exemple insiste sur le **moindre privilège du service account** (IAM), point réel et important en production cloud.
- **Convergence d'écosystème** : Google adopte le format SKILL.md d'Anthropic et le standard MCP, ce qui rend ces skills/serveurs utilisables par Claude Code, Gemini CLI, Cursor, etc.

---

## 8. Limites de cette note

- C'est un **contenu de DevRel / démo commerciale** (Google Cloud × Anthropic), pas une analyse neutre. Les jugements de performance (« frictionless », « incredible », correction auto des failles) sont à pondérer.
- La démo est, de l'aveu de l'intervenant, **une simplification** : par ex. le « security engineer » approuve *et* déploie, ce qui ne reflète pas une séparation des responsabilités réelle.
- Deux captations légèrement différentes du même talk existent (SF / Londres) ; les transcriptions fournies divergent par endroits (l'une inclut un vote du public en direct et la mention de l'Agent Platform, l'autre non).

---

## Sources

- Page session Code w/ Claude — claude.com/code-with-claude/session/ldn-building-with-claude-on-google-cloud
- Developer Knowledge MCP — developers.google.com/knowledge/mcp
- Google Cloud skills — github.com/google/skills
- Google Cloud MCP / Agent Registry — docs.cloud.google.com/mcp
- MCP Toolbox for Databases — github.com/googleapis/mcp-toolbox ; cloud.google.com/blog (Looker MCP)
- Profil Ivan Nardini — ivnardini.medium.com
