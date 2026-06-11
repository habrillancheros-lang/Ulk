/**
 * Sphères du Panthéon ulk — présentation (noms, glyphes, icônes) + helpers.
 *
 * Sphères : souverains | oracles | forgerons | juges | scribes |
 *           gardiens | messagers | intendants | economes
 *
 * L'appartenance d'un agent à une sphère vit dans son frontmatter
 * (`sphere:`) — source de vérité unique, propagée dans registry.json.
 * Taxonomie initiale : Obi-Wan (61) · 2026-06-08.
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


/** Ordre canonique des 9 sphères — source de vérité unique. */
export const SPHERE_ORDER: SphereSlug[] = [
  'souverains', 'oracles', 'forgerons', 'juges',
  'scribes', 'gardiens', 'messagers', 'intendants', 'economes',
];

/**
 * Résout la sphère d'un agent depuis son frontmatter (`sphere:`).
 *
 * Source de vérité : le frontmatter des agents (framework/agents/**.md),
 * propagé dans registry.json par generate-registry.cjs. Plus de mapping
 * manuel ici — leçon de la remédiation sargeras 2026-06-09 : dériver,
 * ne jamais recopier.
 *
 * Fallback : 'gardiens' si absent ou inconnu (avec warning build).
 */
export function sphereForAgent(agentId: string, fmSphere?: string | null): SphereSlug {
  if (fmSphere && fmSphere in SPHERES) return fmSphere as SphereSlug;
  console.warn(`[sphere-mapping] sphère frontmatter absente ou inconnue pour "${agentId}" (reçu: ${JSON.stringify(fmSphere)}) — fallback gardiens`);
  return 'gardiens';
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
