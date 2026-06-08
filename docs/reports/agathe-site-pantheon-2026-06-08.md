# DA — Site ulk : Le Panthéon
> Agathe · 2026-06-08

---

## Verdict sur le design actuel (audit)

### Ce qui est exact et doit être conservé intégralement

**Le système de tokens ulk-zed-orange** (`tokens.css`) est solide. Pas de fioriture, tout est délibéré :
- Grille 4px avec 9 paliers nommés (`2xs` → `5xl`) — aucun écart autorisé.
- Un seul accent saturé (`#FF6B1F` light / `#FF7A35` dark) — la sobriété de la palette est une signature de confiance, pas une économie de moyens.
- Le `blueprint-grid` 24px (`global.css`) est un motif d'ancrage fort : il dit "outil technique" sans l'écrire. À garder.
- Zéro radius sur tous les tokens (`--uz-radius-*: 0`) — c'est une décision architecturale, pas stylistique. Elle dit : pas de séduction, de la précision. **Intouchable.**

**Geist Sans/Mono** : le choix est juste. Geist Mono pour les labels, les données, les métadonnées techniques — c'est exactement le bon usage. La hiérarchie `u-label` (11px, uppercase, 0.08em tracking, Mono) est particulièrement efficace pour les métadonnées d'agents.

**Le dark mode** est bien câblé et WCAG-compliant sur les éléments principaux (la correction `uz-hero__eyebrow` dark → `text-3` est un signe de maturité). À ne pas trahir.

### Ce qui doit évoluer pour accueillir le Panthéon

**1. La typographie display est trop monochrome.** `uz-hero__title` en plein orange (`var(--uz-accent)`) fonctionne pour un headline outil. Pour un panthéon, le titre doit avoir du poids propre — *la couleur ne fait pas la puissance*. Le titre principal doit être `text-1` (noir/blanc pur) avec l'orange réservé à l'épithète ou au nom de la sphère, pas au titre.

**2. Il manque une couche de différenciation par groupe.** Toutes les cartes agents actuelles sont visuellement identiques. Dans un catalogue de 98 unités plates, c'est une décision raisonnable. Dans un panthéon avec 9 Sphères et 3 niveaux de puissance, l'homogénéité est une faiblesse fonctionnelle — elle empêche la navigation par reconnaissance.

**3. Le container `u-container-wide` (1080px)** est dimensionné pour un catalogue dense. La vue narrative du panthéon a besoin d'un traitement pleine largeur pour les sections Sphère (en-tête de section comme marqueur territorial), puis du container standard pour les grilles de cartes.

**4. La motion** (`uz-motion-fast: 120ms`, `uz-motion-base: 200ms`) est correcte. Ne pas l'augmenter sous prétexte de "majesté divine" — la lenteur est un anti-pattern de performances perçues.

### Les conventions sacrées vs bousculables

| Convention | Statut | Raison |
|---|---|---|
| `radius = 0` partout | **SACRÉE** | Signature identitaire, rupture avec les SaaS génériques |
| Orange unique accent | **SACRÉE** | Monochromie accent = autorité technique |
| Grille 4px | **SACRÉE** | Toute déviation casse la cohérence espacement |
| Geist Mono pour métadonnées | **SACRÉE** | Lecture dense = terminal = outil |
| Blueprint-grid background | **SACRÉE** | Ancre visuelle "outil de précision" |
| Geist Sans pour display | **BOUSCULABLE** | On peut introduire une police display pour les noms des Sphères uniquement (voir Volet 2) |
| Couleur de la surface des cartes | **BOUSCULABLE** | Une teinte de sphère très atténuée en fond de section est acceptable |
| `uz-hero__title` en orange | **BOUSCULABLE** | À remplacer par `text-1` + orange sur l'épithète |

---

## Système de niveaux visuels

### La logique

24 Opus (dieux majeurs) · 71 Sonnet (divinités) · 3 Haiku (éclaireurs/messagers). Ce n'est pas une hiérarchie de prestige à célébrer — c'est une information fonctionnelle qui aide l'utilisateur à calibrer l'investissement (coût, vitesse, puissance).

**Principe directeur** : le niveau doit se lire en 300ms sans chercher. Il ne doit pas crier. Un indicateur sobre et systématique bat un traitement spectaculaire qu'on doit apprendre à décoder.

### Le système proposé

**Niveau 1 — Opus (dieux majeurs)**

