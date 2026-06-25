/* ulk · Arcana — coquille partagée du site (nav, footer, dark toggle, helpers).
   Chargé sur chaque page. Injecte aussi le CSS de base du site. */
(function injectBase() {
  const prev = document.getElementById('ulk-site-base');
  if (prev) prev.remove();
  const s = document.createElement('style');
  s.id = 'ulk-site-base';
  s.textContent = `
    * { box-sizing: border-box; }
    html, body { margin: 0; padding: 0; }
    body {
      font-family: var(--ar-font-serif);
      background: var(--ar-page-bg); background-color: var(--ar-paper);
      color: var(--ar-ink); min-height: 100vh;
      border-top: 5px solid var(--ar-magenta-ink);
      transition: background-color .3s, color .3s;
    }
    html.dark body { border-top-color: var(--ar-magenta); }
    a { color: inherit; }
    .ulk-wrap { max-width: 1200px; margin: 0 auto; padding: 0 32px; }
    .ulk-prose p { font-family: var(--ar-font-serif); font-size: 17px; line-height: 1.65; color: var(--ar-ink-2); }
    .ulk-prose h2 { font-family: var(--ar-font-display); font-size: 30px; color: var(--ar-ink); margin: 40px 0 14px; }
    .ulk-prose h3 { font-family: var(--ar-font-display); font-size: 22px; color: var(--ar-ink); margin: 28px 0 10px; }
    .ulk-prose ul { font-family: var(--ar-font-serif); font-size: 17px; line-height: 1.7; color: var(--ar-ink-2); padding-left: 22px; }
    .ulk-prose li { margin: 4px 0; }
    .ulk-prose strong { color: var(--ar-ink); font-weight: 600; }
    .ulk-prose code { font-family: ui-monospace, 'SF Mono', Menlo, monospace; font-size: 13px; background: var(--ar-surface-2); padding: 2px 6px; border-radius: 3px; color: var(--ar-magenta-ink); }
    .ulk-card { position: relative; transition: transform .25s cubic-bezier(.2,0,.2,1), box-shadow .25s, border-color .25s; }
    .ulk-card::after { content:''; position:absolute; inset:0; border-radius:inherit; pointer-events:none; z-index:6; mix-blend-mode:screen; background:linear-gradient(118deg, transparent 34%, rgba(255,255,255,.10) 46%, rgba(255,0,255,.18) 50%, rgba(0,229,255,.13) 56%, transparent 68%); background-size:250% 250%; background-position:0% 0%; opacity:0; transition:background-position .7s ease, opacity .3s ease; }
    .ulk-card:hover { transform: translateY(-6px); box-shadow: var(--ar-shadow-hover); border-color: var(--ar-magenta-ink); }
    .ulk-card:hover::after { background-position:100% 100%; opacity:1; }
    /* Gravures CC0 — duotone améthyste léger (scan brut, teinté vers l'encre violette du DS) */
    .ulk-engraving { filter: var(--ar-engraving-filter); }
    @keyframes ulkInvoke { 0%{ transform:scale(.9); opacity:0 } 60%{ opacity:1 } 100%{ transform:scale(1); opacity:1 } }
    @keyframes ulkGlow { 0%{ box-shadow:0 0 0 rgba(255,0,255,0) } 45%{ box-shadow:0 0 64px rgba(255,0,255,.6) } 100%{ box-shadow:0 0 32px rgba(255,0,255,.32) } }
    @keyframes ulkBurst { 0%{ transform:translate(-50%,-50%) scale(.3); opacity:.85 } 100%{ transform:translate(-50%,-50%) scale(2.6); opacity:0 } }
    @keyframes ulkFade { from{ opacity:0 } to{ opacity:1 } }
    @keyframes ulkDeal { from{ transform:translateY(12px) scale(.93); opacity:0 } to{ transform:none; opacity:1 } }
    .ulk-invoke-bd { animation: ulkFade .3s ease both; }
    .ulk-invoke-panel { animation: ulkInvoke .45s cubic-bezier(.2,.8,.2,1) both, ulkGlow 1.3s ease-out both; }
    .ulk-burst { animation: ulkBurst .85s ease-out forwards; }

    /* ── Responsive ── */
    .ulk-nav-links { display: flex; align-items: center; gap: 26px; }
    .ulk-nav-burger { display: none; align-items: center; justify-content: center; gap: 5px; flex-direction: column;
      width: 44px; height: 44px; border-radius: 5px; border: 1px solid var(--ar-line-strong); background: var(--ar-surface); cursor: pointer; }
    .ulk-nav-burger span { display: block; width: 19px; height: 1.5px; background: var(--ar-ink); transition: transform .25s, opacity .2s; }
    .ulk-nav-burger.open span:nth-child(1) { transform: translateY(6.5px) rotate(45deg); }
    .ulk-nav-burger.open span:nth-child(2) { opacity: 0; }
    .ulk-nav-burger.open span:nth-child(3) { transform: translateY(-6.5px) rotate(-45deg); }
    .ulk-nav-drawer { display: none; }
    .ulk-footer-grid { display: grid; grid-template-columns: 1.4fr 1fr 1fr 1fr; gap: 40px; }
    .ulk-footer-bottom { display: flex; justify-content: space-between; gap: 12px; }
    .ulk-wf-grid { display: grid; grid-template-columns: repeat(2, 1fr); gap: 24px; }
    .ulk-tirage-head { padding: 48px 32px 6px; }
    .ulk-tirage-sec { padding: 64px 32px 0; }

    /* grilles utilitaires — colonnes en classe (les media queries priment) ; gouttière via --g */
    .ulk-g2 { display: grid; grid-template-columns: repeat(2, 1fr); gap: var(--g, 20px); }
    .ulk-g3 { display: grid; grid-template-columns: repeat(3, 1fr); gap: var(--g, 20px); }
    .ulk-g4 { display: grid; grid-template-columns: repeat(4, 1fr); gap: var(--g, 16px); }
    .ulk-g5 { display: grid; grid-template-columns: repeat(5, 1fr); gap: var(--g, 14px); }
    .ulk-hero { display: grid; grid-template-columns: 1.1fr 1fr; gap: 48px; align-items: center; }
    .ulk-split { display: grid; grid-template-columns: 300px 1fr; gap: 40px; align-items: start; }
    .ulk-meta { display: grid; grid-template-columns: repeat(5, 1fr); }
    .ulk-kv { display: grid; grid-template-columns: var(--kv, 300px) 1fr; gap: 16px; }
    .ulk-kv3 { display: grid; grid-template-columns: 1fr 1fr 1.4fr; gap: 16px; }
    .ulk-chips-scroll { scrollbar-width: none; -ms-overflow-style: none; }
    .ulk-chips-scroll::-webkit-scrollbar { display: none; }

    @media (max-width: 1024px) {
      .ulk-wrap { padding: 0 22px; }
      .ulk-nav-links { display: none; }
      .ulk-nav-burger { display: inline-flex; }
      .ulk-footer-grid { grid-template-columns: 1fr 1fr; gap: 30px 32px; }
      .ulk-footer-brand { grid-column: 1 / -1; }
      .ulk-g5 { grid-template-columns: repeat(3, 1fr); }
      .ulk-hero { grid-template-columns: 1fr; gap: 30px; }
      .ulk-split { grid-template-columns: 260px 1fr; gap: 28px; }
    }
    @media (max-width: 860px) {
      .ulk-g3 { grid-template-columns: repeat(2, 1fr); }
      .ulk-g4 { grid-template-columns: repeat(2, 1fr); }
      .ulk-split { grid-template-columns: 1fr; gap: 24px; }
      .ulk-split-card { position: static !important; max-width: 340px; }
    }
    @media (max-width: 680px) {
      .ulk-wrap { padding: 0 16px; }
      .ulk-wf-grid { grid-template-columns: 1fr; gap: 18px; }
      .ulk-tirage-head { padding: 20px 16px 2px; }
      .ulk-tirage-sec { padding: 48px 16px 0; }
      .ulk-footer-bottom { flex-direction: column; align-items: flex-start; gap: 6px; }
      .ulk-g2 { grid-template-columns: 1fr; }
      .ulk-g5 { grid-template-columns: repeat(2, 1fr); }
      .ulk-meta { grid-template-columns: repeat(2, 1fr); }
      .ulk-kv { grid-template-columns: 1fr; gap: 3px; }
      .ulk-kv3 { grid-template-columns: 1fr; gap: 2px; }
      .ulk-graph-box { height: 380px !important; }
      .ulk-graph-panel { flex-wrap: wrap; gap: 12px !important; }
      .ulk-graph-name { min-width: 0 !important; }
      .ulk-graph-hint { display: none !important; }
    }
    @media (max-width: 480px) {
      .ulk-g3 { grid-template-columns: 1fr; }
      .ulk-g4 { grid-template-columns: 1fr; }
      .ulk-g5 { grid-template-columns: 1fr; }
      .ulk-meta { grid-template-columns: 1fr; }
    }
  `;
  document.head.appendChild(s);
})();

