/**
 * agent-icons — maps each ulk agent to a Carbon Design System icon.
 *
 * Strategy:
 *   1. `byKey` — hand-picked icons for flagship / named agents, keyed by
 *      the agent filename base minus its digit prefix (e.g. "25-bruce.md" → "bruce").
 *   2. `byPhase` — fallback using the agent's lifecycle phase frontmatter.
 *   3. `DEFAULT_ICON` — last-resort fallback.
 *
 * Icons sourced from @iconify-json/carbon (Apache-2.0, IBM).
 * Browse: https://icon-sets.iconify.design/carbon/
 */

const PREFIX = 'carbon';

/** Flagship agents — hand-picked Carbon icons that match the agent's role. */
const byKey: Record<string, string> = {
  // Orchestrators
  bruce: 'bot',                                // AI orchestrator (Vallhund mascot)
  blackemperor: 'badge',                       // emperor / authority
  lovecraft: 'face-mask',                      // eldritch horror, hidden face
  orchestrateur: 'rotate-360',

  // Diagnostic & health
  godspeed: 'compass',
  gandalf: 'magic-wand-filled',
  agamotto: 'time',                            // Eye of Agamotto = time stone

  // Documentation pipeline
  shuri: 'notebook',
  friday: 'information-filled',
  strange: 'book',
  'claude-md-optimizer': 'document-blank',
  registry: 'folder-open',
  documentation: 'book',
  obsidian: 'notebook-reference',
  'obsidian-vault': 'notebook-reference',

  // Build & execute
  'task-runner': 'task',
  robocop: 'bot',
  tony: 'tool-kit',
  rodin: 'help-filled',                        // Socratic — questions
  sensei: 'education',
  'project-decomposer': 'tree-view',
  'legacy-revival': 'renew',

  // Audits & review
  vision: 'view-filled',
  sargeras: 'warning-alt-filled',              // legendary 10-axis audit
  'perf-auditor': 'meter-alt',
  'a11y-auditor': 'accessibility',
  'seo-auditor': 'search',
  'visual-auditor': 'image-search',
  'backoffice-auditor': 'data-base',
  'frontend-qa': 'screen',
  'shadcn-migrator': 'arrows-horizontal',
  astride: 'star',
  amiral: 'direction-curve',
  cutkiller: 'cut',
  'tools-checker': 'tools',
  'analyze-astro': 'code',
  'analyze-next': 'code',
  'analyze-nuxt': 'code',
  'analyze-spip': 'code',
  'analyze-swiftui': 'apple',

  // Design / frontend
  stark: 'color-palette',
  brique: 'paint-brush',
  'pencil-generator': 'pen',
  'svg-analyzer': 'image',

  // Mobile
  andreide: 'mobile',
  isaac: 'apple',
  happy: 'face-satisfied',
  'blueprint-mobile': 'mobile',
  'bundle-mobile': 'mobile',
  'blueprint-saas': 'application-web',
  'bundle-frontend': 'application-web',
  'bundle-backend': 'data-base',

  // Sync & sessions
  '2b3': 'flag',
  bifrost: 'data-share',
  brigitte: 'email',
  ranma: 'renew',

  // Ship / deploy
  'deploy-aws': 'cloud-services',
  'deploy-cloudflare': 'cloud',
  'deploy-netlify': 'cloud-upload',
  'deploy-vercel': 'lightning',
  'deploy-docker': 'container-image',
  'marketing-maestro': 'bullhorn',
  picsou: 'piggy-bank',

  // Tests
  'test-unit': 'chemistry',
  'test-e2e': 'chemistry-reference',

  // VPS ops
  'reseau-vps': 'network-3',
  'securite-vps': 'security',
  'compliance-vps': 'enterprise',
  'monitoring-vps': 'activity',
  'backups-vps': 'archive',
  'incidents-vps': 'warning-alt',
  'migration-vps': 'data-share',
  'cleanup-vps': 'clean',
  'environnements-vps': 'cube',
  'installateur-vps': 'package',
  'couts-ressources-vps': 'currency-dollar',
  'deploiement-vps': 'cloud-upload',
  'docker-vps': 'container-image',
  'cicd-vps': 'continuous-integration',
  'audit-vps': 'view-filled',
  'documentation-vps': 'book',
  'orchestrateur-vps': 'rotate-360',
  'frontend-orchestrateur': 'rotate-360',

  // Specials / new agents
  routine: 'calendar',
  'ci-guard': 'gateway-security',
  'context-audit': 'meter',
  killbill: 'currency-dollar',
  xavier: 'user-identification',
  ed209: 'security',
  alex: 'music',                              // 23 ans en festival, conseiller-auditeur musitech
  agathe: 'text-creation',                    // DA — typo, mise en page, design system
  mdr: 'strategy-play',                       // Senior Product Strategist
  frodo: 'group',                             // 5 cohortes générationnelles × 5 dimensions
  'jean-claude': 'chat-bot',                  // agent support virtuel — triage issues gh/Linear
};

/** Lifecycle-phase fallback icons. */
const byPhase: Record<string, string> = {
  define: 'idea',
  plan: 'calendar',
  build: 'code',
  verify: 'chemistry',
  review: 'view',
  ship: 'rocket',
  orchestrator: 'rotate-360',
  unclassified: 'cube',
};

const DEFAULT_ICON = 'cube';

/**
 * Derive the mapping key from an agent id ("orchestrators/25-bruce" → "bruce").
 */
function keyFromId(id: string): string {
  const base = id.split('/').pop() ?? id;
  return base.replace(/^\d+-/, '');
}

/**
 * Resolve the full Iconify name (`prefix:icon`) for an agent.
 */
export function iconForAgent(id: string, phase?: string): string {
  const key = keyFromId(id);
  const primary = phase?.split(',')[0]?.trim() ?? '';
  const name =
    byKey[key] ??
    byPhase[primary] ??
    byPhase.unclassified ??
    DEFAULT_ICON;
  return `${PREFIX}:${name}`;
}

/** Fallback name only, without prefix — for debugging. */
export function iconNameForAgent(id: string, phase?: string): string {
  return iconForAgent(id, phase).replace(`${PREFIX}:`, '');
}
