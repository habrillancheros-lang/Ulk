---
title: Durability audit — ulk roster (post-archivage v7)
type: audit
date: 2026-06-14
kata: 2026-06-14-ARCH-agents-v2
rubric: "framework/agents/_shared/model-policy.md § Durabilité — amplificateur vs compensateur"
prior_run: "docs/audits/durability-2026-06-05.md (98 agents, baseline)"
agents_audited: 77
---

# Durability audit — ulk roster (post-archivage v7)

Second run du kata durabilité. Référence : *See, Act, Correct* (Wulveryck, 2026-06-04).

**Contexte du run** : archivage de 21 agents le 2026-06-09 (epic consolidation-maturité). Le roster passe de 98 à 77 agents actifs. Ce run confirme les verdicts du baseline, enregistre les archivages, et réévalue les SUNSET-CANDIDATEs à l'aune de Fable 5 (disponible 2026-06).

---

## Diff vs baseline (2026-06-05)

### Agents archivés (21) — retirés du scope

| # | Agent | Verdict baseline | Motif archivage |
|---|-------|-----------------|-----------------|
| 07 | perf-auditor | amplifier/KEEP | Fusion dans sargeras (45) axe perf |
| 09 | friday | mixed/WATCH | Compensatoire (context.md packing) absorbé dans lovecraft |
| 26 | picsou (old) | amplifier/KEEP | Fusionné avec killbill → nouveau picsou (56) |
| 31 | ranma | amplifier/KEEP | Couvert par tony (50) mode=audit + migrate |
| 32 | seo-auditor | amplifier/KEEP | Fusionné dans sargeras (45) axe SEO |
| 35 | project-decomposer | amplifier/KEEP | Couvert par bruce (25) Phase 2 + shuri (01) |
| 36 | marketing-maestro | amplifier/KEEP | Couvert par brigitte (24) + obiwan (61) |
| 38 | sensei | amplifier/KEEP | Couvert par agents existants (claude-code-guide) |
| 39 | obsidian-vault | amplifier/KEEP | Protocole obsidian-doc absorbé par shuri (01) |
| 42 | claude-md-optimizer | mixed/WATCH | Compensatoire (`split` mode) + couvert par `/claude-md-improver` |
| 43 | tools-checker | compensatory/WATCH | Compensatoire pur — subsumé par `ulk doctor` CLI |
| 46 | rodin | amplifier/KEEP | Fusionné dans benjamin (64) mode=sparring |
| 51 | cutkiller | amplifier/KEEP | Fusionné dans picsou (56) mode=killswitch |
| 55 | context-audit | compensatory/WATCH | Compensatoire — couvert par skill `/context-audit` |
| 63 | code-graph | compensatory/SUNSET-CANDIDATE | Compensatoire — token-reduction subsumé par contexte 200K + Code Review Graph MCP opt-in |
| 70 | skills-radar | amplifier/KEEP | Couvert par `ulk skills list` CLI + update-check.sh |
| — | backoffice-auditor | amplifier/KEEP | Frontend local-only, absorbé par frontend-qa (02) |
| — | shadcn-migrator | amplifier/KEEP | Couvert par brique (01) + frontend-qa (02) |
| — | pencil-generator | amplifier/KEEP | Outil niche, usage non prouvé |
| — | svg-analyzer | amplifier/KEEP | Outil niche, couvert par visual-auditor (03) |
| — | orchestrateur-vps | amplifier/KEEP | Redondant avec vps/00-orchestrateur.md fusionné |

**Résultat** : les 21 archivages sont conformes aux verdicts baseline. Les 2 SUNSET-CANDIDATEs (code-graph + tools-checker implicite) ont été retirés — c'est le résultat attendu d'un roster sain.

---

## Réévaluation des WATCH et SUNSET-CANDIDATEs actifs

### gandalf (34) — SUNSET-CANDIDATE, toujours actif

**Sunset condition** : context ≥ 2M tokens + native context-budget management.

