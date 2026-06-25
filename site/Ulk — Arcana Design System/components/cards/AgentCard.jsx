import React from 'react';
import { Badge } from '../core/Badge.jsx';
import { Icon } from '../core/Icon.jsx';

/**
 * AgentCard — fiche d'arcane individuelle. Si `img` est fourni, la carte
 * devient un objet sombre avec la gravure de la sphère en fond (scrim + texte
 * clair) ; sinon, carte claire classique. Survol : lift + bordure magenta.
 */
export function AgentCard({
  number, name, sphere, sphereLabel, model = 'sonnet', description, img,
  as = 'div', style = {}, ...props
}) {
  const [hover, setHover] = React.useState(false);
  const Tag = as;
  const dark = !!img;

  const shell = {
    position: 'relative',
    border: '1px solid var(--ar-line-strong)',
    borderColor: hover ? 'var(--ar-magenta-ink)' : (dark ? 'var(--ar-ink)' : 'var(--ar-line-strong)'),
    borderRadius: 'var(--ar-radius-lg)',
    overflow: 'hidden',
    background: dark ? 'var(--ar-ink)' : 'var(--ar-surface)',
    boxShadow: hover ? 'var(--ar-shadow-hover)' : 'var(--ar-shadow-soft)',
    transform: hover ? 'translateY(var(--ar-lift-agent))' : 'translateY(0)',
    transition: 'transform var(--ar-motion-base), box-shadow var(--ar-motion-base), border-color var(--ar-motion-base)',
    cursor: 'pointer', display: 'block', textDecoration: 'none',
    ...style,
  };

  const c = dark
    ? { num: '#F4B8EE', name: '#F4ECFF', label: '#F4B8EE', desc: '#D6C8EE', icon: '#5BE7FA', line: 'rgba(255,255,255,.12)' }
    : { num: 'var(--ar-magenta-ink)', name: 'var(--ar-ink)', label: 'var(--ar-magenta-ink)', desc: 'var(--ar-ink-3)', icon: 'var(--ar-aqua-ink)', line: 'var(--ar-line)' };

  return (
    <Tag data-sphere={sphere} onMouseEnter={() => setHover(true)} onMouseLeave={() => setHover(false)} style={shell} {...props}>
      {dark && (
        <>
          <img src={img} alt="" style={{ position: 'absolute', inset: 0, width: '100%', height: '100%', objectFit: 'cover', objectPosition: 'center 16%', filter: 'var(--ar-engraving-filter)', opacity: hover ? 1 : 0.92, transition: 'opacity var(--ar-motion-base)' }} />
          <div style={{ position: 'absolute', inset: 0, background: 'linear-gradient(180deg, rgba(13,0,25,.12) 0%, rgba(13,0,25,.28) 38%, rgba(13,0,25,.78) 66%, rgba(13,0,25,.95) 100%)' }} />
          <div style={{ position: 'absolute', inset: 6, border: '1px solid rgba(255,0,255,.22)', borderRadius: 6, pointerEvents: 'none', zIndex: 3 }} />
        </>
      )}
      <div style={{ position: 'relative', zIndex: 4 }}>
        <div style={{ padding: '14px 16px 10px', borderBottom: `1px solid ${c.line}`, display: 'flex', alignItems: 'flex-start', justifyContent: 'space-between' }}>
          <span style={{ fontFamily: 'var(--ar-font-numeral)', fontWeight: 500, fontSize: 26, letterSpacing: '0.06em', color: c.num, lineHeight: 1, textShadow: dark ? '0 1px 5px rgba(0,0,0,.6)' : 'none' }}>{number}</span>
          <Badge model={model} onDark={dark}>{model.charAt(0).toUpperCase() + model.slice(1)}</Badge>
        </div>
        <div style={{ padding: '11px 16px 15px' }}>
          <div style={{ fontFamily: 'var(--ar-font-display)', fontSize: 23, color: c.name, lineHeight: 1, textShadow: dark ? '0 1px 8px rgba(0,0,0,.8)' : 'none' }}>{name}</div>
          {sphereLabel && (
            <div style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 11, fontWeight: 600, letterSpacing: '0.1em', textTransform: 'uppercase', color: c.label, marginTop: 7, textShadow: dark ? '0 1px 6px rgba(0,0,0,.75)' : 'none' }}>{sphereLabel}</div>
          )}
          {description && (
            <div style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 13.5, fontStyle: 'italic', color: c.desc, marginTop: 7, lineHeight: 1.5, textShadow: dark ? '0 1px 6px rgba(0,0,0,.7)' : 'none' }}>{description}</div>
          )}
          <div style={{ marginTop: 10 }}><Icon sphere={sphere} size={15} color={c.icon} /></div>
        </div>
      </div>
      <div style={{ position: 'absolute', inset: 0, zIndex: 6, pointerEvents: 'none', borderRadius: 'inherit', mixBlendMode: 'screen', background: 'linear-gradient(118deg, transparent 34%, rgba(255,255,255,.10) 46%, rgba(255,0,255,.18) 50%, rgba(0,229,255,.13) 56%, transparent 68%)', backgroundSize: '250% 250%', backgroundPosition: hover ? '100% 100%' : '0% 0%', opacity: hover ? 1 : 0, transition: 'background-position .7s ease, opacity .3s ease' }} />
    </Tag>
  );
}
