import React from 'react';
import { Button } from '../core/Button.jsx';
import { LogoMark } from '../brand/LogoMark.jsx';

/**
 * Navbar — barre sticky en glassmorphism. Wordmark Jacquard, nav Inter,
 * CTA rempli. backdrop-blur 10px, fond translucide selon le mode.
 * `seal` (chemin gravure) affiche le médaillon avant le wordmark.
 */
export function Navbar({
  brand = 'Ulk',
  seal,
  items = ['Les 9 sphères', 'Les arcanes', 'Tirage', 'Docs'],
  cta = 'Installer',
  sticky = true,
  style = {},
  ...props
}) {
  return (
    <nav
      style={{
        position: sticky ? 'sticky' : 'relative', top: 0, zIndex: 50,
        padding: '0 32px', height: 58,
        display: 'flex', alignItems: 'center', justifyContent: 'space-between',
        background: 'var(--ar-glass)',
        borderBottom: '1px solid var(--ar-line-strong)',
        backdropFilter: 'var(--ar-glass-blur)',
        WebkitBackdropFilter: 'var(--ar-glass-blur)',
        ...style,
      }}
      {...props}
    >
      <span style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
        {seal && <LogoMark size={34} src={seal} />}
        <span style={{
          fontFamily: 'var(--ar-font-display)', fontSize: 28,
          color: 'var(--ar-ink)', lineHeight: 1,
        }}>{brand}</span>
      </span>
      <div style={{
        display: 'flex', gap: 28,
        fontFamily: 'var(--ar-font-ui)', fontSize: 12, fontWeight: 500,
        letterSpacing: '0.04em', color: 'var(--ar-ink-2)',
      }}>
        {items.map((it) => (
          <NavLink key={it}>{it}</NavLink>
        ))}
      </div>
      <Button as="a" href="#" size="sm">{cta}</Button>
    </nav>
  );
}

function NavLink({ children }) {
  const [h, setH] = React.useState(false);
  return (
    <a
      href="#"
      onMouseEnter={() => setH(true)}
      onMouseLeave={() => setH(false)}
      style={{
        color: h ? 'var(--ar-magenta-ink)' : 'var(--ar-ink-2)',
        textDecoration: 'none',
        transition: 'color var(--ar-motion-base)',
      }}
    >
      {children}
    </a>
  );
}
