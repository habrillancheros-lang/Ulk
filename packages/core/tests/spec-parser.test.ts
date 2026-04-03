import { describe, it, expect } from 'vitest';
import {
  parseSpecFile,
  findSectionById,
  flattenSections,
} from '../src/parsers/spec-parser.js';

const SAMPLE_SPEC = `---
title: "Spécification projet — ulk"
type: spec
version: "3.0.1"
date: 2026-04-03
updated: 2026-04-03
status: active
author: shuri
tags:
  - specification
  - ai-toolkit
  - claude-code
---

# Spécification projet — ulk

> Document généré par l'agent Shuri (01).

---

## 1. Contexte et objectifs

### 1.1 À propos du nom

**Bruce** (nom réel **Ulk**) est un Swedish Vallhund.

### 1.2 Vision

**ulk** est un AI Development Toolkit open-source.

## 2. Problème à résoudre

### 2.1 Problèmes identifiés

| Problème | Impact |
|----------|--------|
| Claude Code sans mémoire | Perd le contexte |

### 2.2 Contraintes structurelles

- **Zéro dépendance npm**
- **CLI-first**

## 3. Architecture

Monorepo léger avec agents/.
`;

describe('parseSpecFile', () => {
  const result = parseSpecFile(SAMPLE_SPEC, 'docs/spec.md');

  it('parses frontmatter correctly', () => {
    expect(result.frontmatter.title).toBe('Spécification projet — ulk');
    expect(result.frontmatter.type).toBe('spec');
    expect(result.frontmatter.version).toBe('3.0.1');
    expect(result.frontmatter.status).toBe('active');
    expect(result.frontmatter.author).toBe('shuri');
  });

  it('parses tags array from frontmatter', () => {
    expect(result.frontmatter.tags).toEqual([
      'specification',
      'ai-toolkit',
      'claude-code',
    ]);
  });

  it('extracts document title from # heading', () => {
    expect(result.title).toBe('Spécification projet — ulk');
  });

  it('stores the file path', () => {
    expect(result.path).toBe('docs/spec.md');
  });

  it('parses top-level sections (## headings)', () => {
    expect(result.sections).toHaveLength(3);
    expect(result.sections[0].title).toBe('1. Contexte et objectifs');
    expect(result.sections[1].title).toBe('2. Problème à résoudre');
    expect(result.sections[2].title).toBe('3. Architecture');
  });

  it('assigns correct heading levels', () => {
    expect(result.sections[0].level).toBe(2);
    expect(result.sections[0].children[0].level).toBe(3);
  });

  it('nests ### sections under their parent ##', () => {
    const section1 = result.sections[0];
    expect(section1.children).toHaveLength(2);
    expect(section1.children[0].title).toBe('1.1 À propos du nom');
    expect(section1.children[1].title).toBe('1.2 Vision');
  });

  it('includes content between headings', () => {
    const aboutName = result.sections[0].children[0];
    expect(aboutName.content).toContain('Swedish Vallhund');
  });

  it('generates section IDs from titles', () => {
    expect(result.sections[0].id).toBe('1-contexte-et-objectifs');
    expect(result.sections[0].children[0].id).toBe('11-propos-du-nom');
  });

  it('handles section with table content', () => {
    const problems = result.sections[1].children[0];
    expect(problems.title).toBe('2.1 Problèmes identifiés');
    expect(problems.content).toContain('| Problème | Impact |');
  });

  it('handles section with list content', () => {
    const constraints = result.sections[1].children[1];
    expect(constraints.title).toBe('2.2 Contraintes structurelles');
    expect(constraints.content).toContain('- **Zéro dépendance npm**');
  });

  it('handles leaf sections without children', () => {
    const arch = result.sections[2];
    expect(arch.children).toHaveLength(0);
    expect(arch.content).toContain('Monorepo léger');
  });
});

