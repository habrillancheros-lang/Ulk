/**
 * agent-icons — maps each ulk agent to a streamline-pixel icon name.
 *
 * Strategy:
 *   1. `byKey` — hand-picked icons for flagship / named agents, keyed by
 *      the agent filename base minus its digit prefix (e.g. "25-bruce.md" → "bruce").
 *   2. `byPhase` — fallback using the agent's lifecycle phase frontmatter.
 *   3. `DEFAULT_ICON` — last-resort fallback.
 *
 * All icon names below have been verified against the installed
 * @iconify-json/streamline-pixel pack (662 icons, CC BY 4.0).
 */

const PREFIX = 'streamline-pixel';

/** Flagship agents — hand-picked icons that match the agent's personality/role. */
const byKey: Record<string, string> = {
  // Orchestrators
  bruce: 'pet-animals-dog', // "Petit mais costaud" — Swedish Vallhund
  blackemperor: 'interface-essential-crown',
  lovecraft: 'entertainment-events-hobbies-horror-ghost',
  orchestrateur: 'interface-essential-cog-double',

  // Diagnostic & health
  godspeed: 'interface-essential-safari-compass',
  gandalf: 'design-magic-wand',
  agamotto: 'interface-essential-clock', // Eye of Agamotto = time stone

  // Documentation pipeline
  shuri: 'content-files-note-book',
  friday: 'interface-essential-information-circle-1',
  strange: 'content-files-archive-books-1', // reverse doc — ancient tomes
  'claude-md-optimizer': 'content-files-notepad',
  registry: 'content-files-folder-open',
  documentation: 'content-files-book',
  obsidian: 'content-files-archive-books-2',
  'obsidian-vault': 'content-files-archive-books-2',

  // Build & execute
  'task-runner': 'interface-essential-hammer-1',
  robocop: 'technology-robot-ai',
  tony: 'interface-essential-cog-search',
  rodin: 'interface-essential-question-help-circle-1', // Socratic
  sensei: 'school-science-graduation-cap',
  'project-decomposer': 'design-color-palette-sample',
  'legacy-revival': 'interface-essential-refresh',

  // Audits & review
  vision: 'interface-essential-view-eye',
  sargeras: 'interface-essential-skull-1', // legendary 10-axis audit
  'perf-auditor': 'interface-essential-flash',
  'a11y-auditor': 'interface-essential-heart-favorite',
  'seo-auditor': 'interface-essential-search-1',
  'visual-auditor': 'interface-essential-paginate-filter-picture',
  'backoffice-auditor': 'coding-apps-websites-database',
  'frontend-qa': 'interface-essential-view-eye',
  'shadcn-migrator': 'internet-network-arrow-sync',
  astride: 'interface-essential-crown', // snob review
  amiral: 'map-navigation-compass-direction',
  cutkiller: 'interface-essential-hammer-2',
  'tools-checker': 'interface-essential-wrench-1',
  'analyze-astro': 'coding-apps-websites-programming-hold-code',
  'analyze-next': 'coding-apps-websites-programming-hold-code',
  'analyze-nuxt': 'coding-apps-websites-programming-hold-code',
  'analyze-spip': 'coding-apps-websites-programming-hold-code',
  'analyze-swiftui': 'coding-apps-websites-android',

  // Design / frontend
  stark: 'design-color-palette-2', // design system engineer-in-chief
  brique: 'design-color-brush-paint',
  'pencil-generator': 'design-pencil',
  'svg-analyzer': 'design-color-palette-sample',

  // Mobile
  fluke: 'coding-apps-websites-android',
  steve: 'mobile-phone',
  happy: 'interface-essential-heart-favorite',
  'blueprint-mobile': 'mobile-phone',
  'bundle-mobile': 'mobile-phone',
  'blueprint-saas': 'coding-app-website-ui',
  'bundle-frontend': 'coding-app-website-ui',
  'bundle-backend': 'coding-apps-websites-database',

  // Sync & sessions
  '2b3': 'interface-essential-flag',
  bifrost: 'interface-essential-synchronize-arrows-square-1',
  brigitte: 'chat-email',
  ranma: 'internet-network-arrow-sync',

  // Ship / deploy
  'deploy-aws': 'business-products-boat-success',
  'deploy-cloudflare': 'internet-network-cloud-off',
  'deploy-netlify': 'internet-network-upload',
  'deploy-vercel': 'interface-essential-flash',
  'deploy-docker': 'internet-network-upload',
  'marketing-maestro': 'interface-essential-speaker-announce',
  picsou: 'business-products-money',

  // Tests
  'test-unit': 'school-science-test-flask',
  'test-e2e': 'school-science-test-flask',

  // VPS ops
  'reseau-vps': 'internet-network-wifi-monitor',
  'securite-vps': 'coding-apps-websites-shield-lock',
  'compliance-vps': 'business-products-cash-shield',
  'monitoring-vps': 'health-monitor-heart-beat',
  'backups-vps': 'content-files-archive-books-2',
  'incidents-vps': 'interface-essential-alert',
  'migration-vps': 'internet-network-arrow-sync',
  'cleanup-vps': 'interface-essential-wrench-2',
  'environnements-vps': 'interface-essential-cog-browser',
  'installateur-vps': 'interface-essential-cog-hand-give',
  'couts-ressources-vps': 'business-products-money',
  'deploiement-vps': 'internet-network-upload',
  'docker-vps': 'coding-apps-websites-plugin',
  'cicd-vps': 'internet-network-arrow-sync',
  'audit-vps': 'interface-essential-view-eye',
  'documentation-vps': 'content-files-book',
  'orchestrateur-vps': 'interface-essential-cog-double',
  'frontend-orchestrateur': 'interface-essential-cog-double',
};

/** Lifecycle-phase fallback icons. */
const byPhase: Record<string, string> = {
  define: 'content-files-pencil-brush',
  plan: 'interface-essential-calendar-date',
  build: 'interface-essential-hammer-1',
  verify: 'school-science-test-flask',
  review: 'interface-essential-view-eye',
  ship: 'business-products-boat-success',
  orchestrator: 'interface-essential-crown',
  unclassified: 'design-color-palette-sample',
};

const DEFAULT_ICON = 'design-color-palette-sample';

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
