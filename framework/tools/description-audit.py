#!/usr/bin/env python3
# framework/tools/description-audit.py — Audit des descriptions agents/skills
# Usage: python3 framework/tools/description-audit.py [--output path]
# Output: docs/audits/agent-descriptions-<timestamp>.md

import os
import re
import sys
import datetime
import argparse

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))

ACTION_VERBS = re.compile(
    r'^(Use |Launch|Audit|Génère|Génère|Analyse|Analysez|Deploy|Déploie|Installe|Crée|Configure|'
    r'Surveille|Vérifie|Coordonne|Durcit|Gère|Prépare|Point |Unified|Transforms|Refactor|Run |'
    r'Build|Generate|Check|Fix|Review|Sync|Scan|Extract|Capture|Monitor|Detect|Migrate|Converts|'
    r'Sous-agent|Orchestrat|Simplifie|Valide|Planifie|Produit|Propose|Rédige|Implémente|Identifie)',
    re.IGNORECASE
)

EXCLUSION_WORDS = re.compile(
    r'\bskip\b|\bdo not use\b|\bnot for\b|\bne fait pas\b|\bpas de\b|\bNOT\b|\bDo NOT\b|\bSKIP\b',
    re.IGNORECASE
)

SYNONYM_SEP = re.compile(r' / | OR | \| ')


def extract_description(filepath: str) -> str | None:
    """Extract `description:` from YAML frontmatter (handles inline and multiline `|`)."""
    try:
        with open(filepath, encoding='utf-8') as f:
            content = f.read()
    except Exception:
        return None

    # Must start with frontmatter
    if not content.startswith('---'):
        return None

    # Grab frontmatter block
    parts = content.split('---', 2)
    if len(parts) < 3:
        return None
    fm = parts[1]

    # Multiline (`description: |` or `description: |-`)
    ml = re.search(r'^description:\s*\|-?\s*\n((?:[ \t]+.+\n?)*)', fm, re.MULTILINE)
    if ml:
        lines = ml.group(1).splitlines()
        desc = ' '.join(l.strip() for l in lines if l.strip())
        return desc

    # Inline: `description: some text` (not a block scalar marker)
    inline = re.search(r'^description:\s+(.+)$', fm, re.MULTILINE)
    if inline:
        val = inline.group(1).strip()
        if val not in ('|', '|-', '>'):
            # Strip surrounding YAML quotes if present
            if (val.startswith('"') and val.endswith('"')) or \
               (val.startswith("'") and val.endswith("'")):
                val = val[1:-1]
            return val

    return None


def score_description(desc: str) -> dict:
    """Score a description 0-10 per the 6 criteria."""
    scores = {}

    # 1. Action verb at start (2pts)
    scores['verb'] = 2 if ACTION_VERBS.match(desc) else 0

    # 2. Trigger keywords ≥ 3 significant words (2pts)
    # Count words > 4 chars (rough proxy for meaningful keywords)
    words = re.findall(r'\b[a-zA-ZÀ-ÿ]{4,}\b', desc)
    scores['keywords'] = 2 if len(set(w.lower() for w in words)) >= 5 else (1 if len(set(w.lower() for w in words)) >= 3 else 0)

    # 3. Synonyms / alternatives (1pt)
    scores['synonyms'] = 1 if SYNONYM_SEP.search(desc) or re.search(r'"[^"]+"\s*/\s*"[^"]+"', desc) else 0

    # 4. Explicit exclusions (1pt)
    scores['exclusions'] = 1 if EXCLUSION_WORDS.search(desc) else 0

    # 5. Length 80-200 chars (2pts), 50-79 or 201-350 = 1pt
    length = len(desc)
    if 80 <= length <= 200:
        scores['length'] = 2
    elif 50 <= length < 80 or 200 < length <= 350:
        scores['length'] = 1
    else:
        scores['length'] = 0

    # 6. Single responsibility — penalize if >2 coordinating conjunctions or action verbs
    conjunctions = len(re.findall(r'\b(et|and|puis|then|also|also|aussi)\b', desc, re.IGNORECASE))
    extra_verbs = len(re.findall(
        r'\b(génère|analyse|crée|déploie|configure|audite|produit|gère)\b',
        desc, re.IGNORECASE
    ))
    scores['responsibility'] = 2 if (conjunctions <= 1 and extra_verbs <= 2) else (1 if conjunctions <= 2 else 0)

    total = sum(scores.values())
    return {'total': total, 'breakdown': scores}


