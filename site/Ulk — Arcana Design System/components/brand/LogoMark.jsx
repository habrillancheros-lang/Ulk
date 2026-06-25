import React from 'react';

/**
 * LogoMark — sceau ulk. Médaillon circulaire gravé (le Vallhund drapé de
 * dentelle), cerclé d'un double anneau encre + liseré magenta. La gravure
 * passe au filtre `--ar-engraving-filter` pour s'adapter au mode sombre.
 * PAS DE CHIFFRE ROMAIN, PAS DE RUNE — le sceau est nu.
 */
export function LogoMark({ size = 130, src, glow = false, style = {}, ...props }) {
  const img = src || 'assets/logo/ulk-seal.png';
  return (
    <span
      style={{
        position: 'relative', display: 'inline-grid', placeItems: 'center',
        width: size, height: size, flexShrink: 0, borderRadius: '50%',
        background: 'var(--ar-ink)',
        border: '1px solid var(--ar-ink)',
        boxShadow: glow
          ? 'var(--ar-shadow-raised), 0 0 24px rgba(255,0,255,0.20)'
          : 'var(--ar-shadow-raised)',
        ...style,
      }}
      {...props}
    >
      {/* médaillon gravé */}
      <span style={{
        position: 'absolute', inset: 4, borderRadius: '50%', overflow: 'hidden',
        background: 'var(--ar-ink)',
      }}>
        <img
          src={img}
          alt="Ulk"
          style={{
            width: '108%', height: '108%', marginLeft: '-4%', marginTop: '-4%',
            objectFit: 'cover', display: 'block',
            filter: 'var(--ar-engraving-filter)',
          }}
        />
      </span>
      {/* liseré intérieur magenta */}
      <span style={{
        position: 'absolute', inset: 4, borderRadius: '50%',
        border: '1px solid var(--ar-frame-line)', pointerEvents: 'none', zIndex: 2,
      }} />
    </span>
  );
}
