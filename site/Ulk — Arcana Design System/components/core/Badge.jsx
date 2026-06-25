import React from 'react';

const MODEL_STYLES = {
  opus:   { background: 'var(--ar-magenta-soft)', color: 'var(--ar-magenta-ink)', borderColor: 'var(--ar-magenta-ink)' },
  haiku:  { background: 'var(--ar-aqua-soft)',    color: 'var(--ar-aqua-ink)',    borderColor: 'var(--ar-aqua-ink)' },
  sonnet: { background: 'var(--ar-surface-2)',    color: 'var(--ar-ink-2)',       borderColor: 'var(--ar-line-strong)' },
  neutral:{ background: 'var(--ar-surface-2)',    color: 'var(--ar-ink-2)',       borderColor: 'var(--ar-line-strong)' },
};

/* Variante sur surface sombre (cartes à gravure, panneaux nuit) : texte pastel
   lumineux + bordure lueur, pour rester lisible sur le fond sombre. */
const MODEL_DARK = {
  opus:   { background: 'rgba(255,0,255,0.20)',     color: '#F7C5F0', borderColor: 'rgba(255,0,255,0.72)' },
  haiku:  { background: 'rgba(0,229,255,0.16)',     color: '#A6EEFF', borderColor: 'rgba(0,229,255,0.66)' },
  sonnet: { background: 'rgba(255,255,255,0.12)',   color: '#ECE2FB', borderColor: 'rgba(255,255,255,0.34)' },
  neutral:{ background: 'rgba(255,255,255,0.12)',   color: '#ECE2FB', borderColor: 'rgba(255,255,255,0.34)' },
};

/**
 * Badge — étiquette UI lapidaire. Sert de badge modèle (Opus/Sonnet/Haiku)
 * ou de tag générique. Inter, uppercase, tracking large, rayon 2px.
 */
export function Badge({ model = 'neutral', onDark = false, children, style = {}, ...props }) {
  const tone = (onDark ? MODEL_DARK : MODEL_STYLES)[model] || (onDark ? MODEL_DARK : MODEL_STYLES).neutral;
  return (
    <span
      style={{
        fontFamily: 'var(--ar-font-ui)',
        fontSize: '10px',
        fontWeight: 700,
        letterSpacing: '0.1em',
        textTransform: 'uppercase',
        padding: '3px 8px',
        border: '1px solid transparent',
        borderRadius: 'var(--ar-radius-xs)',
        lineHeight: 1.2,
        display: 'inline-block',
        ...tone,
        ...style,
      }}
      {...props}
    >
      {children ?? model}
    </span>
  );
}
