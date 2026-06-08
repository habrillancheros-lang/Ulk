---
name: bundle-mobile
type: bundle
id: ULK-025
description: |
  Bundle Mobile — regroupe les agents pour la stratégie mobile native :
  isaac (orchestrateur Apple/SwiftUI), bill (orchestrateur Android/Compose), agamotto (reverse design system).
  Utiliser pour créer une app iOS ou Android depuis un projet web existant, ou documenter un design system.
agents:
  - ulk:isaac
  - ulk:bill
  - ulk:agamotto
invocation: bundle mobile or mobile bundle
---

# Bundle Mobile (ULK-025)

Regroupe les 3 agents du cycle mobile : design system documenté → API conçue → starter kit natif compilable.

## Agents inclus

| Agent | Invocation | Rôle |
|-------|-----------|------|
| **Agamotto** | `/ulk:agamotto` | Reverse design system : extrait tokens, composants et guidelines depuis Figma/Pencil/Penpot |
| **Isaac** | `/ulk:isaac` | Orchestrateur Apple : audit web → API design → starter kit SwiftUI compilable → App Store |
| **Bill** | `/ulk:bill` | Orchestrateur Android : audit web → API design (réutilise Isaac si dispo) → starter kit Kotlin/Compose → Play Store |

## Workflow typique

```
1. agamotto        → Documente le design system existant → docs/design-system/
2. isaac           → Conçoit l'API + starter kit SwiftUI → docs/api/ + docs/apple-starter-kit/
3. bill            → Réutilise l'API Isaac + génère starter kit Kotlin/Compose
```

Isaac et Bill partagent `docs/api/` — Isaac la crée, Bill peut la réutiliser directement.

## Installation

```bash
./install.sh    # Installe tous les agents ulk globalement
```
