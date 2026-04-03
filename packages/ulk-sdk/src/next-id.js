import { resolve } from 'node:path';
import { nextId, padId } from './lib/agent-ids.js';

export function runNextId(args) {
  const repoRoot = args[0] ?? process.cwd();
  const agentsDir = resolve(repoRoot, 'agents');
  const id = nextId(agentsDir);
  console.log(`Next available agent ID: ${padId(id)} (${id})`);
}
