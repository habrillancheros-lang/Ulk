Icône Streamline Pixel (pixel-art, CC BY 4.0) — le set d'icônes d'Ulk, **inliné en SVG** (tracé `currentColor`, viewBox 32). **PAS DE RUNES** : c'est ce set qu'on utilise pour marquer les sphères et les agents. Aucune dépendance réseau.

```jsx
<Icon sphere="juges" size={16} />        {/* l'icône canonique de la sphère */}
<Icon sphere="souverains" size={20} color="var(--ar-magenta-ink)" />
```

Passez `sphere` pour l'icône de sphère (souverains→crown, juges→scale, économes→piggy-bank…) ou `name` pour un nom Streamline Pixel embarqué. Tracés inclus : crown, light-bulb, hammer, scale, open-book, protect-guard, send-mail, database, piggy-bank (+ setting-cog en fallback). Pour ajouter une icône, copiez son tracé depuis le set Streamline Pixel (`@iconify-json/streamline-pixel`) dans `ICON_BODIES`. Couleur par défaut aqua-ink ; hérite de `currentColor`. **Attribution requise** (CC BY 4.0) : lien vers streamlinehq.com.