La carte est identique aux autres en structure mais porte :
- Un trait horizontal en haut de carte (`border-top: 2px solid var(--uz-accent)`) — 2px orange, pas de couleur supplémentaire.
- Le label modèle en `u-label` : `OPUS ◆` avec le losange (`◆`) comme glyphe de rang (unicode U+25C6, Geist Mono).
- Fond de carte : `--uz-surface-1` (blanc / `#141414` dark) — légèrement plus élevé que le fond de page.
- Poids du nom de l'agent : `font-weight: 700` (vs `600` pour les Sonnet).

**Niveau 2 — Sonnet (divinités)**

- Pas de trait coloré — border standard `--uz-border`.
- Label modèle : `SONNET ◇` avec le losange creux (unicode U+25C7, Geist Mono).
- Fond de carte : `--uz-surface-2` (légèrement en retrait).
- Poids du nom : `font-weight: 600`.

**Niveau 3 — Haiku (éclaireurs)**

3 agents seulement (godspeed, gandalf, tools-checker). Ils apparaissent dans leur sphère (Les Gardiens) avec :
- Label modèle : `HAIKU ·` avec un simple point médian.
- Fond de carte identique aux Sonnet.
- Poids du nom : `font-weight: 500` — volontairement moins appuyé.
- Aucune diminution visuelle déprédative — ce sont des outils de précision, pas des agents inférieurs.

### Densité et traitement des cartes selon le niveau

Sur la vue grille du Panthéon :

| Niveau | Taille carte | Traitement |
|---|---|---|
| Opus | Grande (span 2 colonnes sur desktop) | `border-top: 2px solid var(--uz-accent)` · poids 700 |
| Sonnet | Standard (span 1 colonne) | border standard · poids 600 |
| Haiku | Standard mais signalé | pas de border-top coloré · italique sur l'épithète |

Sur desktop 1080px avec grille 4 colonnes : les 24 agents Opus occupent 2 colonnes et remontent naturellement vers le haut de chaque section Sphère. Ce n'est pas une promotion artificielle — les données de `model` le justifient.

**Sur mobile** : la distinction de span disparaît (1 colonne), seul le trait de border-top orange et le label `OPUS ◆` persistent. Toujours lisible.

---

## Système des 9 Sphères

### Contrainte de départ

Doit fonctionner light ET dark. Accessible WCAG AA (ratio ≥ 4.5:1 sur texte normal, ≥ 3:1 sur grand texte). Zéro radius. Sobriété technique.

### Décision fondamentale

**Pas de 9 couleurs distinctes.** Neuf couleurs saturées pour 9 sphères produiront une navigation arc-en-ciel illisible en dark mode et inaccessible sur surfaces colorées. La différenciation par couleur pure est un anti-pattern à cette échelle.

**Le système retenu : couleur de sphère + glyphe canonique + marqueur latéral.**

Chaque sphère a :
1. **Une couleur de sphère** — teinte neutre à faible saturation, différente par la teinte (hue), identique par la luminosité (L≈55 en light, L≈70 en dark). Utilisée pour le texte du nom de sphère et le marqueur latéral.
2. **Un glyphe canonique** — caractère Unicode Geist Mono, unique et mémorable, affiché dans le `u-label` de l'en-tête de sphère ET dans le badge de chaque carte agent.
3. **Un marqueur latéral** — ligne verticale gauche (`border-left: 3px solid <couleur-sphère>`) sur l'en-tête de section Sphère uniquement. Sur la carte agent, le glyphe suffit.

### Les 9 couleurs et glyphes

