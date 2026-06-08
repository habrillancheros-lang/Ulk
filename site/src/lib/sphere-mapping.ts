/**
 * Mapping agent-id → sphère du Panthéon ulk
 * Produit par Obi-Wan (61) · 2026-06-08
 *
 * Sphères : souverains | oracles | forgerons | juges | scribes |
 *           gardiens | messagers | intendants | economes
 *
 * Les IDs Astro correspondent au chemin relatif depuis framework/agents/
 * sans l'extension .md, pour les fichiers matchant [0-9][0-9]-*.md.
 * Ex : "orchestrators/25-bruce", "session/08-2b3", "vps/01-audit"
 */

export type SphereSlug =
  | 'souverains' | 'oracles' | 'forgerons' | 'juges' | 'scribes'
  | 'gardiens'   | 'messagers' | 'intendants' | 'economes';

export interface SphereInfo {
  slug:     SphereSlug;
  name:     string;   // "Les Souverains"
  subtitle: string;   // sous-titre technique
  glyph:    string;   // glyphe unicode
  icon:     string;   // SVG inline (24×24, currentColor)
}

export const SPHERES: Record<SphereSlug, SphereInfo> = {
  souverains: {
    slug: 'souverains', name: 'Les Souverains', subtitle: 'Orchestration', glyph: '◼',
    icon: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="square" stroke-linejoin="miter" aria-hidden="true"><path d="M4 16L4 11L8 15L12 7L16 15L20 11L20 16"/><rect x="4" y="16" width="16" height="4"/></svg>`,
  },
  oracles: {
    slug: 'oracles', name: 'Les Oracles', subtitle: 'Stratégie & conseil', glyph: '◈',
    icon: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="square" stroke-linejoin="miter" aria-hidden="true"><path d="M2 12Q7 5 12 5Q17 5 22 12Q17 19 12 19Q7 19 2 12Z"/><polygon points="12,9 15,15 9,15"/></svg>`,
  },
  forgerons: {
    slug: 'forgerons', name: 'Les Forgerons', subtitle: 'Build & création', glyph: '⬡',
    icon: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="square" stroke-linejoin="miter" aria-hidden="true"><rect x="3" y="3" width="9" height="7"/><line x1="9" y1="10" x2="18" y2="20"/><rect x="3" y="18" width="9" height="3"/></svg>`,
  },
  juges: {
    slug: 'juges', name: 'Les Juges', subtitle: 'Audit & sécurité', glyph: '⚖',
    icon: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="square" stroke-linejoin="miter" aria-hidden="true"><line x1="12" y1="3" x2="12" y2="20"/><line x1="8" y1="20" x2="16" y2="20"/><line x1="4" y1="8" x2="20" y2="8"/><polyline points="4,8 3,13 8,13"/><polyline points="20,8 21,13 16,13"/></svg>`,
  },
  scribes: {
    slug: 'scribes', name: 'Les Scribes', subtitle: 'Documentation', glyph: '◧',
    icon: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="square" stroke-linejoin="miter" aria-hidden="true"><rect x="5" y="5" width="14" height="14"/><ellipse cx="12" cy="5" rx="7" ry="2"/><ellipse cx="12" cy="19" rx="7" ry="2"/><line x1="8" y1="10" x2="16" y2="10"/><line x1="8" y1="13" x2="16" y2="13"/></svg>`,
  },
  gardiens: {
    slug: 'gardiens', name: 'Les Gardiens', subtitle: 'Contexte & hygiène', glyph: '◉',
    icon: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="square" stroke-linejoin="miter" aria-hidden="true"><path d="M12 3L20 7L20 15L12 21L4 15L4 7Z"/><line x1="12" y1="8" x2="12" y2="16"/><line x1="8" y1="12" x2="16" y2="12"/></svg>`,
  },
  messagers: {
    slug: 'messagers', name: 'Les Messagers', subtitle: 'Sync & déploiement', glyph: '⇄',
    icon: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="square" stroke-linejoin="miter" aria-hidden="true"><line x1="3" y1="8" x2="21" y2="8"/><polyline points="15,4 21,8 15,12"/><line x1="21" y1="16" x2="3" y2="16"/><polyline points="9,12 3,16 9,20"/></svg>`,
  },
  intendants: {
    slug: 'intendants', name: 'Les Intendants', subtitle: 'Infrastructure', glyph: '▤',
    icon: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="square" stroke-linejoin="miter" aria-hidden="true"><rect x="3" y="3" width="18" height="5"/><rect x="3" y="10" width="18" height="5"/><rect x="3" y="17" width="18" height="4"/><circle cx="6" cy="5.5" r="0.75" fill="currentColor" stroke="none"/><circle cx="6" cy="12.5" r="0.75" fill="currentColor" stroke="none"/><circle cx="6" cy="19" r="0.75" fill="currentColor" stroke="none"/></svg>`,
  },
  economes: {
    slug: 'economes', name: 'Les Économes', subtitle: 'Coûts & trésor', glyph: '⦿',
    icon: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="square" aria-hidden="true"><circle cx="12" cy="12" r="9"/><circle cx="12" cy="12" r="4.5"/></svg>`,
  },
};

/**
 * Mapping agent-id (Astro content collection) → sphère.
 * L'id Astro est le chemin relatif depuis framework/agents/ sans .md.
 * Pattern glob : **\/[0-9][0-9]-*.md
 */
export const AGENT_SPHERE: Record<string, SphereSlug> = {
  /* ── Les Souverains ── */
  'orchestrators/25-bruce':              'souverains',
  'orchestrators/18-blackemperor':       'souverains',
  'orchestrators/74-thor':               'souverains',
  'orchestrators/75-loki':               'souverains',
  'orchestrators/47-lovecraft':          'souverains',
  'orchestrators/35-project-decomposer': 'souverains',

  /* ── Les Oracles ── */
  'orchestrators/61-obiwan':    'oracles',
  'orchestrators/50-tony':      'oracles',
  'session/46-rodin':           'oracles',
  'analyze/64-benjamin':        'oracles',
  'audit/40-astride':           'oracles',

  /* ── Les Forgerons ── */
  'mobile/27-isaac':              'forgerons',
  'mobile/48-andreide':              'forgerons',
  'mobile/49-happy':              'forgerons',
  'docs/71-georges':              'forgerons',
  'frontend/31-ranma':            'forgerons',
  'frontend/58-stark':            'forgerons',
  'frontend/01-brique':           'forgerons',
  'frontend/05-svg-analyzer':     'forgerons',
  'frontend/06-pencil-generator': 'forgerons',

  /* ── Les Juges ── */
  'audit/45-sargeras':              'juges',
  'audit/52-ed209':                 'juges',
  'audit/05-vision':                'juges',
  'audit/66-harper':                'juges',
  'audit/73-harvey':                'juges',
  'audit/06-a11y-auditor':          'juges',
  'audit/07-perf-auditor':          'juges',
  'audit/32-seo-auditor':           'juges',
  'audit/62-frodo':                 'juges',
  'audit/60-agathe':                'juges',
  'audit/67-minitel':               'juges',
  'audit/41-amiral':                'juges',
  'audit/59-alex':                  'juges',
  'audit/42-claude-md-optimizer':   'juges',
  'audit/72-hardcode':              'juges',
  'audit/69-feedback-loop':         'juges',
  'audit/70-skills-radar':          'juges',
  'frontend/02-frontend-qa':        'juges',
  'frontend/03-visual-auditor':     'juges',
  'frontend/04-backoffice-auditor': 'juges',
  'frontend/07-shadcn-migrator':    'juges',

  /* ── Les Scribes ── */
  'docs/01-shuri':              'scribes',
  'docs/16-strange':            'scribes',
  'docs/09-friday':             'scribes',
  'docs/17-agamotto':           'scribes',
  'docs/39-obsidian-vault':     'scribes',
  'docs/36-marketing-maestro':  'scribes',
  'session/68-doc-reset':       'scribes',

  /* ── Les Gardiens ── */
  'session/00-godspeed':    'gardiens',
  'session/34-gandalf':     'gardiens',
  'session/57-xavier':      'gardiens',
  'session/08-2b3':         'gardiens',
  'session/11-robocop':     'gardiens',
  'session/65-verify':      'gardiens',
  'routines/54-ci-guard':   'gardiens',
  'session/55-context-audit': 'gardiens',
  'audit/43-tools-checker': 'gardiens',
  'audit/63-code-graph':    'gardiens',
  'session/04-task-runner': 'gardiens',
  'session/38-sensei':      'gardiens',

  /* ── Les Messagers ── */
  'sync/21-bifrost':      'messagers',
  'sync/24-brigitte':     'messagers',
  'routines/53-routine':  'messagers',
  'session/63-jean-claude': 'messagers',

  /* ── Les Intendants ── */
  'vps/00-orchestrateur':    'intendants',
  'vps/01-audit':            'intendants',
  'vps/02-securite':         'intendants',
  'vps/03-reseau':           'intendants',
  'vps/04-docker':           'intendants',
  'vps/05-deploiement':      'intendants',
  'vps/06-cicd':             'intendants',
  'vps/07-monitoring':       'intendants',
  'vps/08-backups':          'intendants',
  'vps/09-couts-ressources': 'intendants',
  'vps/10-incidents':        'intendants',
  'vps/11-migration':        'intendants',
  'vps/12-documentation':    'intendants',
  'vps/13-compliance':       'intendants',
  'vps/14-cleanup':          'intendants',
  'vps/15-environnements':   'intendants',
  'vps/16-installateur':     'intendants',

  /* ── Les Économes ── */
  'audit/26-picsou':    'economes',
  'audit/56-killbill':  'economes',
  'audit/51-cutkiller': 'economes',

  /* ── Orchestrateurs frontend ── */
  'frontend/00-orchestrateur': 'forgerons',
};

/** Ordre canonique des 9 sphères — source de vérité unique. */
export const SPHERE_ORDER: SphereSlug[] = [
  'souverains', 'oracles', 'forgerons', 'juges',
  'scribes', 'gardiens', 'messagers', 'intendants', 'economes',
];

/** Résout la sphère d'un agent. Fallback : 'gardiens' si inconnu. */
export function sphereForAgent(agentId: string): SphereSlug {
  if (!(agentId in AGENT_SPHERE)) {
    console.warn(`[sphere-mapping] agent non mappé : "${agentId}" — fallback gardiens`);
  }
  return AGENT_SPHERE[agentId] ?? 'gardiens';
}

/** Rang divin basé sur le modèle de l'agent. */
export function rankForModel(model: string | undefined): 'major' | 'deity' | 'messenger' {
  const m = (model ?? '').toLowerCase();
  if (m.includes('opus'))  return 'major';
  if (m.includes('haiku')) return 'messenger';
  return 'deity';
}

/** Badge texte pour le rang. */
export function rankLabel(rank: 'major' | 'deity' | 'messenger'): string {
  return { major: 'Opus ◆', deity: 'Sonnet ◇', messenger: 'Haiku ·' }[rank];
}

/** Rang affichage lisible. */
export function rankDisplay(rank: 'major' | 'deity' | 'messenger'): string {
  return { major: 'Dieu majeur', deity: 'Divinité', messenger: 'Messager' }[rank];
}

/** Durabilité d'un agent — lue depuis le frontmatter ou le registry. */
export function isMortal(durability: string | undefined): boolean {
  const d = (durability ?? '').toLowerCase();
  return d === 'compensatory' || d === 'compensateur';
}
