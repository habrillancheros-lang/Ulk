Barre de navigation sticky en glassmorphism (backdrop-blur 10px) — wordmark Jacquard à gauche, liens Inter au centre, CTA rempli à droite. Bascule clair/sombre via le mode de page.

```jsx
<Navbar
  brand="Ulk"
  items={['Les 9 sphères', 'Les arcanes', 'Tirage', 'Docs']}
  cta="Installer"
/>
```

Les liens passent en magenta au survol. Le fond translucide suit `--ar-glass` (clair/sombre). Compose `Button` pour le CTA.
