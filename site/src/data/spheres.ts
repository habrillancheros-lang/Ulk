/**
 * Mapping agents → 9 sphères Arcana.
 * Source de vérité : framework/agents/registry.json (lu via @registry).
 * Les catégories du registry ne correspondent pas 1:1 aux sphères — ce fichier
 * est la couche d'adaptation intentionnelle.
 */

export type SphereKey =
  | 'souverains' | 'oracles' | 'forgerons' | 'juges' | 'scribes'
  | 'gardiens' | 'messagers' | 'intendants' | 'economes';

export interface Sphere {
  key: SphereKey;
  number: string;
  name: string;
  role: string;
  img: string;
  agents: string[];
}

export const SPHERES: Sphere[] = [
  {
    key: 'souverains',
    number: 'I',
    name: 'Les Souverains',
    role: 'Orchestration',
    img: '/illustrations/souverains-duotone.webp',
    agents: ['blackemperor', 'bruce', 'loki', 'lovecraft', 'thor'],
  },
  {
    key: 'oracles',
    number: 'II',
    name: 'Les Oracles',
    role: 'Stratégie & conseil',
    img: '/illustrations/oracles-duotone.webp',
    agents: ['obiwan', 'tony', 'astride', 'agathe', 'frodo', 'benjamin'],
  },
  {
    key: 'forgerons',
    number: 'III',
    name: 'Les Forgerons',
    role: 'Build & création',
    img: '/illustrations/forgerons-duotone.webp',
    agents: ['stark', 'brique', 'khadgar', 'visual-auditor', 'happy', 'isaac', 'andreide', 'georges', 'vinci'],
  },
  {
    key: 'juges',
    number: 'IV',
    name: 'Les Juges',
    role: 'Audit & sécurité',
    img: '/illustrations/juges-duotone.webp',
    agents: ['sargeras', 'ed209', 'harper', 'harvey', 'alex', 'amiral', 'a11y-auditor', 'hardcode', 'feedback-loop', 'minitel', 'vision'],
  },
  {
    key: 'scribes',
    number: 'V',
    name: 'Les Scribes',
    role: 'Documentation',
    img: '/illustrations/scribes-duotone.webp',
    agents: ['shuri', 'strange', 'agamotto', 'analyze-astro', 'analyze-next', 'analyze-nuxt', 'analyze-spip', 'analyze-swiftui'],
  },
  {
    key: 'gardiens',
    number: 'VI',
    name: 'Les Gardiens',
    role: 'Contexte & hygiène',
    img: '/illustrations/gardiens-duotone.webp',
    agents: ['2b3', 'verify', 'robocop', 'task-runner', 'gandalf', 'godspeed', 'xavier', 'ci-guard', 'doc-reset', 'test-e2e', 'test-unit'],
  },
  {
    key: 'messagers',
    number: 'VII',
    name: 'Les Messagers',
    role: 'Sync & déploiement',
    img: '/illustrations/messagers-duotone.webp',
    agents: ['bifrost', 'brigitte', 'jean-claude', 'routine', 'deploy-aws', 'deploy-cloudflare', 'deploy-docker', 'deploy-fly', 'deploy-netlify', 'deploy-vercel'],
  },
  {
    key: 'intendants',
    number: 'VIII',
    name: 'Les Intendants',
    role: 'Infrastructure VPS',
    img: '/illustrations/intendants-duotone.webp',
    agents: [
      'orchestrateur-vps', 'audit-vps', 'securite-vps', 'reseau-vps', 'docker-vps',
      'deploiement-vps', 'cicd-vps', 'monitoring-vps', 'backups-vps', 'couts-ressources-vps',
      'incidents-vps', 'migration-vps', 'documentation-vps', 'compliance-vps',
      'cleanup-vps', 'environnements-vps', 'installateur-vps',
    ],
  },
  {
    key: 'economes',
    number: 'IX',
    name: 'Les Économes',
    role: 'Coûts & trésor',
    img: '/illustrations/economes-duotone.webp',
    agents: ['picsou'],
  },
];

export const SPHERE_BY_KEY = Object.fromEntries(SPHERES.map(s => [s.key, s])) as Record<SphereKey, Sphere>;

export function sphereForAgent(slug: string): Sphere | undefined {
  return SPHERES.find(s => s.agents.includes(slug));
}
