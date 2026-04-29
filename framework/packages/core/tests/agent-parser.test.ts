import { describe, it, expect } from 'vitest';
import {
  parseAgentFile,
  CAVEMAN_PROMPT,
} from '../src/parsers/agent-parser.js';

// --- Fixtures ---

const AGENT_WITH_CAVEMAN = `---
name: 2b3
type: custom-command
description: End-of-session checkpoint. Non-interactive.
tools: View, Read, Grep, Glob, Bash, Write, Edit
model: sonnet
phase: ship
caveman: true
invocation: /ulk:2b3 or "2b3"
---

# 2b3 — Routine de Fin de Session

## Phase 0 : Reconnaissance
`;

const AGENT_WITHOUT_CAVEMAN = `---
name: bruce
type: custom-command
description: Product Manager orchestrator
tools: View, Read, Grep, Glob, Bash, Write, Edit, Task
model: opus
phase: orchestrator
invocation: /ulk:bruce or "bruce"
---

# Bruce — Product Manager

## Phase 0 : Diagnostic
`;

const AGENT_NO_FRONTMATTER = `# Standalone Agent

No frontmatter here.
`;

const AGENT_CAVEMAN_FALSE = `---
name: vision
caveman: false
---

# Vision
`;

// --- Tests ---

describe('parseAgentFile', () => {
  describe('frontmatter parsing', () => {
    it('parses name, model, phase from frontmatter', () => {
      const result = parseAgentFile(AGENT_WITH_CAVEMAN, 'agents/session/08-2b3.md');
      expect(result.frontmatter.name).toBe('2b3');
      expect(result.frontmatter.model).toBe('sonnet');
      expect(result.frontmatter.phase).toBe('ship');
      expect(result.frontmatter.invocation).toBe('/ulk:2b3 or "2b3"');
    });

    it('parses caveman: true as boolean true', () => {
      const result = parseAgentFile(AGENT_WITH_CAVEMAN);
      expect(result.frontmatter.caveman).toBe(true);
    });

    it('parses caveman: false as boolean false', () => {
      const result = parseAgentFile(AGENT_CAVEMAN_FALSE);
      expect(result.frontmatter.caveman).toBe(false);
    });

    it('returns empty frontmatter when no --- block', () => {
      const result = parseAgentFile(AGENT_NO_FRONTMATTER);
      expect(result.frontmatter).toEqual({});
    });
  });

  describe('hasCaveman flag', () => {
    it('is true when caveman: true in frontmatter', () => {
      const result = parseAgentFile(AGENT_WITH_CAVEMAN);
      expect(result.hasCaveman).toBe(true);
    });

    it('is false when caveman field is absent', () => {
      const result = parseAgentFile(AGENT_WITHOUT_CAVEMAN);
      expect(result.hasCaveman).toBe(false);
    });

    it('is false when caveman: false', () => {
      const result = parseAgentFile(AGENT_CAVEMAN_FALSE);
      expect(result.hasCaveman).toBe(false);
    });

    it('is false when no frontmatter', () => {
      const result = parseAgentFile(AGENT_NO_FRONTMATTER);
      expect(result.hasCaveman).toBe(false);
    });
  });

  describe('caveman prompt injection', () => {
    it('prepends CAVEMAN_PROMPT to content when caveman: true', () => {
      const result = parseAgentFile(AGENT_WITH_CAVEMAN);
      expect(result.content.startsWith(CAVEMAN_PROMPT)).toBe(true);
    });

    it('separates CAVEMAN_PROMPT from body with double newline', () => {
      const result = parseAgentFile(AGENT_WITH_CAVEMAN);
      expect(result.content).toContain(`${CAVEMAN_PROMPT}\n\n`);
    });

    it('body follows caveman prompt in content', () => {
      const result = parseAgentFile(AGENT_WITH_CAVEMAN);
      expect(result.content).toContain('# 2b3 — Routine de Fin de Session');
    });

    it('does not inject caveman prompt when caveman is absent', () => {
      const result = parseAgentFile(AGENT_WITHOUT_CAVEMAN);
      expect(result.content).not.toContain('Output style: terse');
      expect(result.content).toContain('# Bruce — Product Manager');
    });

    it('does not inject caveman prompt when caveman: false', () => {
      const result = parseAgentFile(AGENT_CAVEMAN_FALSE);
      expect(result.content).not.toContain('Output style: terse');
    });
  });

  describe('body field', () => {
    it('contains raw body without caveman prompt regardless of caveman flag', () => {
      const result = parseAgentFile(AGENT_WITH_CAVEMAN);
      expect(result.body).not.toContain('Output style: terse');
      expect(result.body).toContain('# 2b3 — Routine de Fin de Session');
    });

    it('equals content when caveman is false', () => {
      const result = parseAgentFile(AGENT_WITHOUT_CAVEMAN);
      expect(result.body).toBe(result.content);
    });
  });

  describe('path field', () => {
    it('stores provided file path', () => {
      const result = parseAgentFile(AGENT_WITH_CAVEMAN, 'agents/session/08-2b3.md');
      expect(result.path).toBe('agents/session/08-2b3.md');
    });

    it('defaults to empty string when no path provided', () => {
      const result = parseAgentFile(AGENT_WITH_CAVEMAN);
      expect(result.path).toBe('');
    });
  });
});

describe('CAVEMAN_PROMPT', () => {
  it('contains all required output style directives', () => {
    expect(CAVEMAN_PROMPT).toContain('Output style: terse');
    expect(CAVEMAN_PROMPT).toContain('Phase reports: one-liner or table');
    expect(CAVEMAN_PROMPT).toContain('Final report: compact table');
    expect(CAVEMAN_PROMPT).toContain('Commit message: conventional format');
    expect(CAVEMAN_PROMPT).toContain('On errors/blocks: preserve technical details');
  });

  it('instructs to not compress on errors/blocks', () => {
    expect(CAVEMAN_PROMPT).toContain('Do not compress');
  });
});