/* Thème — applique le mode sauvegardé immédiatement */
(function initTheme() {
  try {
    const saved = localStorage.getItem('ulk-theme');
    if (saved === 'dark') document.documentElement.classList.add('dark');
  } catch (e) {}
})();

const { Button, LogoMark, Icon } = window.UlkArcanaDesignSystem_d796c7;

const NAV = [
  { label: 'Panthéon', href: 'pantheon.html', icon: 'coding-apps-websites-module' },
  { label: 'Agents', href: 'agents.html', icon: 'multiple-user' },
  { label: 'Tirage', href: 'tirage.html', icon: 'interface-essential-crown' },
  { label: 'Install', href: 'install.html', icon: 'interface-essential-clound-download' },
  { label: 'Docs', href: 'docs.html', icon: 'content-files-open-book' },
  { label: 'Blog', href: 'blog.html', icon: 'content-files-newspaper' },
];

const FOOTER_LINKS = [
  { group: 'Produit', links: [['Panthéon', 'pantheon.html'], ['Agents', 'agents.html'], ['Use cases', 'use-cases.html'], ['Multi-LLM', 'ia.html']] },
  { group: 'Démarrer', links: [['Installation', 'install.html'], ['CLI Go', 'cli.html'], ['Skills', 'skills.html'], ['Docs', 'docs.html']] },
  { group: 'Ressources', links: [['Blog', 'blog.html'], ['Crédits', 'credits.html'], ['GitHub ↗', 'https://github.com/izo/ulk']] },
];

