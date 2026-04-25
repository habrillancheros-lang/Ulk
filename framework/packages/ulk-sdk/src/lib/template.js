/**
 * Generate a new agent markdown file from the given options.
 */
export function agentTemplate({ id, name, description, model, tools, invocation }) {
  const fm = [
    `---`,
    `name: ${name}`,
    `type: custom-command`,
    `description: |`,
    `  ${description}`,
    `tools: ${tools}`,
    `model: ${model}`,
    `invocation: /ulk:${name} or "${name}"`,
    `---`,
  ].join('\n');

  return `${fm}

# ${titleCase(name)} — [Short tagline]

> Brief description of the agent's purpose and philosophy.

## Mission

Describe what this agent does and when to use it.

## Phase 1 : [First Phase Name]

[Describe the first phase of the agent's work here.]

## Phase 2 : [Second Phase Name]

[Describe the second phase here.]

## Rapport Final

\`\`\`
[Agent name] — terminé ✅

Résumé :
  [Key outcome 1]
  [Key outcome 2]
\`\`\`
`;
}

function titleCase(str) {
  return str
    .split(/[-_]/)
    .map((w) => w.charAt(0).toUpperCase() + w.slice(1))
    .join(' ');
}