def collect_agents() -> list[dict]:
    agents_dir = os.path.join(ROOT, 'framework', 'agents')
    results = []

    for dirpath, _, filenames in os.walk(agents_dir):
        # Skip _shared, blueprints, bundles (non-invocable)
        if any(x in dirpath for x in ('_shared', 'blueprints', 'bundles')):
            continue
        for fname in sorted(filenames):
            if not fname.endswith('.md'):
                continue
            if fname in ('README.md',):
                continue
            # Skip protocol/reference files
            if any(x in fname for x in ['protocol', 'mastery', 'base-rules', 'registry', 'phase-grid']):
                continue
            fpath = os.path.join(dirpath, fname)
            rel = os.path.relpath(fpath, ROOT)
            desc = extract_description(fpath)
            if desc is None:
                continue
            scored = score_description(desc)
            results.append({
                'file': rel,
                'name': fname.replace('.md', ''),
                'description': desc,
                'score': scored['total'],
                'breakdown': scored['breakdown'],
                'type': 'agent',
            })
    return results


def collect_skills() -> list[dict]:
    skills_dir = os.path.join(ROOT, 'framework', 'community-skills')
    results = []

    for dirpath, _, filenames in os.walk(skills_dir):
        for fname in filenames:
            if fname != 'SKILL.md':
                continue
            fpath = os.path.join(dirpath, fname)
            rel = os.path.relpath(fpath, ROOT)
            desc = extract_description(fpath)
            if desc is None:
                continue
            skill_name = os.path.basename(dirpath)
            scored = score_description(desc)
            results.append({
                'file': rel,
                'name': skill_name,
                'description': desc,
                'score': scored['total'],
                'breakdown': scored['breakdown'],
                'type': 'skill',
            })
    return results


def rating(score: int) -> str:
    if score >= 8:
        return '🟢'
    if score >= 6:
        return '🟡'
    if score >= 4:
        return '🟠'
    return '🔴'


