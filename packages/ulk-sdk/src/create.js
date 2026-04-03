import { writeFileSync, existsSync, mkdirSync } from 'node:fs';
import { resolve, join } from 'node:path';
import { nextId, padId } from './lib/agent-ids.js';
import { agentTemplate } from './lib/template.js';

const DEFAULT_TOOLS = 'Read, Glob, Grep, Bash, Write';

export function runCreate(args) {
  const name = args[0];
  if (!name) {
    console.error('Usage: ulk-sdk create <agent-name> [--model opus|sonnet] [--tools "..."] [--description "..."] [--repo <path>]');
    process.exit(1);
  }

  // Parse flags
  const flags = parseFlags(args.slice(1));
  const repoRoot = resolve(flags['--repo'] ?? process.cwd());
  const model = flags['--model'] ?? 'sonnet';
  const tools = flags['--tools'] ?? DEFAULT_TOOLS;
  const description = flags['--description'] ?? `[TODO: describe what ${name} does and when to invoke it]`;

  const agentsDir = join(repoRoot, 'agents');
  const commandsDir = join(repoRoot, 'commands', 'agents');

  if (!existsSync(agentsDir)) {
    console.error(`agents/ directory not found at ${agentsDir}`);
    console.error('Are you running from a ulk repository root? Use --repo <path> if needed.');
    process.exit(1);
  }

  const id = nextId(agentsDir);
  const paddedId = padId(id);
  const slug = `${paddedId}-${name}`;
  const filename = `${slug}.md`;

  const content = agentTemplate({ id: paddedId, name, description, model, tools });

  // Write agents/NN-name.md
  const agentPath = join(agentsDir, filename);
  if (existsSync(agentPath)) {
    console.error(`File already exists: ${agentPath}`);
    process.exit(1);
  }
  writeFileSync(agentPath, content, 'utf8');
  console.log(`  ✅ Created: agents/${filename}`);

  // Mirror to commands/agents/ if the directory exists
  if (existsSync(commandsDir)) {
    const commandPath = join(commandsDir, filename);
    writeFileSync(commandPath, content, 'utf8');
    console.log(`  ✅ Created: commands/agents/${filename}`);
  }

  console.log(`
Agent #${id} scaffolded: ${name}

Next steps:
  1. Edit agents/${filename} — fill in the description and phases
  2. Run: ulk-sdk validate agents/${filename}
  3. Run: ./install.sh to register the agent globally
`);
}

function parseFlags(args) {
  const flags = {};
  for (let i = 0; i < args.length; i++) {
    const arg = args[i];
    if (arg.startsWith('--') && i + 1 < args.length && !args[i + 1].startsWith('--')) {
      flags[arg] = args[++i];
    }
  }
  return flags;
}
