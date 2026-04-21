# marketing-report-template — Phase 6 + Phase 7 : Rapport Marketing (marketing-maestro)

> Phase 6 et Phase 7 complètes de l'agent marketing-maestro (36). Lire ce fichier lors de la génération du rapport final.

---

## Phase 6 : Rapport Marketing Complet

Créer `docs/audits/audit-marketing-YYYYMMDD.md` :

```markdown
# Audit Marketing - [Nom du projet]

> Généré le [date]
> URL : [url]
> Objectif : [lead gen / demo / etc.]

## Score Global Marketing

| Catégorie | Score | Note |
|-----------|-------|------|
| 🎯 Conversion (CRO) | [X]/100 | [🟢/🟡/🔴] |
| ✍️ Copywriting | [X]/100 | [🟢/🟡/🔴] |
| 📊 Analytics | [X]/100 | [🟢/🟡/🔴] |
| 🔍 SEO Marketing | [X]/100 | [🟢/🟡/🔴] |
| ⚡ Performance | [X]/100 | [🟢/🟡/🔴] |
| ♿ Accessibilité | [X]/100 | [🟢/🟡/🔴] |
| **TOTAL** | **[X]/100** | **[Grade]** |

---

## Résumé Exécutif

### 🏆 Points forts
- [Point 1]
- [Point 2]
- [Point 3]

### 🚨 Freins à la conversion
- [Issue 1] — Impact estimé : -[X]% conversions
- [Issue 2] — Impact estimé : -[X]% conversions
- [Issue 3] — Impact estimé : -[X]% conversions

### 💡 Quick Wins (cette semaine)
1. [Action] — Gain estimé : +[X]% conversions
2. [Action] — Gain estimé : +[X]% CTR
3. [Action] — Gain estimé : +[X]% engagement

### 📈 Impact Total Estimé
Si toutes les recommandations P0-P1 sont implémentées :
- **Taux de conversion** : [actuel]% → [estimé]% (+[X]%)
- **Leads/mois** : [actuel] → [estimé] (+[X]%)

---

## Détail par Catégorie

### 🎯 Conversion (CRO) : [X]/100

#### Above-the-Fold
[Analyse détaillée]

#### CTAs
[Analyse détaillée avec tableau]

#### Formulaires
[Analyse détaillée avec recommandations]

#### Parcours Utilisateur
[Analyse des frictions]

---

### ✍️ Copywriting : [X]/100

#### Value Proposition
[Analyse avec suggestions]

#### Headlines
[Analyse avec alternatives]

#### Social Proof
[Inventaire et recommandations]

---

### 📊 Analytics : [X]/100

#### Setup actuel
[État des lieux]

#### Events manquants
[Liste avec priorité]

#### Funnel recommandé
[Visualisation du funnel]

---

### Audits Techniques

Voir rapports détaillés :
- [SEO](./audit-seo-marketing-YYYYMMDD.md) : [X]/100
- [Performance](./audit-perf-marketing-YYYYMMDD.md) : [X]/100
- [Accessibilité](./audit-a11y-marketing-YYYYMMDD.md) : [X]/100

---

## Plan d'Action Priorisé

### 🔴 P0 - Cette semaine (impact immédiat)

#### [MKT-001] Optimiser CTA principal
- **Impact** : +[X]% CTR estimé
- **Effort** : XS (30 min)
- **Action** : Changer "[texte actuel]" → "[nouveau texte]"
- **Fichier** : `src/components/Hero.tsx:42`

#### [MKT-002] Ajouter social proof hero
- **Impact** : +[X]% confiance
- **Effort** : S (2h)
- **Action** : Ajouter section logos clients sous headline
- **Fichier** : `src/components/Hero.tsx`

### 🟠 P1 - Ce mois (amélioration significative)

#### [MKT-010] Réduire formulaire contact
[Détails]

#### [MKT-011] Implémenter tracking events
[Détails]

### 🟡 P2 - Ce trimestre (optimisation)

[Liste des actions P2]

### 🟢 P3 - Backlog

[Liste des actions P3]

---

## Hypothèses A/B Testing

| Priorité | Test | Impact estimé | Effort |
|----------|------|---------------|--------|
| 1 | [AB-001] | +[X]% conv. | XS |
| 2 | [AB-002] | +[X]% conv. | S |
| 3 | [AB-003] | +[X]% conv. | S |

[Détail de chaque hypothèse]

---

## Checklist Marketing

### Conversion
- [ ] CTA principal clair et visible
- [ ] Value prop en < 10 mots
- [ ] Social proof above-the-fold
- [ ] Formulaire ≤ 4 champs
- [ ] Thank you page optimisée

### Copywriting
- [ ] Headlines orientées bénéfices
- [ ] Texte "you-focused"
- [ ] Objections traitées
- [ ] Urgence/rareté si approprié

### Analytics
- [ ] GA4 ou alternative configuré
- [ ] Events de conversion trackés
- [ ] Funnel configuré
- [ ] Goals définis

### Technique
- [ ] LCP < 2.5s
- [ ] Mobile-friendly
- [ ] Formulaires accessibles
- [ ] SEO on-page OK

---

## Ressources

### Outils recommandés
- **Analytics** : GA4, Plausible, Fathom
- **Heatmaps** : Hotjar, Microsoft Clarity (gratuit)
- **A/B Testing** : VWO, Optimizely, Google Optimize
- **Forms** : Typeform, Tally, native
- **CRM** : HubSpot, Pipedrive

### Benchmarks industrie
| Métrique | B2B SaaS | B2C | E-commerce |
|----------|----------|-----|------------|
| Landing CVR | 2-5% | 3-7% | 1-3% |
| Form CVR | 15-25% | 20-35% | 10-20% |
| Bounce Rate | 40-60% | 35-55% | 30-50% |

---

**Audité par** : ulk marketing-maestro v1.0
**Prochaine révision** : [date + 30 jours]
```

---

## Phase 7 : Mise à jour Documentation

### 7.1 - Ajouter section Marketing à docs/spec.md

```markdown
## 📣 Marketing & Conversion

> Dernier audit : [date]
> Score global : [X]/100

### Objectifs Marketing
| Métrique | Cible | Actuel |
|----------|-------|--------|
| Taux de conversion | > 3% | [X]% |
| Bounce rate | < 50% | [X]% |
| CTR CTA principal | > 5% | [X]% |

### Issues prioritaires
- 🔴 [MKT-001] [Description]
- 🟠 [MKT-010] [Description]
```

### 7.2 - Ajouter tâches à docs/todo.md

Préfixe `#MKT-XXX` pour les tâches marketing.