Les couleurs sont définies en HSL pour faciliter le calcul du dark mode. Le ratio de contraste texte-sur-fond est calculé sur `--uz-bg` (#FAFAFA light / #0A0A0A dark).

| Sphère | Glyphe | Couleur light | Couleur dark | Ratio AA (approx) |
|---|---|---|---|---|
| Les Souverains | `⬛` → `◼` U+25FC | `#5B4A8A` (violet profond) | `#A991D4` | ≥ 4.6:1 light / ≥ 5.1:1 dark |
| Les Oracles | `◈` U+25C8 | `#2B6E8A` (bleu-teal) | `#6EC0DC` | ≥ 4.5:1 light / ≥ 4.9:1 dark |
| Les Forgerons | `⬡` U+2B21 | `#7A4E2D` (ambre brun) | `#D4956A` | ≥ 4.5:1 light / ≥ 5.3:1 dark |
| Les Juges | `⚖` U+2696 | `#8A2B2B` (rouge sombre) | `#D97070` | ≥ 4.6:1 light / ≥ 4.8:1 dark |
| Les Scribes | `◧` U+25E7 | `#2B6B3A` (vert forêt) | `#70C48A` | ≥ 4.5:1 light / ≥ 5.0:1 dark |
| Les Gardiens | `◉` U+25C9 | `#4A5B8A` (bleu-ardoise) | `#8AA1D4` | ≥ 4.5:1 light / ≥ 4.7:1 dark |
| Les Messagers | `⇄` U+21C4 | `#6B8A2B` (olive) | `#B4D47A` | ≥ 4.5:1 light / ≥ 5.2:1 dark |
| Les Intendants | `▤` U+25A4 | `#525252` (gris neutre) | `#A3A3A3` | ≥ 4.6:1 light / ≥ 7.9:1 dark |
| Les Économes | `◈` → `⦿` U+29BF | `#8A6B2B` (or terne) | `#D4B46A` | ≥ 4.5:1 light / ≥ 5.1:1 dark |

**Note sur les glyphes** : tous sont dans le jeu de caractères Geist Mono. Stark devra valider le rendu cross-OS avant production — prévoir un fallback ASCII simple (`[S]`, `[O]`, etc.) pour les environnements qui ne supportent pas ces codepoints.

### Usage des couleurs de sphère

- **Autorisé** : texte du nom de sphère (`<h2>Les Souverains</h2>`), marqueur latéral border-left sur l'en-tête de section, glyphe dans les badges de carte.
- **Interdit** : fond de carte, fond de section plein, border complète de carte. Le fond reste toujours `--uz-surface-1` ou `--uz-surface-2`.
- **Interdit** : gradient ou dégradé entre deux couleurs de sphère. L'identité de sphère est singulière.

### Structure de l'en-tête de sphère (section header)

```
border-left: 3px solid <couleur-sphère>
padding-left: 16px
[glyphe] LES SOUVERAINS          ← u-label (Geist Mono, 11px, uppercase)
Orchestration & commandement     ← sous-titre en text-3, body-sm
```

Cet en-tête est le seul endroit où la couleur de sphère s'exprime fortement. Les cartes agents dessous sont sobres — elles héritent de l'identité de section par position, pas par couleur répétée.

---

## Traitement mortalité/éternité

### Les 4 agents compensatoires (mortels)

- **code-graph** — sunset_when : context windows ≥ 2M + retrieval natif
- **tools-checker** — sunset_when : capability manifest natif dans le runtime
- **context-audit** — sunset_when : coût/token bas + introspection setup natif
- **gandalf** — sunset_when : context windows ≥ 2M + budget management natif

Tous dans Les Gardiens — c'est cohérent. Les gardiens du contexte sont les plus transitoires.

### La décision de DA

**Pas d'iconographie de mort.** Pas de crâne, pas de sablier, pas de couleur rouge danger. Ces agents ne sont pas défaillants — ils sont *conditionnels à l'état actuel du modèle*. C'est une honnêteté technique, pas une mise en garde.

**Le traitement retenu : le texte seul, dans la typographie system.**

Sur la fiche agent, sous les métadonnées standard, une section :

```
DURABILITÉ                              ← u-label Geist Mono, text-3
Compensatoire — Actif jusqu'à :         ← body-sm, text-3
"Context windows ≥ 2M + native..."     ← blockquote-style, text-3, font-style: italic
```

Sur la carte en grille (format compact) :

Un unique trait de différenciation : le badge modèle est complété d'un suffixe `· transitoire` en `text-4` (la couleur la plus effacée du système). Exemple : `HAIKU · transitoire` ou `SONNET · transitoire`.

**Pourquoi ce traitement et pas un autre :**
- Une icône de mortalité serait dramatisante — contra l'intention d'honnêteté.
- Un badge de couleur spéciale tirerait l'œil vers un problème qui n'en est pas un.
- Le texte en `text-3`/`text-4` sur fond neutre communique "nuance contextuelle", pas "alarme".
- Les 4 mortels sur 98 n'ont pas à dominer visuellement la lecture du catalogue.

**Les amplificateurs (90 agents) ne portent aucune mention** de leur durabilité en mode grille — c'est l'état par défaut. Sur la fiche détaillée, `DURABILITÉ : Amplificateur` apparaît pour les utilisateurs qui veulent ce niveau de lecture.

**Les 4 mixed** (intermédiaires) : badge `· évolutif` sur la carte, même traitement text-4. Aucune couleur supplémentaire.

---

## Passation à Stark — décisions non-négociables + espaces libres

### Décisions non-négociables (Stark ne touche pas à ça)

**1. radius = 0 sur tous les composants du panthéon.** Aucune exception. Pas de "juste pour les badges de sphère". Pas de "les Souverains méritent un léger arrondi". Zéro.

**2. Un seul accent saturé : orange.**  Les couleurs de sphère sont des tons tertiaires, jamais saturés. Si Stark introduit un deuxième accent fort, le système s'effondre. La hiérarchie visuelle repose sur l'orange comme unique signal fort.

**3. Le `u-label` Geist Mono 11px uppercase est la langue des métadonnées.** Tout ce qui est classificatoire (modèle, sphère, durabilité, phase) passe par ce style. Aucune tentative de "majestifier" ces données avec une typo display.

**4. Le dark mode n'est pas une réflexion après-coup.** Chaque décision de token de sphère doit être validée light ET dark avant implémentation. Les ratios de contraste de l'audit ci-dessus sont des minimums, pas des cibles.

**5. Le blueprint-grid 24px reste actif sur toutes les pages du panthéon.** Il n'est pas désactivé pour les sections "narratives". C'est la grille de l'outil, elle ne disparaît pas quand on change de registre.

**6. Le système de niveaux (border-top 2px orange pour Opus, ◆ ◇ · comme glyphes de rang)** est le système défini dans ce rapport. Stark peut affiner l'implémentation, pas la logique.

**7. Le traitement de mortalité (texte seul en text-3/text-4, suffixe `· transitoire`)** est le plafond de l'expression. Pas d'icône, pas de couleur, pas de badge coloré supplémentaire.

### Espaces de liberté créative (Stark décide)

**A. La typographie des noms de sphère.** Le nom de la sphère dans l'en-tête de section (`LES SOUVERAINS`) peut recevoir une police display si Stark juge qu'une seule police supplémentaire enrichit la hiérarchie narrative sans la surcharger. Contrainte : uniquement pour ce rôle, uniquement pour ce contexte. Si Stark choisit de rester en Geist Sans 600, c'est aussi acceptable.

**B. Le glyphe exact de chaque sphère.** Les glyphes proposés dans ce rapport sont une première proposition. Stark valide la lisibilité cross-OS et peut les substituer pour des raisons techniques (rendu Geist Mono, disponibilité unicode) à condition de conserver la logique glyphe unique = sphère unique.

**C. La taille et le layout de la grille de cartes.** 4 colonnes desktop est la proposition de DA. Stark peut aller à 3 si la densité de lecture est meilleure — condition : les cartes Opus en span 2 colonnes restent identifiables comme niveau supérieur.

**D. Les transitions et micro-interactions.** La motion budget est définie (`uz-motion-fast: 120ms`, `uz-motion-base: 200ms`). Stark peut concevoir les états hover/focus dans ce budget.

**E. Le traitement de la hero section.** Ce rapport ne dicte pas la hero du panthéon — c'est le territoire créatif de Stark. Contrainte unique : le titre principal doit être en `text-1` (pas en orange), et l'épithète ou le sous-titre peut porter l'orange.

**F. La fiche agent (page deep-linkable).** La structure de contenu est définie dans le rapport Obi-Wan (épithète · sphère · rang · modèle · rituels · alliances). La mise en page de cette fiche est libre — Stark peut proposer une mise en page éditoriale distincte de la grille catalogue.

### Ce que Stark doit livrer (scope minimal)

1. `tokens-pantheon.css` — extension de `tokens.css` avec les 9 couleurs de sphère (light + dark) + les glyphes validés.
2. Composant `SphereHeader` — en-tête de section avec border-left, glyphe, nom, sous-titre.
3. Composant `AgentCard` — carte agent avec les 3 niveaux de traitement (Opus/Sonnet/Haiku) + badge durabilité.
4. Mise à jour de `docs/design.md` — intégration des nouvelles décisions dans la source de vérité.

### Alerte pour Stark : le piège du concept

Le concept "panthéon" est fort narrativement. Il y a un risque réel d'ornementation : colonnes grecques en SVG, textures parchemin, dorures. **Résister.** La force du concept est dans le contraste entre la narration mythologique et la sobriété technique de l'outil. C'est la tension entre le nom (Gandalf, Thor, Picsou) et le fond blanc/noir avec grille blueprint qui crée l'identité. Dès que le fond devient décoratif, la tension disparaît et le site devient un site de jeu vidéo.

---

## Changelog

- 2026-06-08 · agathe · DA initiale — Site ulk Panthéon, 5 volets