describe('findSectionById', () => {
  const result = parseSpecFile(SAMPLE_SPEC);

  it('finds top-level section by ID', () => {
    const found = findSectionById(result.sections, '1-contexte-et-objectifs');
    expect(found).toBeDefined();
    expect(found!.title).toBe('1. Contexte et objectifs');
  });

  it('finds nested section by ID', () => {
    const found = findSectionById(result.sections, '12-vision');
    expect(found).toBeDefined();
    expect(found!.title).toBe('1.2 Vision');
  });

  it('returns undefined for non-existent ID', () => {
    const found = findSectionById(result.sections, 'does-not-exist');
    expect(found).toBeUndefined();
  });
});

describe('flattenSections', () => {
  const result = parseSpecFile(SAMPLE_SPEC);

  it('returns all sections in depth-first order', () => {
    const flat = flattenSections(result.sections);
    // 3 top-level + 2 children of section 1 + 2 children of section 2 = 7
    expect(flat).toHaveLength(7);
    expect(flat[0].title).toBe('1. Contexte et objectifs');
    expect(flat[1].title).toBe('1.1 À propos du nom');
    expect(flat[2].title).toBe('1.2 Vision');
    expect(flat[3].title).toBe('2. Problème à résoudre');
  });
});

describe('edge cases', () => {
  it('handles content without frontmatter', () => {
    const content = `# My Project

## Overview

Some content here.`;
    const result = parseSpecFile(content);
    expect(result.frontmatter).toEqual({});
    expect(result.title).toBe('My Project');
    expect(result.sections).toHaveLength(1);
    expect(result.sections[0].title).toBe('Overview');
  });

  it('handles empty content', () => {
    const result = parseSpecFile('');
    expect(result.frontmatter).toEqual({});
    expect(result.title).toBe('');
    expect(result.sections).toHaveLength(0);
  });

  it('handles content with only frontmatter', () => {
    const content = `---
title: Test
version: "1.0"
---

`;
    const result = parseSpecFile(content);
    expect(result.frontmatter.title).toBe('Test');
    expect(result.title).toBe('Test');
    expect(result.sections).toHaveLength(0);
  });

  it('parses tags array via regex fallback when inArray path is not triggered', () => {
    // The tags array in SAMPLE_SPEC uses the regex-based fallback (lines 69-76)
    const content = `---
title: Project
tags:
  - foo
  - bar
  - baz
---

# Project
`;
    const result = parseSpecFile(content);
    expect(result.frontmatter.tags).toEqual(['foo', 'bar', 'baz']);
  });

  it('uses frontmatter title when no # heading is present', () => {
    const content = `---
title: From Frontmatter
---

## Section Only
`;
    const result = parseSpecFile(content);
    expect(result.title).toBe('From Frontmatter');
    expect(result.sections).toHaveLength(1);
  });

  it('handles deeply nested headings (h4)', () => {
    const content = `## Top

### Sub

#### Deep

Content here.`;
    const result = parseSpecFile(content);
    expect(result.sections).toHaveLength(1);
    expect(result.sections[0].children).toHaveLength(1);
    expect(result.sections[0].children[0].children).toHaveLength(1);
    expect(result.sections[0].children[0].children[0].level).toBe(4);
  });

  it('handles multiple top-level ## sections without children', () => {
    const content = `## Alpha

Content A.

## Beta

Content B.

## Gamma

Content C.`;
    const result = parseSpecFile(content);
    expect(result.sections).toHaveLength(3);
    expect(result.sections[0].content).toContain('Content A.');
    expect(result.sections[1].title).toBe('Beta');
    expect(result.sections[2].children).toHaveLength(0);
  });

  it('stores default file path when none is provided', () => {
    const result = parseSpecFile('# Title');
    expect(result.path).toBe('docs/spec.md');
  });

  it('handles frontmatter with quoted values', () => {
    const content = `---
title: "Quoted Title"
status: 'draft'
---

`;
    const result = parseSpecFile(content);
    expect(result.frontmatter.title).toBe('Quoted Title');
    expect(result.frontmatter.status).toBe('draft');
  });

  it('generates correct section IDs for special characters', () => {
    const content = `## Section — With Dashes & Symbols!

Content.`;
    const result = parseSpecFile(content);
    // toSectionId strips non-word/space/dash chars, replaces spaces with dashes
    expect(result.sections[0].id).toMatch(/^section/);
  });
});
