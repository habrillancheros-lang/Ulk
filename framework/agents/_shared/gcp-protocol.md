# GCP Protocol — ulk v7

> Référence pour les agents et sessions ciblant Google Cloud Platform.
> Auth ADC : voir `_shared/multi-provider-protocol.md` § Vertex AI ADC.

## MCP Toolbox for Databases

`googleapis/mcp-toolbox` connecte les agents directement aux bases GCP sans code glue.

### Sources supportées

| Source | Cas d'usage typique |
|--------|-------------------|
| BigQuery | Analytics, requêtes SQL à grande échelle |
| Firestore | Base NoSQL temps réel (apps web/mobile) |
| AlloyDB | Postgres-compatible haute perf (migrations Cloud SQL) |
| Cloud SQL | Postgres / MySQL managé (apps classiques) |
| Spanner | Base distribuée globalement (critique mission) |
| Looker | Sémantique BI + métriques métier |

### Auth

Toutes les sources utilisent ADC — pas de credentials en dur.

```bash
gcloud auth application-default login
gcloud config set project <project-id>
```

### Installation (MCP Toolbox)

```bash
# Binaire Go
go install github.com/googleapis/mcp-toolbox@latest

# Ou Docker
docker run -p 5000:5000 gcr.io/cloud-toolbox/mcp-toolbox:latest
```

### Configuration Claude Code (settings.json)

```json
{
  "mcpServers": {
    "gcp-databases": {
      "command": "mcp-toolbox",
      "args": ["--project", "<project-id>", "--sources", "bigquery,firestore,cloud-sql"]
    }
  }
}
```

### Règle de routage agents

- **Données analytiques** (BigQuery) → picsou (56) coût, sargeras (45) audit
- **Apps temps réel** (Firestore) → tony (50) arbitrage, ed209 (52) sécurité
- **Migrations SQL** (AlloyDB/Cloud SQL) → tony (50) mode=audit
- **Pas de CLI équivalent** — MCP Toolbox est MCP-only pour les bases GCP

---

## Developer Knowledge MCP

> Source : `developers.google.com/knowledge/mcp`
> Stratégie anti-hallucination sur les API Google.

### Principe

Le Developer Knowledge MCP ancre les agents sur la documentation Google officielle
et à jour : Cloud, Firebase, Android, Maps, SecOps. Élimine les hallucinations sur
les noms d'API, les paramètres et les restrictions de quota.

### Domaines couverts

| Domaine | Scope |
|---------|-------|
| Google Cloud | Toutes les APIs GCP (compute, storage, IAM, networking…) |
| Firebase | Firestore, Auth, FCM, Remote Config, App Check |
| Android | Jetpack, API niveaux, Play Store policies |
| Google SecOps | Chronicle, Security Command Center, BeyondCorp |

### Quand l'activer

- Tout agent travaillant sur des projets GCP, Firebase ou Android natif
- Avant de générer du code d'intégration API Google (évite les endpoints obsolètes)
- Lors d'audits ed209 (52) sur des apps GCP — les findings sont ancrés sur la doc officielle

### Installation (Claude Code settings.json)

```json
{
  "mcpServers": {
    "google-developer-knowledge": {
      "command": "npx",
      "args": ["-y", "@google/mcp-developer-knowledge"]
    }
  }
}
```

---

## Google Cloud Skills (cherry-pick)

> Source : `github.com/google/skills` (Apache-2.0, 20 skills)

### Slugs par priorité d'usage ulk

| Slug | Usage |
|------|-------|
| `google-cloud-basics` | IAM, VPC, quotas, facturation — base de tout projet GCP |
| `google-cloud-run` | Déploiement serverless (stateless containers) |
| `google-cloud-storage` | GCS lifecycle, signed URLs, CORS |
| `google-cloud-armor` | WAF, DDoS protection — hints ed209 (52) |
| `google-cloud-bigquery` | Requêtes SQL, partitioning, coût queries — hints picsou (56) |
| `google-cloud-firestore` | NoSQL temps réel, règles de sécurité |
| `google-cloud-sql` | Postgres/MySQL managé, connexions, backups |
| `google-cloud-logging` | Structured logging, log sinks, alerting |
| `google-agent-builder` | Vertex AI Agent Builder, grounding, RAG |
| `google-cloud-well-architected` | Framework architecture GCP (reliability, security, cost) |

### Installation

```bash
# Une skill à la fois (cherry-pick recommandé)
npx skills add google/skills --skill google-cloud-basics
npx skills add google/skills --skill google-cloud-armor
npx skills add google/skills --skill google-cloud-bigquery

# Ou via ulk
ulk skills update  # récupère les entrées du registry (voir skills-sources.json)
```

---

## Cohérence avec l'écosystème ulk

| Besoin | Agent/Outil |
|--------|------------|
| Auth ADC | `gcloud auth application-default login` (voir `multi-provider-protocol.md`) |
| Modèles Gemini | `ulk export --target vertex` → `VERTEX.md` |
| Audit sécurité GCP | ed209 (52) + skill `google-cloud-armor` |
| Estimation coûts GCP | picsou (56) mode=estimate + skill `google-cloud-bigquery` |
| Arbitrage stack GCP | tony (50) mode=from-scratch + skill `google-cloud-well-architected` |
| Bases de données | MCP Toolbox (voir ci-dessus) |
| Doc API Google | Developer Knowledge MCP (voir ci-dessus) |