function LangSelect() {
  const [lang, setLang] = React.useState(() => {
    try { return localStorage.getItem('ulk-lang') || 'fr'; } catch (e) { return 'fr'; }
  });
  const pick = (l) => { setLang(l); try { localStorage.setItem('ulk-lang', l); } catch (e) {} document.documentElement.lang = l; };
  const opt = (l) => (
    <button onClick={() => pick(l)} style={{
      fontFamily: 'ui-monospace, SF Mono, Menlo, monospace', fontSize: 10.5, fontWeight: 600, letterSpacing: '.1em',
      padding: '6px 9px', border: 'none', cursor: 'pointer', background: lang === l ? 'var(--ar-magenta-ink)' : 'transparent',
      color: lang === l ? '#fff' : 'var(--ar-ink-3)', transition: 'background .15s, color .15s',
    }}>{l.toUpperCase()}</button>
  );
  return (
    <span style={{ display: 'inline-flex', borderRadius: 3, overflow: 'hidden', border: '1px solid var(--ar-line-strong)' }}>
      {opt('fr')}{opt('en')}
    </span>
  );
}

function DarkToggle() {
  const [dark, setDark] = React.useState(
    typeof document !== 'undefined' && document.documentElement.classList.contains('dark')
  );
  const toggle = () => {
    const next = !dark;
    setDark(next);
    document.documentElement.classList.toggle('dark', next);
    try { localStorage.setItem('ulk-theme', next ? 'dark' : 'light'); } catch (e) {}
  };
  return (
    <button
      onClick={toggle}
      aria-label="Basculer le thème"
      style={{
        display: 'inline-flex', alignItems: 'center', gap: 7,
        fontFamily: 'var(--ar-font-serif)', fontSize: 11, fontWeight: 600, letterSpacing: '.08em',
        padding: '7px 13px', borderRadius: 3, cursor: 'pointer',
        border: '1px solid var(--ar-line-strong)', background: 'var(--ar-surface)', color: 'var(--ar-ink-2)',
      }}
    >
      <span style={{ width: 9, height: 9, borderRadius: '50%', background: dark ? 'var(--ar-aqua-ink)' : 'var(--ar-magenta-ink)', boxShadow: dark ? '0 0 6px var(--ar-aqua)' : 'none' }} />
      {dark ? 'Nuit' : 'Jour'}
    </button>
  );
}

