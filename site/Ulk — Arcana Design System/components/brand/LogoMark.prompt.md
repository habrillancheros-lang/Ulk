Sceau de marque ulk — le médaillon circulaire gravé du Vallhund (le chien des Vikings) drapé de dentelle, cerclé d'un double anneau encre + liseré magenta. La gravure s'adapte au mode sombre via `--ar-engraving-filter`. Nu : **pas de chiffre romain, pas de rune**. Pose-le à côté du wordmark Jacquard.

```jsx
<LogoMark size={130} />
<div style={{ display: 'flex', gap: 24, alignItems: 'center' }}>
  <LogoMark size={72} glow />
  <h1 style={{ fontFamily: 'var(--ar-font-display)', fontSize: 48 }}>Ulk</h1>
</div>
```

`size` = diamètre. `glow` ajoute un halo magenta discret. `src` permet de pointer une autre gravure circulaire. Chemin par défaut : `assets/logo/ulk-seal.png` — ajuste le préfixe relatif selon l'emplacement de ton fichier.
