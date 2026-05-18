---
marp: true
theme: default
paginate: true
backgroundColor: #F1F4F9
color: #1A1A2E
style: |
  :root {
    --navy:    #1E2761;
    --blue:    #4472C4;
    --ice:     #CADCFC;
    --icesoft: #E8F0FE;
    --white:   #FFFFFF;
    --gray:    #64748B;
    --green:   #059669;
    --red:     #DC2626;
    --amber:   #D97706;
  }

  section {
    font-family: 'Calibri', 'Segoe UI', sans-serif;
    padding: 40px 52px 40px 60px;
    border-left: 14px solid var(--blue);
  }

  section h1 {
    font-size: 2em;
    color: var(--navy);
    margin: 0 0 8px 0;
    border-bottom: 3px solid var(--ice);
    padding-bottom: 8px;
  }

  section h2 {
    font-size: 1.25em;
    color: var(--navy);
    margin: 16px 0 6px 0;
  }

  section p, section li {
    font-size: 0.92em;
    color: #1A1A2E;
    line-height: 1.5;
  }

  section table {
    width: 100%;
    border-collapse: collapse;
    font-size: 0.78em;
  }

  section th {
    background: var(--navy);
    color: var(--white);
    padding: 6px 10px;
    text-align: left;
  }

  section td {
    padding: 5px 10px;
    border-bottom: 1px solid var(--ice);
  }

  section tr:nth-child(even) td {
    background: var(--icesoft);
  }

  section.cover {
    border-left: none;
    background: var(--navy);
    color: var(--white);
    padding: 60px 64px;
    justify-content: flex-start;
  }

  section.cover h1 {
    font-size: 5em;
    color: var(--white);
    border-bottom: none;
    margin: 0;
    line-height: 1;
  }

  section.cover h2 {
    font-size: 1.4em;
    color: var(--ice);
    font-weight: 300;
    margin: 16px 0 0 0;
  }

  section.cover p {
    color: #7788BB;
    font-size: 0.85em;
    margin-top: 12px;
  }

  section.dark {
    background: var(--navy);
    color: var(--white);
    border-left: 14px solid var(--ice);
  }

  section.dark h1 {
    color: var(--ice);
    border-bottom-color: #334488;
  }

  section.dark h2 {
    color: var(--ice);
  }

  section.dark p, section.dark li {
    color: #AABBDD;
  }

  section.dark strong {
    color: var(--ice);
  }

  section.green  { border-left-color: var(--green); }
  section.red    { border-left-color: var(--red);   }
  section.amber  { border-left-color: var(--amber); }

  .tag {
    display: inline-block;
    background: var(--blue);
    color: var(--white);
    font-size: 0.7em;
    font-weight: bold;
    padding: 2px 10px;
    border-radius: 2px;
    margin-bottom: 6px;
    letter-spacing: 0.04em;
  }

  .tag-green  { background: var(--green); }
  .tag-red    { background: var(--red);   }
  .tag-amber  { background: var(--amber); }

  .pills {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-top: 20px;
  }

  .pill {
    background: var(--icesoft);
    border: 1px solid var(--ice);
    color: var(--navy);
    font-size: 0.72em;
    padding: 4px 12px;
    border-radius: 3px;
    font-weight: 600;
  }

  .cards {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 14px;
    margin-top: 18px;
  }

  .card {
    background: var(--white);
    border: 1px solid #D0D8F0;
    border-top: 5px solid var(--blue);
    padding: 18px 12px;
    text-align: center;
  }

  .card-num {
    font-size: 2.8em;
    font-weight: bold;
    color: var(--navy);
    line-height: 1;
    display: block;
  }

  .card-lbl {
    font-size: 0.72em;
    color: var(--gray);
    margin-top: 6px;
    display: block;
  }

  .rule {
    display: grid;
    grid-template-columns: 32px 1fr;
    gap: 10px 16px;
    align-items: start;
    margin: 12px 0;
  }

  .rule-num {
    background: var(--blue);
    color: var(--white);
    border-radius: 50%;
    width: 32px;
    height: 32px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: bold;
    font-size: 0.9em;
    flex-shrink: 0;
  }

  .rule-body strong {
    color: var(--ice);
    display: block;
  }

  .rule-body span {
    font-size: 0.82em;
    color: #AABBDD;
  }

  .check::before { content: "✓ "; color: var(--green); font-weight: bold; }
  .cross::before { content: "✕ "; color: var(--red);   font-weight: bold; }

  .verdict-pills {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 14px;
    margin: 24px 0;
  }

  .vpill {
    background: #283A6E;
    border: 1px solid #4060AA;
    padding: 16px;
    text-align: center;
    color: var(--ice);
    font-size: 0.82em;
  }

  .vpill strong {
    display: block;
    font-size: 1.1em;
    margin-bottom: 6px;
    color: var(--ice);
  }

  section footer, section[data-marpit-pagination]::after {
    color: var(--gray);
    font-size: 0.65em;
  }
