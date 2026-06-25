import { defineConfig } from 'astro/config';
import { fileURLToPath } from 'node:url';
import hyperfocale from '@izo/hyperfocale';

export default defineConfig({
  site: 'https://ulk.regrets.app',
  output: 'static',
  integrations: [
    hyperfocale({
      collectionName: 'agents',
      dateRequired: false,
      prefix: '/agents',
      pageSize: 78,
      theme: 'auto',
    }),
  ],
  vite: {
    resolve: {
      alias: {
        '@registry': fileURLToPath(new URL('../framework/agents/registry.json', import.meta.url)),
      },
    },
  },
});