function Nav({ active }) {
  const [open, setOpen] = React.useState(false);
  React.useEffect(() => {
    const close = () => setOpen(false);
    window.addEventListener('resize', close);
    return () => window.removeEventListener('resize', close);
  }, []);
  return (
    <nav style={{
      position: 'sticky', top: 0, zIndex: 50,
      background: 'var(--ar-glass)', borderBottom: '1px solid var(--ar-line-strong)',
      backdropFilter: 'var(--ar-glass-blur)', WebkitBackdropFilter: 'var(--ar-glass-blur)',
    }}>
      <div className="ulk-wrap" style={{ height: 60, display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
        <a href="index.html" style={{ display: 'flex', alignItems: 'center', gap: 11, textDecoration: 'none' }}>
          <LogoMark size={34} src="../../assets/logo/ulk-seal.png" />
          <span style={{ fontFamily: 'var(--ar-font-display)', fontSize: 27, color: 'var(--ar-ink)', lineHeight: 1 }}>Ulk</span>
        </a>
        <div className="ulk-nav-links">
          {NAV.map((n) => {
            const on = active === n.href;
            return (
              <a key={n.href} href={n.href} style={{
                display: 'inline-flex', alignItems: 'center', gap: 7,
                fontFamily: 'var(--ar-font-serif)', fontSize: 16, fontWeight: 500, letterSpacing: '.01em',
                textDecoration: 'none', color: on ? 'var(--ar-magenta-ink)' : 'var(--ar-ink-2)',
              }}>
                <Icon name={n.icon} size={15} color={on ? 'var(--ar-magenta-ink)' : 'var(--ar-aqua-ink)'} />{n.label}
              </a>
            );
          })}
          <DarkToggle />
          <LangSelect />
          <Button as="a" href="https://github.com/izo/ulk" size="sm">GitHub</Button>
        </div>
        <button className={`ulk-nav-burger${open ? ' open' : ''}`} aria-label="Menu" aria-expanded={open} onClick={() => setOpen((v) => !v)}>
          <span /><span /><span />
        </button>
      </div>
      {open && (
        <div style={{ borderTop: '1px solid var(--ar-line)', background: 'var(--ar-surface)', boxShadow: 'var(--ar-shadow-card)' }}>
          <div className="ulk-wrap" style={{ padding: '14px 22px 20px', display: 'flex', flexDirection: 'column', gap: 2 }}>
            {NAV.map((n) => {
              const on = active === n.href;
              return (
                <a key={n.href} href={n.href} style={{
                  display: 'flex', alignItems: 'center', gap: 12, padding: '12px 8px', borderRadius: 5,
                  fontFamily: 'var(--ar-font-serif)', fontSize: 18, fontWeight: 500,
                  textDecoration: 'none', color: on ? 'var(--ar-magenta-ink)' : 'var(--ar-ink)',
                  background: on ? 'var(--ar-magenta-soft)' : 'transparent',
                }}>
                  <Icon name={n.icon} size={18} color={on ? 'var(--ar-magenta-ink)' : 'var(--ar-aqua-ink)'} />{n.label}
                </a>
              );
            })}
            <div style={{ display: 'flex', alignItems: 'center', gap: 12, marginTop: 12, paddingTop: 16, borderTop: '1px solid var(--ar-line)', flexWrap: 'wrap' }}>
              <DarkToggle />
              <LangSelect />
              <span style={{ flex: 1 }} />
              <Button as="a" href="https://github.com/izo/ulk" size="sm">GitHub</Button>
            </div>
          </div>
        </div>
      )}
    </nav>
  );
}

function Footer() {
  return (
    <footer style={{ marginTop: 90, borderTop: '1px solid var(--ar-line-strong)', background: 'var(--ar-surface)' }}>
      <div className="ulk-wrap ulk-footer-grid" style={{ padding: '48px 32px' }}>
        <div className="ulk-footer-brand">
          <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
            <LogoMark size={48} src="../../assets/logo/ulk-seal.png" />
            <div style={{ fontFamily: 'var(--ar-font-display)', fontSize: 32, color: 'var(--ar-ink)' }}>Ulk</div>
          </div>
          <p style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 14, color: 'var(--ar-ink-3)', lineHeight: 1.6, marginTop: 14, maxWidth: '34ch' }}>
            98 agents IA pour Claude Code, organisés en 9 sphères de pouvoir. Open source.
          </p>
          <div style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 11, color: 'var(--ar-ink-3)', marginTop: 16 }}>
            Icônes : <a href="https://streamlinehq.com/icons/pixel" style={{ color: 'var(--ar-aqua-ink)', textDecoration: 'none' }}>Streamline Pixel</a> · CC BY 4.0
          </div>
        </div>
        {FOOTER_LINKS.map((col) => (
          <div key={col.group}>
            <div style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 9, fontWeight: 600, letterSpacing: '.25em', textTransform: 'uppercase', color: 'var(--ar-ink-3)', marginBottom: 14 }}>{col.group}</div>
            <div style={{ display: 'flex', flexDirection: 'column', gap: 9 }}>
              {col.links.map(([label, href]) => (
                <a key={label} href={href} style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 13, color: 'var(--ar-ink-2)', textDecoration: 'none' }}>{label}</a>
              ))}
            </div>
          </div>
        ))}
      </div>
      <div className="ulk-wrap ulk-footer-bottom" style={{ padding: '18px 32px', borderTop: '1px solid var(--ar-line)', fontFamily: 'var(--ar-font-serif)', fontSize: 11, color: 'var(--ar-ink-3)' }}>
        <span>© 2026 Ulk · MIT</span>
        <span>ulk.regrets.app</span>
      </div>
    </footer>
  );
}

