/**
 * generate-content.mjs
 * Lit framework/agents/registry.json et génère :
 *   src/content/agents/<sphère>/<slug>/index.md
 *   src/content/agents/<sphère>/<slug>/media/.gitkeep
 *
 * Classement par sphère selon spheres.ts (source de vérité du site).
 * Idempotent — ne réécrit pas si index.md existe déjà.
 *
 * Usage : npm run gen
 */

import { readFileSync, mkdirSync, writeFileSync, existsSync } from 'node:fs';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const __dir = dirname(fileURLToPath(import.meta.url));
const root  = join(__dir, '..');
const reg   = JSON.parse(readFileSync(join(root, '../framework/agents/registry.json'), 'utf8'));

// Source de vérité : spheres.ts — adaptation intentionnelle registry→site
const SPHERE_MAP = {
  blackemperor: 'souverains', bruce: 'souverains', loki: 'souverains', lovecraft: 'souverains', thor: 'souverains',
  obiwan: 'oracles', tony: 'oracles', astride: 'oracles', agathe: 'oracles', frodo: 'oracles', benjamin: 'oracles',
  stark: 'forgerons', brique: 'forgerons', khadgar: 'forgerons', 'visual-auditor': 'forgerons',
  happy: 'forgerons', isaac: 'forgerons', andreide: 'forgerons', georges: 'forgerons', vinci: 'forgerons',
  sargeras: 'juges', ed209: 'juges', harper: 'juges', harvey: 'juges', alex: 'juges', amiral: 'juges',
  'a11y-auditor': 'juges', hardcode: 'juges', 'feedback-loop': 'juges', minitel: 'juges', vision: 'juges',
  shuri: 'scribes', strange: 'scribes', agamotto: 'scribes',
  'analyze-astro': 'scribes', 'analyze-next': 'scribes', 'analyze-nuxt': 'scribes',
  'analyze-spip': 'scribes', 'analyze-swiftui': 'scribes',
  '2b3': 'gardiens', verify: 'gardiens', robocop: 'gardiens', 'task-runner': 'gardiens',
  gandalf: 'gardiens', godspeed: 'gardiens', xavier: 'gardiens',
  'ci-guard': 'gardiens', 'doc-reset': 'gardiens', 'test-e2e': 'gardiens', 'test-unit': 'gardiens',
  bifrost: 'messagers', brigitte: 'messagers', 'jean-claude': 'messagers', routine: 'messagers',
  'deploy-aws': 'messagers', 'deploy-cloudflare': 'messagers', 'deploy-docker': 'messagers',
  'deploy-fly': 'messagers', 'deploy-netlify': 'messagers', 'deploy-vercel': 'messagers',
  'orchestrateur-vps': 'intendants', 'audit-vps': 'intendants', 'securite-vps': 'intendants',
  'reseau-vps': 'intendants', 'docker-vps': 'intendants', 'deploiement-vps': 'intendants',
  'cicd-vps': 'intendants', 'monitoring-vps': 'intendants', 'backups-vps': 'intendants',
  'couts-ressources-vps': 'intendants', 'incidents-vps': 'intendants', 'migration-vps': 'intendants',
  'documentation-vps': 'intendants', 'compliance-vps': 'intendants', 'cleanup-vps': 'intendants',
  'environnements-vps': 'intendants', 'installateur-vps': 'intendants',
  picsou: 'economes',
};

const SPHERE_NAMES = {
  souverains: 'Les Souverains', oracles: 'Les Oracles', forgerons: 'Les Forgerons',
  juges: 'Les Juges', scribes: 'Les Scribes', gardiens: 'Les Gardiens',
  messagers: 'Les Messagers', intendants: 'Les Intendants', economes: 'Les Économes',
};

const SPHERE_ROLES = {
  souverains: 'Orchestration', oracles: 'Stratégie & conseil', forgerons: 'Build & création',
  juges: 'Audit & sécurité', scribes: 'Documentation', gardiens: 'Contexte & hygiène',
  messagers: 'Sync & déploiement', intendants: 'Infrastructure VPS', economes: 'Coûts & trésor',
};

// Numérotation globale dans l'ordre spheres.ts (cohérence avec [sphere].astro)
const SPHERE_ORDER = ['souverains','oracles','forgerons','juges','scribes','gardiens','messagers','intendants','economes'];
const ALL_AGENTS_ORDERED = SPHERE_ORDER.flatMap(s =>
  Object.entries(SPHERE_MAP).filter(([, sphere]) => sphere === s).map(([slug]) => slug)
);

let created = 0;
let skipped = 0;

const sortedAgents = [...reg.agents].filter(a => a.name).sort((a, b) => (a.id ?? 999) - (b.id ?? 999));

sortedAgents.forEach(agent => {
  const slug       = agent.name;
  const sphere     = SPHERE_MAP[slug] ?? 'gardiens';
  const sphereName = SPHERE_NAMES[sphere];
  const sphereRole = SPHERE_ROLES[sphere];

  const globalIndex = ALL_AGENTS_ORDERED.indexOf(slug);
  const number = String(globalIndex + 1).padStart(2, '0');

  const model      = agent.model ?? 'sonnet';
  const invocation = agent.invocation ?? `/ulk:${slug}`;
  const desc       = agent.description ?? '';
  const epithet    = agent.epithet ?? '';
  const durability = agent.durability ?? 'amplificateur';
  const toolsCount = Array.isArray(agent.tools) ? agent.tools.length : 0;
  const budget     = agent.context_budget ?? null;

  const agentDir = join(root, 'src/content/agents', sphere, slug);
  const target   = join(agentDir, 'index.md');
  const mediaDir = join(agentDir, 'media');

  if (existsSync(target)) { skipped++; return; }

  mkdirSync(agentDir, { recursive: true });
  mkdirSync(mediaDir, { recursive: true });
  writeFileSync(join(mediaDir, '.gitkeep'), '', 'utf8');

  // Première invocation canonique (avant espace/virgule/or)
  const invocationShort = invocation.split(/[\s,]|( or )/)[0];

  const lines = [
    '---',
    `title: "${epithet || slug}"`,
    `description: "${desc.replace(/"/g, '\\"').slice(0, 200)}"`,
    `number: "${number}"`,
    `sphere: "${sphere}"`,
    `model: "${model}"`,
    `invocation: "${invocationShort}"`,
    `durability: "${durability}"`,
    '---',
    '',
    `> **${sphereName}** · ${sphereRole} · Agent ${number}`,
    '',
    `## ${slug}`,
    '',
  ];

  if (epithet) lines.push(`*${epithet}*`, '');
  lines.push(desc, '');
  lines.push(
    '## Invocation',
    '',
    '```bash',
    invocationShort,
    '```',
    '',
    `**Modèle** : \`${model}\` · **Tools** : ${toolsCount}${budget ? ` · **Budget** : ${budget.toLocaleString('fr-FR')} tokens` : ''}`,
    '',
  );

  writeFileSync(target, lines.join('\n'), 'utf8');
  created++;
});

console.log(`✓ ${created} agents créés · ${skipped} ignorés (déjà existants)`);
console.log(`  Structure : src/content/agents/<sphère>/<slug>/index.md + media/`);
