---
title: Campagne marketing technique avec Marketing Maestro
description: Auditer et optimiser une landing page, site vitrine ou présence digitale pour conversion.
agent: marketing-maestro (36)
phase: ship
duration: ~2 h
complexity: avancé
updated: 2026-04-14
---

# Campagne marketing technique avec Marketing Maestro

## Contexte

Marketing Maestro orchestre les audits de sites vitrines, landing pages et présence digitale. Il audite l'UX, SEO, performance, copywriting, et conversion. Retourne des recommandations priorisées et actionnables, pas du jargon vide.

## Prérequis

- Site vitrine live (ou prototype)
- URL accessible
- Clarté sur l'objectif (leads, ventes, signups)

## Étapes

### 1. Invoquer Marketing Maestro
```bash
/ulk:marketing-maestro
```

Marketing Maestro pose le questionnaire initial :

```
🎯 Marketing Maestro - Audit Site Vitrine

Type de site ?
- Landing page unique
- Site corporate multi-pages
- Site SaaS
- Portfolio/Agence
- E-commerce vitrine

Objectif principal ?
- Générer leads (B2B)
- Ventes directes (B2C)
- Signups SaaS
- Démonstration expertise

Budget mensuel ?
- <$100 (organic only)
- $100-500 (ads test)
- $500+ (full campaign)

Audience cible ?
- Startups
- Entreprises (10-1000 people)
- Grand groupe
```

### 2. Marketing Maestro lance l'audit complet
Il analyse automatiquement :

**UX Audit**
- Navigation clarte
- CTA visibilité et placement
- Mobile responsiveness
- Temps de chargement

**SEO Audit**
- Title/meta tags
- H1/H2/H3 structure
- Backlinks existants
- Keyword density

**Copywriting Audit**
- Headlines efficacité
- Value props clarté
- Social proof quantité
- Tone voice consistency

**Conversion Audit (CRO)**
- Form simplicity
- CTA button color/copy
- Trust signals
- Friction points

### 3. Rapport avec recommandations priorisées
Exemple output :

```
🔥 QUICK WINS (48h max)
1. CTA button color: change #ddd → #FF6B6B (red)
   Expected lift: +15% clicks
   
2. Remove "optional" from form fields
   Expected lift: +8% conversions
   
3. Add social proof (customer count/reviews)
   Expected lift: +12%

⚡ MEDIUM (1-2 semaines)
4. Optimize Core Web Vitals (LCP < 2.5s)
   Expected lift: +5% (SEO rank)
   
5. A/B test headline variants
   Current: "Build faster"
   Variant A: "Ship 10x faster"
   Variant B: "Engineers spend 10x less time on [task]"

📊 LONG-TERM (strategic)
6. Build content strategy (SEO)
   - 5-10 blog posts targeting long-tail keywords
   - Expected lift: +30% organic traffic (3 months)
```

### 4. Implémenter les quick wins
```bash
# Changement design
# Update CTA button in src/components/Hero.tsx
# Commit + deploy

# A/B test headlines
# Setup analytics event tracking
# Deploy variant to 50% traffic

# Monitor conversion rate
```

### 5. Tracker les métriques post-deploy
```bash
# Setup Google Analytics / Plausible
# Track: clicks, form submissions, conversions
# Baseline: avant changement
# After 1 week, 1 month, 3 months
```

## Variantes

- **SEO focus** : Ignorer CRO, focus sur keywords et backlinks
- **Cold outreach + landing** : Optimiser pour email/Slack + landing page
- **Product launch** : Landing + waitlist + buzz

## Exemple complet (SaaS)

```
Site: https://our-product.com
Objectif: 100 signups/mois via landing
Budget: $0 (organic)

Audit révèle:
1. Headline trop technique ("API-first workflow automation")
   → Tester: "Automate 10 hours of busywork per week"
   
2. No social proof (est. 6 mois de viabilité)
   → Ajouter: "1,500+ engineers using"
   
3. Form 5 fields (prénom, email, tel, company, ...)
   → Réduire à 2: email + company size
   
4. CTA bouton petit et gris
   → 48px hauteur, couleur primaire

Résultat après 2 semaines:
- Clicks +23%
- Form starts +18%
- Completed signups +14%
- Implied MAU from growth: ~120/mois
```

## Integrations marketing
```bash
# Resend pour email campaigns
vercel env add RESEND_API_KEY

# Analytics setup
# Plausible, Fathom, Mixpanel, etc.

# Content delivery
# Markdown blog posts → Astro static site

# A/B testing
# Vercel Edge Config pour split AB sans code
```

## Troubleshooting

| Symptôme | Cause probable | Résolution |
|----------|----------------|------------|
| Traffic pas d'augmentation | A/B pas assez de données | Laisser tourner 2+ semaines |
| Copywriting rejete | Pas assez de données | Tester 3+ variantes |
| Form conversions low | Friction trop haute | Appliquer quick wins d'abord |

## Commandes Marketing Maestro
```bash
/marketing-maestro          # Audit complet
/marketing-maestro seo      # SEO focus only
/marketing-maestro cro      # Conversion optimization
/marketing-maestro content  # Copywriting audit
```

## Voir aussi

- `30-vercel-deploy.md` — Déployer changes rapidement
- `32-github-pages-auto.md` — Auto-deploy doc site