/* ── Helpers de mise en page ── */
function Page({ active, children }) {
  return (<><Nav active={active} />{children}<Footer /></>);
}
function Kicker({ children, style }) {
  return <div style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 10, fontWeight: 600, letterSpacing: '.28em', textTransform: 'uppercase', color: 'var(--ar-magenta-ink)', ...style }}>{children}</div>;
}
function SectionTitle({ children, style }) {
  return <h2 style={{ fontFamily: 'var(--ar-font-display)', fontSize: 38, color: 'var(--ar-ink)', lineHeight: 1.05, margin: 0, ...style }}>{children}</h2>;
}
function Rule() { return <hr style={{ border: 'none', borderTop: '1px solid var(--ar-line)', margin: '0' }} />; }

/* Bloc de code — console arcane (identique au hero : équerres, sigil, lueur magenta). */
function Code({ children, label, grow }) {
  const corner = (pos) => <span style={{ position: 'absolute', width: 11, height: 11, borderColor: 'var(--ar-magenta-ink)', borderStyle: 'solid', zIndex: 4, pointerEvents: 'none', ...pos }} />;
  return (
    <div style={{ position: 'relative', border: '1px solid var(--ar-magenta-ink)', borderRadius: 8, overflow: 'hidden', background: '#0D0019', boxShadow: 'var(--ar-shadow-soft), 0 0 30px rgba(255,0,255,0.13)', ...(grow ? { height: '100%', display: 'flex', flexDirection: 'column' } : {}) }}>
      {corner({ top: 6, left: 6, borderWidth: '1.5px 0 0 1.5px' })}
      {corner({ top: 6, right: 6, borderWidth: '1.5px 1.5px 0 0' })}
      {corner({ bottom: 6, left: 6, borderWidth: '0 0 1.5px 1.5px' })}
      {corner({ bottom: 6, right: 6, borderWidth: '0 1.5px 1.5px 0' })}
      <div style={{ position: 'relative', display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '9px 16px', borderBottom: '1px solid rgba(255,0,255,0.18)', fontFamily: 'ui-monospace, SF Mono, Menlo, monospace', fontSize: 10, letterSpacing: '.18em', textTransform: 'uppercase' }}>
        <span style={{ color: '#5BE7FA', textShadow: '0 0 8px rgba(0,229,255,.5)' }}><span style={{ color: '#E86FD0' }}>◈</span>&nbsp; {label || 'console'}</span>
        <span style={{ color: '#7A6A92' }}>ulk</span>
      </div>
      <pre style={{ position: 'relative', margin: 0, padding: '16px 18px', overflowX: 'auto', fontFamily: 'ui-monospace, SF Mono, Menlo, monospace', fontSize: 13, lineHeight: 1.7, color: '#E8DCFA', textShadow: '0 0 7px rgba(170,110,255,0.26)', ...(grow ? { flex: 1 } : {}) }}>{children}</pre>
    </div>
  );
}

