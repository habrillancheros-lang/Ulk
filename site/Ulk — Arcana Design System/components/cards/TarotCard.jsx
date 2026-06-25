import React from 'react';
import { Icon } from '../core/Icon.jsx';

/**
 * TarotCard — carte tarot d'une sphère (format portrait .62). Objet sombre :
 * gravure plein cadre sur fond encre, numéro romain (EB Garamond), nom de
 * sphère, icône Carbon, cadre inset magenta. Survol : lift + glow magenta +
 * reflet glacé qui balaie la carte (comme une vraie carte). PAS DE DÉGRADÉ CLAIR.
 */
export function TarotCard({
  number, name, role, sphere, img, count,
  as = 'article', style = {}, ...props
}) {
  const [hover, setHover] = React.useState(false);
  const Tag = as;
  return (
    <Tag
      data-sphere={sphere}
      onMouseEnter={() => setHover(true)}
      onMouseLeave={() => setHover(false)}
      style={{
        position: 'relative',
        aspectRatio: '0.62',
        borderRadius: 'var(--ar-radius-xl)',
        overflow: 'hidden',
        border: '1px solid var(--ar-ink)',
        background: 'var(--ar-ink)',
        boxShadow: hover ? 'var(--ar-shadow-hover), 0 0 26px rgba(255,0,255,0.22)' : 'var(--ar-shadow-card)',
        borderColor: hover ? 'var(--ar-magenta-ink)' : 'var(--ar-ink)',
        transform: hover ? 'translateY(var(--ar-lift-card))' : 'translateY(0)',
        transition: 'transform var(--ar-motion-card), box-shadow var(--ar-motion-card), border-color var(--ar-motion-card)',
        cursor: 'pointer',
        display: 'block',
        textDecoration: 'none',
        ...style,
      }}
      {...props}
    >
      {/* gravure plein cadre */}
      <img
        src={img}
        alt=""
        style={{
          position: 'absolute', inset: 0,
          height: '100%', width: '100%', objectFit: 'cover',
          objectPosition: 'center 16%',
          filter: 'var(--ar-engraving-filter)',
        }}
      />
      {/* scrim haut (numéro) + scrim bas (nom) — sombres, jamais clairs */}
      <div style={{
        position: 'absolute', inset: 0, zIndex: 2, pointerEvents: 'none',
        background: 'linear-gradient(180deg, rgba(10,0,20,0.62) 0%, rgba(10,0,20,0) 22%, rgba(10,0,20,0) 48%, rgba(10,0,20,0.78) 82%, rgba(10,0,20,0.94) 100%)',
      }} />
      {/* reflet glacé — balaie au survol */}
      <div style={{
        position: 'absolute', inset: 0, zIndex: 5, pointerEvents: 'none', borderRadius: 'inherit',
        background: 'linear-gradient(118deg, transparent 32%, rgba(255,255,255,0.10) 44%, rgba(255,0,255,0.16) 50%, rgba(0,229,255,0.12) 56%, transparent 68%)',
        backgroundSize: '250% 250%',
        backgroundPosition: hover ? '100% 100%' : '0% 0%',
        opacity: hover ? 1 : 0,
        transition: 'background-position 700ms ease, opacity 280ms ease',
        mixBlendMode: 'screen',
      }} />
      {/* cadre inset magenta */}
      <div style={{
        position: 'absolute', inset: 7, borderRadius: 6,
        border: '1px solid rgba(255,0,255,0.30)', zIndex: 6, pointerEvents: 'none',
      }} />
      {/* numéro romain — EB Garamond */}
      <div style={{
        position: 'absolute', top: 12, left: 0, right: 0, textAlign: 'center', zIndex: 7,
        fontFamily: 'var(--ar-font-numeral)', fontWeight: 500, fontSize: 24,
        letterSpacing: '0.08em', color: '#F4B8EE', lineHeight: 1,
        textShadow: '0 1px 6px rgba(0,0,0,0.7)',
      }}>{number}</div>
      {/* count agents */}
      {count && (
        <div style={{
          position: 'absolute', bottom: 13, left: 12, zIndex: 7,
          fontFamily: 'var(--ar-font-ui)', fontSize: 8, fontWeight: 600,
          letterSpacing: '0.1em', color: '#F4B8EE',
        }}>{count}</div>
      )}
      {/* icône de sphère (Carbon) */}
      <div style={{ position: 'absolute', bottom: 11, right: 11, zIndex: 7 }}>
        <Icon sphere={sphere} size={15} color="#5BE7FA" />
      </div>
      {/* meta */}
      <div style={{
        position: 'absolute', bottom: 0, left: 0, right: 0,
        padding: '0 12px 16px', zIndex: 7, textAlign: 'center',
      }}>
        <div style={{
          fontFamily: 'var(--ar-font-display)', fontSize: 21,
          color: '#F4ECFF', lineHeight: 1.05,
        }}>{name}</div>
        {role && (
          <div style={{
            fontFamily: 'var(--ar-font-ui)', fontSize: 10, letterSpacing: '0.04em',
            color: '#C9B8E8', marginTop: 5, lineHeight: 1.4,
          }}>{role}</div>
        )}
      </div>
    </Tag>
  );
}
