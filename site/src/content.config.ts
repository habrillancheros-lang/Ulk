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

export const collections = { agents };