/* ── Graphe mystique interactif (partagé — accueil + cas d'usage) ── */
const GRAPH_CENTER = { id: 'bruce', x: 50, y: 44, s: 'souverains', n: 'Bruce', r: 'Orchestre', big: true, href: 'agent.html?slug=bruce', cmd: '/ulk:bruce go', body: "Détecte l'état du projet et orchestre les 98 agents au bon moment." };
const GRAPH_NODES = [
  { id: 'godspeed', x: 15, y: 21, s: 'oracles', n: 'Godspeed', r: 'Diagnostic', href: 'agent.html?slug=godspeed', cmd: '/ulk:godspeed', body: 'Diagnostic projet en quelques secondes : stack, état, prochaine action.' },
  { id: 'shuri', x: 85, y: 21, s: 'scribes', n: 'Shuri', r: 'Documentation', href: 'agent.html?slug=shuri', cmd: '/ulk:shuri', body: 'Pipeline doc : spec → todo Kanban → sync CLAUDE.md.' },
  { id: 'sargeras', x: 92, y: 60, s: 'juges', n: 'Sargeras', r: 'Audit', href: 'agent.html?slug=sargeras', cmd: '/ulk:sargeras', body: 'Audit omniscient 10 axes avec score et verdict.' },
  { id: '2b3', x: 68, y: 87, s: 'gardiens', n: '2b3', r: 'Checkpoint', href: 'agent.html?slug=2b3', cmd: '/ulk:2b3', body: 'Checkpoint de fin de session : lint → docs → commit.' },
  { id: 'task-runner', x: 32, y: 87, s: 'forgerons', n: 'Task Runner', r: 'Build', href: 'agent.html?slug=task-runner', cmd: '/ulk:bruce next', body: 'Exécute les tâches du backlog, une après l\'autre.' },
  { id: 'killbill', x: 8, y: 60, s: 'economes', n: 'Killbill', r: 'Coûts', href: 'agent.html?slug=killbill', cmd: '/ulk:killbill', body: 'Cost killer + killswitch réel sur Vercel, GitHub, Neon.' },
];