---

<!-- _class: cover -->

# ulk

## 87 agents IA spécialisés pour Claude Code

Synthèse de la série de 6 billets · 2026-05-06

math.drouet

---

# ulk en chiffres

<div class="cards">
  <div class="card"><span class="card-num">87</span><span class="card-lbl">agents spécialisés</span></div>
  <div class="card"><span class="card-num">12</span><span class="card-lbl">catégories d'agents</span></div>
  <div class="card"><span class="card-num">7</span><span class="card-lbl">phases d'agent</span></div>
  <div class="card"><span class="card-num">65</span><span class="card-lbl">prochain n° disponible</span></div>
</div>

<div class="pills">
  <span class="pill">CLI Go native</span>
  <span class="pill">Knowledge Vault Loop</span>
  <span class="pill">LLM local (apfel / ollama)</span>
  <span class="pill">Context Manifest (ULK-CM1)</span>
  <span class="pill">Accountability trail</span>
</div>

---

<span class="tag">Billet 01</span>

# Qu'est-ce qu'ulk ?

- **Monorepo d'agents pré-configurés** — un agent = un fichier Markdown avec frontmatter `name` / `phase` / `model` / `tools`
- **Objectif** — remplacer les prompts ad hoc répétés (diagnostic, audit, doc) par des invocations reproductibles
- **Point d'entrée unique** — `/ulk:bruce` (25) → Godspeed (00) pour le diagnostic → routing automatique
- **Installation** — `git clone … && ./install.sh` · variantes : `--with-vps`, `--with-teams`, `--with-figma-mcp`, `--with-memory-loop`…
- **CLI Go native** — `framework/cli/` · phases 0-2 livrées · distribution Homebrew prévue

---

<!-- _class: dark -->

<span class="tag">Billet 02</span>

# Les 4 règles d'hygiène de contexte

<div class="rule">
  <div class="rule-num">1</div>
  <div class="rule-body"><strong>/rewind</strong><span>au lieu de corriger — quand Claude part dans la mauvaise direction, reculez au dernier checkpoint propre</span></div>
</div>
<div class="rule">
  <div class="rule-num">2</div>
  <div class="rule-body"><strong>/clear</strong><span>quand vous changez de tâche — nouvelle tâche = nouvelle session, sans exception</span></div>
</div>
<div class="rule">
  <div class="rule-num">3</div>
  <div class="rule-body"><strong>Sub-agents</strong><span>pour les explorations lourdes — contexte propre, retourne uniquement la synthèse</span></div>
</div>
<div class="rule">
  <div class="rule-num">4</div>
  <div class="rule-body"><strong>/compact proactif à 50-60 %</strong><span>avec instruction explicite sur ce qu'il faut préserver ou oublier</span></div>
</div>

---

<span class="tag">Billet 03</span>

# Structure du monorepo

| Dossier | Contenu |
|---------|---------|
| `framework/agents/` | 87 agents · 12 catégories |
| `framework/packages/` | core TS + status-board |
| `framework/schemas/` | JSON Schemas (todo / spec / project / dashboard) |
| `framework/cheatheet/` | générateur de doc Node.js — zéro dépendance |
| `framework/cli/` | CLI Go · installateur · bundles · `ulk install-deps` |
| `framework/tools/` | scripts helpers (`linear.sh`, `llm-local.sh`…) |
| `site/` | Astro · GitHub Pages · ulk.regrets.app |

**Phases d'agent** (`phase:` frontmatter) : `define` · `plan` · `build` · `verify` · `review` · `ship` · `orchestrator`

Protocoles transverses : `framework/agents/_shared/` — `base-rules.md`, `context-hygiene-protocol.md`, `memory-protocol.md`…

---

<span class="tag">Billet 04</span>

# Les 10 agents majeurs

| # | Agent | Catégorie | Modèle | Rôle |
|---|-------|-----------|--------|------|
| 25 | **Bruce** | orchestrators | opus | Point d'entrée — auto-route vers les bons agents |
| 00 | **Godspeed** | session | sonnet | Diagnostic projet rapide |
| 50 | **Tony** | orchestrators | opus | Engineer-in-chief : brief → stack + archi + timing |
| 08 | **2b3** | session | sonnet | Checkpoint commit avec hygiène de contexte |
| 45 | **Sargeras** | audit | opus | Audit omniscient 10 axes |
| 01 | **Shuri** | docs | sonnet | Pipeline doc : spec → todo → sync |
| 11 | **Robocop** | session | opus | Détection et fix d'erreurs |
| 47 | **Lovecraft** | orchestrators | opus | Doc Obsidian + Knowledge Vault Loop |
| 57 | **Xavier** | session | sonnet | Vérificateur de contexte de travail |
| 56 | **Killbill** | audit | opus | Cost killer Vercel / GitHub / Neon |