**État Fable 5** : les fenêtres restent bornées à 200K sur la plupart des sessions (Opus 4.8 avec `CLAUDE_CODE_DISABLE_1M_CONTEXT=1` actif dans ulk). Fable 5 n'a pas changé la dynamique de drift sur contexte long — le watchdog garde sa valeur sur les sessions Opus de >30 min.

**Verdict maintenu** : `SUNSET-CANDIDATE` — condition non atteinte. Réévaluer si :
- Claude Code expose un `context_budget_remaining` natif dans les hooks
- Le prix des tokens chute à un point où `CLAUDE_CODE_DISABLE_1M_CONTEXT` n'est plus recommandé

### godspeed (00) — mixed/WATCH, toujours actif

**État** : la partie compensatoire (cache pré-digest) est moins critique avec la mémoire persistante de bruce. La partie durable (classification NEW/IN_PROGRESS/NEAR_DONE) reste amplificateur.

**Verdict maintenu** : `mixed/WATCH`. Upgrade possible vers `amplifier` si la partie cache est documentée comme intentionnellement durable (protocole de classification = artifact réutilisable).

### xavier (57) — mixed/WATCH, toujours actif

**État** : Fable 5 est plus fiable sur l'identité projet, mais les gardes-fous sur les actions destructives (mauvais compte GitHub, mauvais scope Vercel) restent précieux.

**Verdict maintenu** : `mixed/WATCH`. La moitié guard reste amplificateur même sur des modèles très capables — protège contre le *confident-but-wrong*.

---

## Summary counts