function MysticGraph({ center, nodes }) {
  const C = center || GRAPH_CENTER;
  const NS = nodes || GRAPH_NODES;
  const [hover, setHover] = React.useState(null);
  const all = [C, ...NS];
  const active = all.find((n) => n.id === hover) || C;
  const anyH = hover != null;

  const Node = (m) => {
    const isOn = active.id === m.id;
    const sz = m.big ? 80 : 56;
    const Tag = m.href ? 'a' : 'div';
    return (
      <Tag key={m.id} href={m.href} onMouseEnter={() => setHover(m.id)} onMouseLeave={() => setHover(null)}
        style={{ position: 'absolute', left: `${m.x}%`, top: `${m.y}%`, transform: `translate(-50%,-50%) scale(${isOn ? 1.08 : 1})`, transition: 'transform .2s cubic-bezier(.2,0,.2,1)', textDecoration: 'none', textAlign: 'center', zIndex: isOn ? 5 : 3, width: 124, cursor: m.href ? 'pointer' : 'default' }}>
        <span style={{ display: 'grid', placeItems: 'center', width: sz, height: sz, margin: '0 auto', borderRadius: '50%', background: 'radial-gradient(circle at 50% 32%, #2A0050, #140026)', border: `1px solid ${isOn ? 'var(--ar-magenta)' : 'var(--ar-magenta-ink)'}`, boxShadow: isOn ? '0 0 30px rgba(255,0,255,.55)' : (m.big ? '0 0 24px rgba(255,0,255,.4)' : '0 0 14px rgba(255,0,255,.2)'), transition: 'box-shadow .2s, border-color .2s' }}>
          <Icon sphere={m.s} size={m.big ? 34 : 24} color={isOn ? '#7DF0FF' : '#5BE7FA'} />
        </span>
        <span style={{ display: 'block', fontFamily: 'var(--ar-font-display)', fontSize: m.big ? 21 : 16, color: '#F4ECFF', marginTop: 9, lineHeight: 1, textShadow: '0 1px 6px rgba(0,0,0,.6)' }}>{m.n}</span>
        {m.r && <span style={{ display: 'block', fontFamily: 'var(--ar-font-serif)', fontSize: 11.5, fontStyle: 'italic', color: '#C9B8E8', marginTop: 3 }}>{m.r}</span>}
      </Tag>
    );
  };

  return (
    <div>
      <div className="ulk-graph-box" style={{ position: 'relative', height: 480, borderRadius: 10, overflow: 'hidden', border: '1px solid var(--ar-ink)', background: 'radial-gradient(120% 95% at 50% 42%, #2A0050 0%, #18002E 52%, #0D0019 100%)', boxShadow: 'var(--ar-shadow-card), 0 0 46px rgba(255,0,255,.1)' }}>
        <svg viewBox="0 0 100 100" preserveAspectRatio="none" style={{ position: 'absolute', inset: 0, width: '100%', height: '100%' }}>
          <defs>
            <linearGradient id="edge" x1="0" y1="0" x2="1" y2="1"><stop offset="0%" stopColor="#E040CA" /><stop offset="100%" stopColor="#22D3EE" /></linearGradient>
            <filter id="eglow"><feGaussianBlur stdDeviation="0.7" /></filter>
          </defs>
          {NS.map((m) => {
            const lit = !anyH || active.id === m.id;
            return (
              <g key={m.id} style={{ transition: 'opacity .2s' }} opacity={lit ? 1 : 0.16}>
                <line x1={C.x} y1={C.y} x2={m.x} y2={m.y} stroke="url(#edge)" strokeWidth={active.id === m.id ? '5' : '3'} vectorEffect="non-scaling-stroke" opacity="0.3" filter="url(#eglow)" />
                <line x1={C.x} y1={C.y} x2={m.x} y2={m.y} stroke="url(#edge)" strokeWidth="1" vectorEffect="non-scaling-stroke" opacity="0.9" />
              </g>
            );
          })}
        </svg>
        {all.map(Node)}
      </div>
      {/* Panneau de détail — se met à jour au survol */}
      <div className="ulk-graph-panel" style={{ position: 'relative', marginTop: 14, border: '1px solid var(--ar-magenta-ink)', borderRadius: 8, background: '#0D0019', boxShadow: '0 0 26px rgba(255,0,255,.12)', padding: '16px 22px', display: 'flex', alignItems: 'center', gap: 20, minHeight: 76 }}>
        <span style={{ flexShrink: 0, display: 'grid', placeItems: 'center', width: 46, height: 46, borderRadius: '50%', background: 'radial-gradient(circle at 50% 32%, #2A0050, #140026)', border: '1px solid var(--ar-magenta-ink)' }}><Icon sphere={active.s} size={22} color="#5BE7FA" /></span>
        <div className="ulk-graph-name" style={{ minWidth: 150 }}>
          <div style={{ fontFamily: 'var(--ar-font-display)', fontSize: 22, color: '#F4ECFF', lineHeight: 1 }}>{active.n}</div>
          <code style={{ fontFamily: 'ui-monospace, monospace', fontSize: 12.5, color: '#F4B8EE' }}>{active.cmd}</code>
        </div>
        <p style={{ flex: 1, fontFamily: 'var(--ar-font-serif)', fontSize: 15, lineHeight: 1.5, color: '#C9B8E8', margin: 0 }}>{active.body}</p>
        <span className="ulk-graph-hint" style={{ fontFamily: 'ui-monospace, monospace', fontSize: 9, letterSpacing: '.18em', textTransform: 'uppercase', color: '#5A4A78', whiteSpace: 'nowrap' }}>survolez un nœud</span>
      </div>
    </div>
  );
}

Object.assign(window, { Page, Nav, Footer, Kicker, SectionTitle, Rule, Code, DarkToggle, MysticGraph });
