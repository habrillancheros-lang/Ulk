// @ts-check
import { defineConfig } from 'astro/config';
import icon from 'astro-icon';

// https://astro.build/config
export default defineConfig({
  site: 'https://ulk.regrets.app',
  output: 'static',
  trailingSlash: 'ignore',
  redirects: {
    '/docs/guides/use-cases': '/use-cases',
    '/docs/guides': '/docs',
    '/docs/superpowers': '/docs',
    '/docs/superpowers/plans': '/docs',
    '/docs/superpowers/specs': '/docs',
    '/docs/reports': '/docs',
  },
  build: {
    format: 'directory',
  },
  server: {
    port: 4321,
  },
  devToolbar: {
    enabled: false,
  },
  integrations: [
    // Iconify via astro-icon — Streamline Pixel pack (CC BY 4.0).
    // Icons are inlined as SVG at build time; no runtime fetch.
    icon({
      include: {
        'streamline-pixel': ['*'],
      },
    }),
  ],
});
