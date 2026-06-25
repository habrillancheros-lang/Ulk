import React from 'react';

/**
 * Button — bouton « retrotech / magic » ulk · Arcana. Monospace capitales,
 * marqueur ▸, lueur magenta (primary) ou aqua (ghost) au survol.
 */
export function Button({
  variant = 'primary',
  size = 'md',
  as = 'button',
  marker = true,
  children,
  style = {},
  ...props
}) {
  const sizes = {
    sm: { padding: '8px 15px', fontSize: '11px' },
    md: { padding: '12px 22px', fontSize: '12.5px' },
  };
  const base = {
    fontFamily: 'ui-monospace, "SF Mono", Menlo, monospace',
    fontWeight: 600,
    letterSpacing: '0.12em',
    textTransform: 'uppercase',
    borderRadius: 'var(--ar-radius-sm)',
    cursor: 'pointer',
    transition: 'background var(--ar-motion-base), border-color var(--ar-motion-base), color var(--ar-motion-base), box-shadow var(--ar-motion-base)',
    display: 'inline-flex',
    alignItems: 'center',
    gap: '8px',
    textDecoration: 'none',
    lineHeight: 1,
    whiteSpace: 'nowrap',
    ...sizes[size],
  };
  const primary = {
    background: 'var(--ar-ink)',
    color: 'var(--ar-paper)', // suit le fond inversé en mode sombre — toujours lisible
    border: '1px solid var(--ar-magenta-ink)',
    boxShadow: '0 0 0 1px rgba(255,0,255,0.06) inset, 0 6px 18px rgba(26,0,51,0.16)',
  };
  const ghost = {
    background: 'transparent',
    color: 'var(--ar-ink-2)',
    border: '1px solid var(--ar-line-strong)',
    boxShadow: 'none',
  };
  const [hover, setHover] = React.useState(false);
  const hoverStyle = variant === 'ghost'
    ? (hover ? { borderColor: 'var(--ar-aqua-ink)', color: 'var(--ar-aqua-ink)', boxShadow: '0 0 16px rgba(0,229,255,0.30)' } : null)
    : (hover ? { background: 'var(--ar-magenta-ink)', borderColor: 'var(--ar-magenta-ink)', color: '#fff', boxShadow: '0 0 22px rgba(255,0,255,0.50)' } : null);

  const Tag = as;
  return (
    <Tag
      style={{ ...base, ...(variant === 'ghost' ? ghost : primary), ...hoverStyle, ...style }}
      onMouseEnter={() => setHover(true)}
      onMouseLeave={() => setHover(false)}
      {...props}
    >
      {marker && <span aria-hidden="true" style={{ color: variant === 'ghost' ? 'var(--ar-aqua-ink)' : 'var(--ar-magenta)', fontSize: '0.85em' }}>▸</span>}
      {children}
    </Tag>
  );
}
