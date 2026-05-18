# generational-audit

Skill + agent pour auditer un projet tech sous angle générationnel (Boomers, Gen X, Millennials, Gen Z, Gen Alpha).

## Structure

```
generational-audit/
├── SKILL.md                    # Méthodologie, à charger en premier
├── AGENT.md                    # Spécification de l'agent
├── references/                 # Données par cohorte (sourcées)
│   ├── boomers.md
│   ├── gen-x.md
│   ├── millennials.md
│   ├── gen-z.md
│   └── gen-alpha.md
├── criteria/                   # Dimensions d'évaluation
│   ├── ui-patterns.md
│   ├── interaction-models.md
│   ├── accessibility.md
│   ├── content-density.md
│   └── trust-signals.md
├── templates/
│   ├── audit-report.md         # Template markdown
│   └── audit-schema.json       # Schéma JSON
└── scripts/
    └── validate.py             # Validation du JSON produit
```

## Utilisation

### Côté skill (méthodologie)

Charger `SKILL.md` puis références et critères avant tout audit.

### Côté agent (exécution)

L'agent `generational-auditor` :
1. Demande marché géographique et cible
2. Lit le code source (si fourni) et l'URL rendue (si fournie)
3. Score 5 dimensions × 5 générations
4. Produit `report.md` et `report.json`
5. Valide le JSON contre le schéma

### Sorties

- **Markdown** : rapport lisible humain
- **JSON** : exploitable par d'autres outils (dashboards, intégration CI, comparaison versions)

## Sources principales

- Nielsen Norman Group (NN/g)
- Pew Research Center
- Baymard Institute
- WebAIM
- WCAG 2.2 / EAA / RGAA
- CNIL, ICO (régulateurs européens)
- Common Sense Media (Gen Alpha)

Toutes les affirmations générationnelles dans la skill sont sourcées et datées.

## Limites

- Les générations sont des moyennes, pas des déterminismes
- Sources principalement occidentales (US/EU)
- Mises à jour annuelles recommandées (les usages numériques évoluent vite)

## Prochaines évolutions possibles

- Intégration Lighthouse / Axe pour audit accessibilité automatisé
- Comparaison entre versions (avant/après refonte)
- Profils sectoriels (e-commerce, culturel, B2B, fintech) avec pondérations adaptées
- Localisation (autres marchés que FR/EU)