---

<!-- _class: green -->

<span class="tag tag-green">Billet 05</span>

# 3 use cases concrets

**#1 — From scratch : Instagram → blog Astro déployé**
Prompt unique → Bruce → Godspeed → Tony → Stark (design system via Hue) → Shuri → project-decomposer → implémentation → 2b3 → Sargeras → Killbill → Xavier → `vercel --prod`
*Durée : ~24 min · équivalent ~2 jours en solo sans ulk*

**#2 — Audit projet existant**
Bruce + Godspeed → Strange/Lovecraft (doc reverse) → Sargeras (10 axes) → ED-209 (sécu) → Killbill (coûts) → Context Audit → Blackemperor (synthèse) → Shuri (`docs/todo.md`)

**#3 — Workflow quotidien**
Matin : Xavier → Lovecraft `memory surface` → Godspeed
Dev : une tâche/session · sub-agents · `/compact` à 50-60 % · Robocop sur erreur
Soir : 2b3 → `/clear`

---

<!-- _class: green -->

<span class="tag tag-green">Billet 06 — Avantages</span>

# Avantages

<p class="check">Vocabulaire partagé — un nom remplace une demi-page de prompt</p>
<p class="check">Reproductibilité — agents = Markdown statique · zéro lock-in</p>
<p class="check">Économie de contexte — sub-agents · skills locales · LLM locaux (apfel/ollama) → 0 token Claude</p>
<p class="check">Règle CLI > MCP — 0 token réseau quand le CLI couvre le besoin</p>
<p class="check">Audits formalisés et récurrents — Sargeras · ED-209 · Killbill · Context Audit</p>
<p class="check">Mémoire inter-sessions — Knowledge Vault Loop (Lovecraft 47)</p>
<p class="check">Hygiène de contexte enseignée — 4 règles dans <code>_shared/base-rules.md</code></p>
<p class="check">Extensible en ~10 min par agent · désinstall = <code>./uninstall.sh</code></p>

---

<!-- _class: red -->

<span class="tag tag-red">Billet 06 — Inconvénients</span>

# Inconvénients

<p class="cross">Courbe d'apprentissage — 87 agents · 12 catégories · 7 phases · ~20 protocoles</p>
<p class="cross">Noms parfois opaques — pop culture non universelle (ex. 2 Be 3)</p>
<p class="cross">Surface cognitive — « lequel utiliser ? » peut devenir de la procrastination</p>
<p class="cross">Dépendance à Claude Code — changement d'API Anthropic = adaptation</p>
<p class="cross">Coût LLM non maîtrisé — un audit Sargeras = plusieurs centaines de K tokens</p>
<p class="cross">Tests structurels seulement — pas de test comportemental à l'exécution</p>
<p class="cross">Communauté limitée — auteur unique</p>
<p class="cross">macOS-friendly avant tout — apfel macOS 26+ · hooks testés macOS</p>

---

<!-- _class: amber -->

<span class="tag tag-amber">Corrections</span>

# Écarts entre billets et état actuel du repo

*4 corrections à apporter — source : `registry.json` + `CLAUDE.md` au 2026-05-06*

| Billet | Affirmation initiale | État au 2026-05-06 |
|--------|---------------------|--------------------|
| 01, 06 | « 86 agents » | **87 agents** (`registry.json` count) |
| 03 | « prochain n° dispo : 64 » | **65** (`CLAUDE.md`) |
| 04 | « prochain dispo 59 » + Stark 58 seul | **65** · agents 59-64 ajoutés : Alex, Agathe, Mathieu, Frodo, Jean-Claude, Benjamin |
| 04 | « ULK-186 en cours » | **ULK-186 livré** · ULK-184/185 en cours |

---

<!-- _class: dark -->

# Verdict

> ulk est pertinent quand on dépasse le mono-script et qu'on veut formaliser ce qu'on répète tous les jours — au prix d'une courbe d'apprentissage et d'une discipline d'usage à maintenir.

<div class="verdict-pills">
  <div class="vpill"><strong>CLI > MCP</strong>0 token réseau</div>
  <div class="vpill"><strong>Markdown statique</strong>Reproductible · zéro lock-in</div>
  <div class="vpill"><strong>Mémoire inter-sessions</strong>Knowledge Vault Loop</div>
</div>

`git clone … && ./install.sh`
