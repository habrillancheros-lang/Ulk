/**
 * Content Collections config — ulk
 *
 *   - `agents`   : framework/agents/**​/[0-9][0-9]-*.md
 *   - `docs`     : docs/**​/*.md  (full tree, for internal use)
 *   - `siteDocs` : docs/site-docs/*.md  (public docs pages)
 *   - `blog`     : docs/presentation/blog/[0-9][0-9]-*.md  (FR)
 *   - `blogEn`   : docs/presentation/blog/en/*.md  (EN)
 */

import { defineCollection } from 'astro:content';
import { glob } from 'astro/loaders';
import { z } from 'astro/zod';

// ——— Agents ————————————————————————————————————————————————
const agents = defineCollection({
  loader: glob({
    // Agents numérotés + bundles opt-in (analyze/deploy/test, sans préfixe
    // numérique — [a-z] exclut les README.md). _archived/ exclu explicitement :
    // le loader glob ne filtre PAS les répertoires underscore (fuite constatée
    // 2026-06-10 — 21 agents archivés publiés en pages fantômes).
    pattern: ['**/[0-9][0-9]-*.md', '{analyze,deploy,test}/[a-z]*.md', '!_archived/**'],
    base: '../framework/agents',
  }),
  schema: z
    .object({
      name: z.string().optional(),
      description: z.string().optional(),
      tools: z.union([z.string(), z.array(z.string())]).optional(),
      model: z.string().optional(),
      color: z.string().optional(),
      phase: z.string().optional(),
      type: z.string().optional(),
      extends: z.array(z.string()).optional(),
      memory: z.string().optional(),
      invocation: z.string().optional(),
      durability: z.string().optional(),
      sunset_when: z.string().optional(),
      handoffs: z.array(z.string()).optional(),
      sphere: z.string().optional(),
      epithet: z.string().optional(),
    })
    .passthrough(),
});

// ——— Docs (public subtrees only — excludes backlog, audits, _memory, research, rewrite) ——
const docs = defineCollection({
  loader: glob({
    pattern: '{guides,site-docs,meta,presentation/blog}/**/*.md',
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

// ——— Site Docs (public docs pages) ————————————————————————
const siteDocs = defineCollection({
  loader: glob({
    pattern: '*.md',
    base: '../docs/site-docs',
  }),
  schema: z
    .object({
      title: z.string().optional(),
      description: z.string().optional(),
      lang: z.string().optional(),
      date: z.union([z.string(), z.date()]).optional(),
    })
    .passthrough(),
});

// ——— Blog FR ———————————————————————————————————————————————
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

// ——— Blog EN ———————————————————————————————————————————————
const blogEn = defineCollection({
  loader: glob({
    pattern: '*.md',
    base: '../docs/presentation/blog/en',
  }),
  schema: z
    .object({
      title: z.string().optional(),
      slug: z.string().optional(),
      ordre: z.number().optional(),
      date: z.union([z.string(), z.date()]).optional(),
      author: z.string().optional(),
      tags: z.array(z.string()).optional(),
      reading_time: z.string().optional(),
    })
    .passthrough(),
});

export const collections = { agents, docs, siteDocs, blog, blogEn };
