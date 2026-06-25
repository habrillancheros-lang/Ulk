/**
 * generate-content.mjs
 * Lit framework/agents/registry.json et génère src/content/agents/<slug>/index.md
 * pour chaque agent actif. Idempotent — ne réécrit pas si le fichier existe déjà.
 *
 * Usage : npm run gen
 */

import { readFileSync, mkdirSync, writeFileSync, existsSync } from 'node:fs';
import { join, dirname, fileURLToPath } from 'node:path';

const __dir = dirname(fileURLToPath(import.meta.url));
const root  = join(__dir, '..');
const reg   = JSON.parse(readFileSync(join(root, '../framework/agents/registry.json'), 'utf8'));

// Mapping agent slug → sphère (depuis src/data/spheres.ts, copie statique)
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

let created = 0;
let skipped = 0;

// Numérotation séquentielle 01–78 par ordre d'id dans le registry
const sortedAgents = [...reg.agents]
  .filter(a => a.name)
  .sort((a, b) => (a.id ?? 999) - (b.id ?? 999));

sortedAgents.forEach((agent, idx) => {
  const slug   = agent.name;
  const number = String(idx + 1).padStart(2, '0');
  const sphere = SPHERE_MAP[slug] ?? 'gardiens';
  const sphereName = SPHERE_NAMES[sphere];
  const model  = agent.model ?? 'sonnet';
  const invocation = agent.invocation ?? `/ulk:${slug}`;
  const desc   = agent.description ?? '';

  const dir    = join(root, 'src/content/agents', slug);
  const target = join(dir, 'index.md');

  if (existsSync(target)) { skipped++; return; }

  mkdirSync(dir, { recursive: true });

  const frontmatter = [
    '---',
    `title: "${agent.name}"`,
    `number: "${number}"`,
    `sphere: "${sphere}"`,
    `model: "${model}"`,
    `description: "${desc.replace(/"/g, '\\"')}"`,
    `invocation: "${invocation}"`,
    '---',
    '',
    `> **${sphereName}** · Agent ${number}`,
    '',
    desc,
    '',
  ].join('\n');

  writeFileSync(target, frontmatter, 'utf8');
  created++;
});

console.log(`✓ ${created} agents créés · ${skipped} ignorés (déjà existants)`);
