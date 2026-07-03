import { defineCollection, z } from 'astro:content';
import { glob } from 'astro/loaders';

// agents — fiches hyperfocales, classées par sphère
// Générer le contenu : npm run gen (scripts/generate-content.mjs)
const agents = defineCollection({
  loader: glob({ pattern: '**/index.{md,mdx}', base: './src/content/agents' }),
  schema: z.object({
    title: z.string(),
    description: z.string().optional(),
    number: z.string(),
    sphere: z.string(),
    model: z.enum(['opus', 'sonnet', 'haiku']).default('sonnet'),
    invocation: z.string().optional(),
    durability: z.string().optional(),
    // champs requis par les helpers hyperfocale (published/draft)
    published: z.boolean().default(true),
    draft: z.boolean().default(false),
  }),
});

// docs — pages de documentation, content-collections natives Astro
// Navigation pilotée par le frontmatter : `section` groupe dans la sidebar,
// `order` trie à l'intérieur de la section. Réordonner = éditer un nombre.
const docs = defineCollection({
  loader: glob({ pattern: '**/*.{md,mdx}', base: './src/content/docs' }),
  schema: z.object({
    title: z.string(),
    description: z.string().optional(),
    section: z.string().default('Guide'),
    order: z.number().default(99),
    draft: z.boolean().default(false),
    published: z.boolean().default(true),
  }),
});

export const collections = { agents, docs };