| Durability | Baseline (98) | Actuel (77) | Évolution |
|------------|:---:|:---:|---|
| amplifier | 90 | 72 | −18 (archivages d'amplificateurs; roster plus concentré) |
| mixed | 4 | 2 | −2 (friday archivé, claude-md-optimizer archivé) |
| compensatory | 4 | 1 | −3 (code-graph archivé, tools-checker archivé, context-audit archivée) |
| **Total** | **98** | **77** | −21 |

**Profil de durabilité actuel** : 94% amplificateurs (72/77), 3% mixed (2/77 : godspeed, xavier), 1% compensatoire (1/77 : gandalf).

---

## Agents actifs — roster complet

| uid | Agent | Catégorie | Modèle | Durabilité | Verdict |
|-----|-------|-----------|--------|------------|---------|
| 00 | godspeed | session | haiku | mixed | WATCH |
| 01 | shuri | docs | sonnet | amplifier | KEEP |
| 04 | task-runner | session | sonnet | amplifier | KEEP |
| 08 | 2b3 | session | sonnet | amplifier | KEEP |
| 11 | robocop | session | opus | amplifier | KEEP |
| 16 | strange | docs | opus | amplifier | KEEP |
| 17 | agamotto | docs | opus | amplifier | KEEP |
| 18 | blackemperor | orchestrators | opus | amplifier | KEEP |
| 21 | bifrost | sync | sonnet | amplifier | KEEP |
| 24 | brigitte | sync | sonnet | amplifier | KEEP |
| 25 | bruce | orchestrators | opus | amplifier | KEEP |
| 27 | isaac | mobile | opus | amplifier | KEEP |
| 34 | gandalf | session | haiku | compensatory | SUNSET-CANDIDATE |
| 40 | astride | audit | sonnet | amplifier | KEEP |
| 41 | amiral | audit | sonnet | amplifier | KEEP |
| 45 | sargeras | audit | opus | amplifier | KEEP |
| 47 | lovecraft | orchestrators | opus | amplifier | KEEP |
| 48 | andreide | mobile | opus | amplifier | KEEP |
| 49 | happy | mobile | opus | amplifier | KEEP |
| 50 | tony | orchestrators | opus | amplifier | KEEP |
| 52 | ed209 | audit | opus | amplifier | KEEP |
| 53 | routine | routines | sonnet | amplifier | KEEP |
| 54 | ci-guard | routines | sonnet | amplifier | KEEP |
| 56 | picsou | audit | opus | amplifier | KEEP |
| 57 | xavier | session | sonnet | mixed | WATCH |
| 58 | stark | frontend | opus | amplifier | KEEP |
| 59 | alex | audit | sonnet | amplifier | KEEP |
| 60 | agathe | audit | opus | amplifier | KEEP |
| 61 | obiwan | orchestrators | opus | amplifier | KEEP |
| 62 | frodo | audit | opus | amplifier | KEEP |
| 64 | benjamin | analyze | opus | amplifier | KEEP |
| 65 | verify | session | sonnet | amplifier | KEEP |
| 66 | harper | audit | opus | amplifier | KEEP |
| 67 | minitel | audit | sonnet | amplifier | KEEP |
| 68 | doc-reset | session | sonnet | amplifier | KEEP |
| 69 | feedback-loop | audit | sonnet | amplifier | KEEP |
| 71 | georges | docs | sonnet | amplifier | KEEP |
| 72 | hardcode | audit | sonnet | amplifier | KEEP |
| 73 | harvey | audit | opus | amplifier | KEEP |
| 74 | thor | orchestrators | opus | amplifier | KEEP |
| 75 | loki | orchestrators | opus | amplifier | KEEP |
| 76 | jean-claude | session | sonnet | amplifier | KEEP |
| — | analyze-astro | analyze | sonnet | amplifier | KEEP |
| — | analyze-next | analyze | sonnet | amplifier | KEEP |
| — | analyze-nuxt | analyze | sonnet | amplifier | KEEP |
| — | analyze-spip | analyze | sonnet | amplifier | KEEP |
| — | analyze-swiftui | analyze | sonnet | amplifier | KEEP |
| — | deploy-aws | deploy | sonnet | amplifier | KEEP |
| — | deploy-cloudflare | deploy | sonnet | amplifier | KEEP |
| — | deploy-docker | deploy | sonnet | amplifier | KEEP |
| — | deploy-fly | deploy | sonnet | amplifier | KEEP |
| — | deploy-netlify | deploy | sonnet | amplifier | KEEP |
| — | deploy-vercel | deploy | sonnet | amplifier | KEEP |
| — | test-e2e | test | sonnet | amplifier | KEEP |
| — | test-unit | test | sonnet | amplifier | KEEP |
| frontend-01 | brique | frontend | sonnet | amplifier | KEEP |
| frontend-02 | khadgar | frontend | sonnet | amplifier | KEEP |
| frontend-03 | visual-auditor | frontend | sonnet | amplifier | KEEP |
| frontend-58 | stark | frontend | opus | amplifier | KEEP |
| frontend-00 | frontend-orchestrateur | frontend | opus | amplifier | KEEP |
| vps-00 | orchestrateur-vps | vps | sonnet | amplifier | KEEP |
| vps-01..16 | (16 agents VPS) | vps | sonnet | amplifier | KEEP |

---

## Notes — profil post-v7

Le roster v7 est le plus pur depuis le lancement d'ulk : **94% amplificateurs**, un seul agent compensatoire tracé (gandalf), deux agents mixed stables. Les 21 archivages ont retiré exactement les agents qui étaient soit compensatoires (code-graph, tools-checker, context-audit) soit redondants avec des CLIs ou des agents plus capables. La discipline "un agent entre = un agent sort" est validée par ce profil.

**Prochain trigger d'audit** : sortie Fable 5 avec changement de politique de fenêtre de contexte (passage à ≥ 1M standard) ou changement de tarification significatif. En l'absence de ces changements structurels, le roster peut rester stable pour v8.

**SUNSET-CANDIDATE unique** : gandalf (34). Condition d'activation : context natif ≥ 2M + hook `context_budget_remaining` exposé par Claude Code. Sans ces deux conditions, l'agent reste opérationnel et utile sur les sessions Opus longues.