def render_report(items: list[dict], timestamp: str) -> str:
    lines = []
    lines.append(f'# Audit descriptions agents/skills — baseline {timestamp}')
    lines.append('')
    lines.append('Critères (0-10) : Verbe(2) · Mots-clés(2) · Synonymes(1) · Exclusions(1) · Longueur(2) · Responsabilité(2)')
    lines.append('')

    # Stats
    total = len(items)
    ge8 = sum(1 for i in items if i['score'] >= 8)
    ge6 = sum(1 for i in items if 6 <= i['score'] < 8)
    lt6 = sum(1 for i in items if i['score'] < 6)
    avg = sum(i['score'] for i in items) / total if total else 0
    agents_count = sum(1 for i in items if i['type'] == 'agent')
    skills_count = sum(1 for i in items if i['type'] == 'skill')

    lines.append(f'## Résumé')
    lines.append('')
    lines.append(f'| Stat | Valeur |')
    lines.append(f'|------|--------|')
    lines.append(f'| Total items | {total} ({agents_count} agents · {skills_count} skills) |')
    lines.append(f'| Score moyen | {avg:.1f}/10 |')
    lines.append(f'| 🟢 ≥ 8 (bon) | {ge8} ({ge8*100//total if total else 0}%) |')
    lines.append(f'| 🟡 6-7 (correct) | {ge6} ({ge6*100//total if total else 0}%) |')
    lines.append(f'| 🟠/🔴 < 6 (à réécrire) | {lt6} ({lt6*100//total if total else 0}%) |')
    lines.append('')

    # Table sorted by score asc (worst first → réécriture priority)
    sorted_items = sorted(items, key=lambda x: (x['score'], x['name']))

    lines.append('## Table complète (triée par score croissant)')
    lines.append('')
    lines.append('| Note | Score | Verbe | KW | Syn | Excl | Len | Resp | Fichier | Description (tronquée) |')
    lines.append('|------|-------|-------|----|----|------|-----|------|---------|------------------------|')

    for item in sorted_items:
        b = item['breakdown']
        desc_short = item['description'][:80].replace('|', '\\|') + ('…' if len(item['description']) > 80 else '')
        name = os.path.basename(item['file']).replace('.md', '')
        lines.append(
            f"| {rating(item['score'])} | {item['score']}/10 "
            f"| {b['verb']} | {b['keywords']} | {b['synonyms']} | {b['exclusions']} "
            f"| {b['length']} | {b['responsibility']} "
            f"| `{item['file']}` | {desc_short} |"
        )

    lines.append('')

    # Lot recommendations
    lines.append('## Priorités de réécriture')
    lines.append('')
    lines.append('### Lot A — Orchestrateurs critiques (score < 10)')
    lot_a_names = ['25-bruce', '00-godspeed', '01-shuri', '08-2b3', '11-robocop']
    for item in sorted_items:
        n = os.path.basename(item['file']).replace('.md', '')
        if any(n == la or n.endswith(la.split('-', 1)[-1]) for la in lot_a_names):
            lines.append(f"- {rating(item['score'])} **{n}** ({item['score']}/10) — `{item['description'][:100]}`")

    lines.append('')
    lines.append('### Lot B — Audits + spécialistes (score < 7)')
    audit_pattern = re.compile(r'(sargeras|ed209|vision|agathe|mathieu|frodo|killbill|harper|verify|benjamin|rodin|tony|strange|agamotto|stark)', re.IGNORECASE)
    for item in sorted_items:
        n = os.path.basename(item['file']).replace('.md', '')
        if item['score'] < 7 and audit_pattern.search(n):
            lines.append(f"- {rating(item['score'])} **{n}** ({item['score']}/10) — `{item['description'][:100]}`")

    lines.append('')
    lines.append('### Lot C — Agents internes (score < 7)')
    lot_a_names_set = {'25-bruce', '00-godspeed', '01-shuri', '08-2b3', '11-robocop'}
    for item in sorted_items:
        n = os.path.basename(item['file']).replace('.md', '')
        if item['score'] < 7 and item['type'] == 'agent' and n not in lot_a_names_set and not audit_pattern.search(n):
            lines.append(f"- {rating(item['score'])} **{n}** ({item['score']}/10) — `{item['description'][:100]}`")

    lines.append('')
    lines.append('### Lot D — Skills internes (score < 7)')
    for item in sorted_items:
        if item['score'] < 7 and item['type'] == 'skill':
            lines.append(f"- {rating(item['score'])} **{item['name']}** ({item['score']}/10) — `{item['description'][:100]}`")

    return '\n'.join(lines)


def main():
    parser = argparse.ArgumentParser(description='Audit descriptions agents/skills ulk')
    parser.add_argument('--output', help='Output file path (default: docs/audits/agent-descriptions-<ts>.md)')
    args = parser.parse_args()

    ts = datetime.datetime.now().strftime('%Y%m%d-%H%M')
    default_out = os.path.join(ROOT, 'docs', 'audits', f'agent-descriptions-{ts}.md')
    output_path = args.output or default_out

    print(f'Scanning agents...', file=sys.stderr)
    agents = collect_agents()
    print(f'  {len(agents)} agents found', file=sys.stderr)

    print(f'Scanning skills...', file=sys.stderr)
    skills = collect_skills()
    print(f'  {len(skills)} skills found', file=sys.stderr)

    all_items = agents + skills
    report = render_report(all_items, ts)

    os.makedirs(os.path.dirname(output_path), exist_ok=True)
    with open(output_path, 'w', encoding='utf-8') as f:
        f.write(report)

    print(f'Report: {output_path}', file=sys.stderr)

    # Quick summary to stdout
    total = len(all_items)
    lt6 = sum(1 for i in all_items if i['score'] < 6)
    lt7 = sum(1 for i in all_items if i['score'] < 7)
    avg = sum(i['score'] for i in all_items) / total if total else 0
    print(f'\nBaseline: {total} items · avg {avg:.1f}/10 · {lt7} à réécrire (<7) · {lt6} urgents (<6)')


if __name__ == '__main__':
    main()
