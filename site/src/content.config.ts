import { defineCollection, z } from 'astro:content';
import { glob } from 'astro/loaders';
import hyperfocale from '@izo/hyperfocale';

const { baseSeriesSchema } = hyperfocale;

// agents — collection gérée par @izo/hyperfocale (Content Layer post-patch v0.6.0)
// Générer le contenu : npm run gen (scripts/generate-content.mjs)
const agents = defineCollection({
  loader: glob({ pattern: '**/index.{md,mdx}', base: './src/content/agents' }),
  schema: (ctx) =>
    baseSeriesSchema(ctx).extend({
      number: z.string(),
      sphere: z.string(),
      model: z.enum(['opus', 'sonnet', 'haiku']).default('sonnet'),
      invocation: z.string().optional(),
    }),
});

// docs — pages de documentation (install, CLI, skills, etc.)
const docs = defineCollection({
  loader: glob({ pattern: '**/*.{md,mdx}', base: './src/content/docs' }),
  schema: z.object({
    title: z.string(),
    description: z.string().optional(),
    section: z.string().optional(),
    order: z.number().default(99),
  }),
});

export const collections = { agents, docs };
