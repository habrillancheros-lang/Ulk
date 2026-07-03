# Artifacts Protocol — livrables visuels partageables (Claude Code natif)

> Fonctionnalité **native Claude Code** (annoncée le 2026-06-18) : une session peut publier
> son travail comme **artifact** — une page web *live, versionnée et partageable* construite
> à partir du contexte complet de la session (code, connecteurs, conversation).
> Source : https://claude.com/blog/artifacts-in-claude-code · docs : https://code.claude.com/docs/en/artifacts
>
> Principe ulk : **la vérité du repo reste le Markdown versionné** (git, diffable). Un artifact
> est une *vue partageable par-dessus* — jamais un remplacement de la source. Un agent
> **propose** un artifact ; il ne le publie pas sans confirmation (action sortante, § Sécurité).

---

## Ce que c'est

Un artifact transforme le résultat d'une session en page web qu'un coéquipier ouvre et explore :
walkthrough de PR, dashboard filtrable/triable, page d'incident qui se remplit au fil de
l'investigation, checklist de release qui se coche seule, carte d'architecture tirée du graphe
d'imports réel. Chaque republication crée une **nouvelle version au même lien** (historique +
restauration). Une galerie permet de parcourir tous les artifacts créés.

Différence clé avec un rapport `.md` : l'artifact est **hébergé, live et interactif** — les
coéquipiers voient la mise à jour à l'instant où elle est publiée, sans « walk me through it ».

## Disponibilité & périmètre

| Aspect | Détail |
|--------|--------|
| Statut | **Beta** — orgs **Claude Team & Enterprise** uniquement |
| Surfaces | CLI Claude Code + app desktop ; pages visibles dans n'importe quel navigateur |
| Visibilité | **Privé à l'auteur par défaut** ; partage explicite → membres authentifiés de l'org |
| Public | **Impossible** — un artifact ne peut pas être rendu public (contrôle admin + rétention + compliance API) |
| Prérequis install | **Aucun** — capacité native, pas de flag `install.sh`, pas de skill à installer |

Si l'org n'est pas Team/Enterprise, la capacité est absente : retomber sur `visual-explainer`
(HTML local) ou un rapport `.md` classique, sans bloquer la tâche.

## L'outil `Artifact` (mécanique)

1. **Charger la skill `artifact-design`** avant d'écrire la page (calibrer l'effort design).
2. Écrire le **contenu** HTML/Markdown dans un fichier (via `Write`/`Edit`) — pas de
   `<!DOCTYPE>`/`<html>`/`<head>`/`<body>` (enveloppe ajoutée à la publication).
3. Appeler `Artifact` avec `file_path` + `favicon` (emoji) + `description` (sous-titre galerie).
4. **Mettre à jour** = éditer le fichier puis rappeler `Artifact` avec **le même `file_path`**
   → redéploie à la **même URL**. Un chemin différent = nouvelle URL (nouvel artifact).

Contraintes techniques : **strictement self-contained** (CSP bloque tout host externe —
CDN, fonts, images distantes, fetch) → inliner CSS/JS, encoder les assets en `data:` URI.
Responsive (pas de scroll horizontal du body). Theme-aware (light + dark). `favicon` stable
entre redéploiements.

## Quand un agent produit / propose un artifact

**Oui** — quand le livrable gagne à être *partagé et exploré* en équipe :

| Rôle blog | Agent ulk | Artifact type |
|-----------|-----------|---------------|
| Security findings liés à la ligne exacte | **ed209 (52)** | Page de findings OWASP, chaque item → `file:line` |
| Audit 10 axes / dette / architecture | **sargeras (45)**, **tony (50)** | Dashboard scoré + carte du graphe d'imports |
| Walkthrough de PR / bug (diff + raisonnement + tests) | **2b3 (08)**, **robocop (11)** | Page de revue suivable par les reviewers |
| Incident → postmortem qui grossit au fil de l'investigation | **robocop (11)** | Timeline + commits suspects + spike d'erreurs |
| « Ce qui a mergé cette semaine » (depuis les PR) | **bruce (25)**, **obiwan (61)** | Récap groupé par projet |
| Coût cloud / drivers de coût (depuis l'IaC) | **picsou (56)** | Ressources groupées par service |
| Conformance spec ↔ code | **verify (65)** | Matrice completeness × correctness × coherence |
| N variations UX depuis les vrais composants | **stark (58)**, **agathe (60)**, **brique** | Galerie de directions shippables |
| Reverse doc / carte du système | **strange (16)**, **agamotto (17)** | Explainer navigable |
| Statut projet / roadmap live | **bruce (25)**, **blackemperor (18)** | Checklist de release auto-remplie |

**Non** — ne PAS remplacer par un artifact :
- La **source de vérité repo** : specs/tasks (`docs/backlog/*/CARD.md`), audits datés
  (`docs/audits/*.md`), design (`docs/design.md`) restent en Markdown versionné (git, diffable,
  comparable entre runs). L'artifact vient *en plus*, pas *à la place*.
- Le brouillon interne / scratch d'une seule session non destiné au partage.

## Coexistence avec les autres sorties visuelles

| Besoin | Outil | Nature |
|--------|-------|--------|
| Vérité repo (comparable, diffable, offline) | rapport `.md` en git | source |
| Visuel **local** self-contained (offline, sans auth) | skill `visual-explainer` → `~/.agent/diagrams/` | fichier local |
| Document pro parcheminé (One-Pager, Slides, Resume) | skill `kami` | fichier local |
| **Authoring** de la page HTML d'un artifact | skill `web-artifacts-builder` / `artifact-design` | méthode |
| Page **hébergée, live, versionnée, partageable org** | **capacité native `Artifact`** | hébergé |

Règle mnémonique : *repo = Markdown en git · visuel offline = visual-explainer · page vivante
partagée en équipe = artifact natif*. Le `web-artifacts-builder`/`artifact-design` **produit le
HTML** que la capacité native **publie, héberge et partage**.

## Sécurité — publier = action sortante (confirmation requise)

Publier un artifact envoie le contenu vers claude.ai (privé à l'org, mais hors du repo). Avant
la **première** publication d'une session, l'agent **confirme** avec l'utilisateur (`AskUserQuestion`
si ambigu). Ne **jamais** inclure dans un artifact : secrets, tokens, variables d'env, hostnames
internes, données non publiées sensibles. Les republications au même lien ne re-confirment pas,
mais le contenu reste soumis à la même règle. Cohérent avec la doctrine ulk (banner-mode §
Sécurité, permissions-protocol).

## Workflow agent (standard)

1. Produire le **livrable repo habituel** (`.md` en git) — inchangé.
2. **Proposer** un artifact si le livrable gagne au partage (table ci-dessus).
3. Sur accord : charger `artifact-design`, écrire le HTML self-contained, publier via `Artifact`.
4. Redéployer au **même `file_path`** à chaque mise à jour (même URL, historique conservé).
5. Retourner le lien ; ne pas re-narrer — la page *est* le livrable.
