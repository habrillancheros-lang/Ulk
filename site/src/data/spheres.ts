/**
 * Mapping agents → 9 sphères Arcana.
 * Source de vérité : framework/agents/registry.json (lu via @registry).
 * Les catégories du registry ne correspondent pas 1:1 aux sphères — ce fichier
 * est la couche d'adaptation intentionnelle.
 */

export type SphereKey =
  | 'souverains' | 'oracles' | 'forgerons' | 'juges' | 'scribes'
  | 'gardiens' | 'messagers' | 'intendants' | 'economes';

/**
 * Archétypes produit (Boris Cherny, 2026) — axe orthogonal aux sphères :
 * les sphères découpent par fonction, les archétypes par moment du cycle
 * de vie produit. Voir docs/research/archetypes-cherny-2026-06-30.md.
 * prototyper → builder → sweeper → grower → maintainer
 */
export type Archetype =
  | 'prototyper' | 'builder' | 'sweeper' | 'grower' | 'maintainer';

export interface Sphere {
  key: SphereKey;
  number: string;
  name: string;
  role: string;
  img: string;
  agents: string[];
  /** Archétype Cherny dominant de la sphère (centre de gravité du cycle de vie). */
  archetype: Archetype;
}

export const SPHERES: Sphere[] = [
  {
    key: 'souverains',
    number: 'I',
    name: 'Les Souverains',
    role: 'Orchestration',
    img: '/illustrations/souverains-thumb.webp',
    agents: ['blackemperor', 'bruce', 'loki', 'lovecraft', 'thor'],
    archetype: 'grower',
  },
  {
    key: 'oracles',
    number: 'II',
    name: 'Les Oracles',
    role: 'Stratégie & conseil',
    img: '/illustrations/oracles-thumb.webp',
    agents: ['obiwan', 'tony', 'astride', 'agathe', 'frodo', 'benjamin'],
    archetype: 'grower',
  },
  {
    key: 'forgerons',
    number: 'III',
    name: 'Les Forgerons',
    role: 'Build & création',
    img: '/illustrations/forgerons-thumb.webp',
    agents: ['stark', 'brique', 'khadgar', 'visual-auditor', 'happy', 'isaac', 'andreide', 'georges', 'vinci'],
    archetype: 'builder',
  },
  {
    key: 'juges',
    number: 'IV',
    name: 'Les Juges',
    role: 'Audit & sécurité',
    img: '/illustrations/juges-thumb.webp',
    agents: ['sargeras', 'ed209', 'harper', 'harvey', 'alex', 'amiral', 'a11y-auditor', 'hardcode', 'feedback-loop', 'minitel', 'vision'],
    archetype: 'maintainer',
  },
  {
    key: 'scribes',
    number: 'V',
    name: 'Les Scribes',
    role: 'Documentation',
    img: '/illustrations/scribes-thumb.webp',
    agents: ['shuri', 'strange', 'agamotto', 'analyze-astro', 'analyze-next', 'analyze-nuxt', 'analyze-spip', 'analyze-swiftui'],
    archetype: 'sweeper',
  },
  {
    key: 'gardiens',
    number: 'VI',
    name: 'Les Gardiens',
    role: 'Contexte & hygiène',
    img: '/illustrations/gardiens-thumb.webp',
    agents: ['2b3', 'verify', 'robocop', 'task-runner', 'gandalf', 'godspeed', 'xavier', 'ci-guard', 'doc-reset', 'test-e2e', 'test-unit'],
    archetype: 'sweeper',
  },
  {
    key: 'messagers',
    number: 'VII',
    name: 'Les Messagers',
    role: 'Sync & déploiement',
    img: '/illustrations/messagers-thumb.webp',
    agents: ['bifrost', 'brigitte', 'jean-claude', 'routine', 'deploy-aws', 'deploy-cloudflare', 'deploy-docker', 'deploy-fly', 'deploy-netlify', 'deploy-vercel'],
    archetype: 'maintainer',
  },
  {
    key: 'intendants',
    number: 'VIII',
    name: 'Les Intendants',
    role: 'Infrastructure VPS',
    img: '/illustrations/intendants-thumb.webp',
    agents: [
      'orchestrateur-vps', 'audit-vps', 'securite-vps', 'reseau-vps', 'docker-vps',
      'deploiement-vps', 'cicd-vps', 'monitoring-vps', 'backups-vps', 'couts-ressources-vps',
      'incidents-vps', 'migration-vps', 'documentation-vps', 'compliance-vps',
      'cleanup-vps', 'environnements-vps', 'installateur-vps',
    ],
    archetype: 'maintainer',
  },
  {
    key: 'economes',
    number: 'IX',
    name: 'Les Économes',
    role: 'Coûts & trésor',
    img: '/illustrations/economes-thumb.webp',
    agents: ['picsou'],
    archetype: 'maintainer',
  },
];

export const SPHERE_BY_KEY = Object.fromEntries(SPHERES.map(s => [s.key, s])) as Record<SphereKey, Sphere>;

export function sphereForAgent(slug: string): Sphere | undefined {
  return SPHERES.find(s => s.agents.includes(slug));
}

/** Sphères dont l'archétype Cherny dominant correspond. */
export function spheresForArchetype(archetype: Archetype): Sphere[] {
  return SPHERES.filter(s => s.archetype === archetype);
}
