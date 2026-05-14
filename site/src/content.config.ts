/**
 * Content Collections config — ulk
 *
 * Two collections sourced directly from the monorepo:
 *   - `agents` : agents/**​/[0-9][0-9]-*.md  (only numbered agent files)
 *   - `docs`   : docs/**​/*.md                (all docs)
 *
 * Schemas are deliberately permissive (`.passthrough()`, most fields optional)
 * so the first build doesn't trip on historical frontmatter variations.
 * Tighten later once conventions are unified.
 */

import { defineCollection } from 'astro:content';
import { glob } from 'astro/loaders';
import { z } from 'astro/zod';

// ——— Agents ————————————————————————————————————————————————
const agents = defineCollection({
  loader: glob({
    pattern: '**/[0-9][0-9]-*.md',
    base: '../framework/agents',
  }),
  schema: z
    .object({
      name: z.string().optional(),
      description: z.string().optional(),
      tools: z.union([z.string(), z.array(z.string())]).optional(),
      model: z.string().optional(),
      color: z.string().optional(),
      // Phase is free-form to accept multi-phase values like "define, plan".
      phase: z.string().optional(),
      type: z.string().optional(),
      extends: z.array(z.string()).optional(),
      memory: z.string().optional(),
      invocation: z.string().optional(),
    })
    .passthrough(),
});

// ——— Docs ——————————————————————————————————————————————————
const docs = defineCollection({
  loader: glob({
    pattern: '**/*.md',
    base: '../docs',
  }),
  schema: z
    .object({
      title: z.string().optional(),
      description: z.string().optional(),
      updated: z.union([z.string(), z.date()]).optional(),
      project: z.string().optional(),
      version: z.string().optional(),
    })
    .passthrough(),
});

// ——— Blog ——————————————————————————————————————————————————
const blog = defineCollection({
  loader: glob({
    pattern: '[0-9][0-9]-*.md',
    base: '../docs/presentation/blog',
  }),
  schema: z
    .object({
      titre: z.string().optional(),
      slug: z.string().optional(),
      ordre: z.number().optional(),
      date: z.union([z.string(), z.date()]).optional(),
      auteur: z.string().optional(),
      tags: z.array(z.string()).optional(),
      duree_lecture: z.string().optional(),
    })
    .passthrough(),
});

export const collections = { agents, docs, blog };
