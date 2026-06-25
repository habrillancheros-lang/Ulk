/* ulk · Arcana — page Tirage : deck d'agents façon Hearthstone/Tinder + workflows. */
const DSt = window.UlkArcanaDesignSystem_d796c7;
const RAWt = (img) => `../../assets/illustrations/raw/${img}.${img === 'gardiens' ? 'png' : 'jpg'}`;

const WORKFLOWS = [
  { title: 'Nouveau projet', chain: ['godspeed', 'shuri', 'task-runner', '2b3'], body: 'Du brief au premier commit : diagnostic, spec, build, checkpoint.' },
  { title: 'Audit complet', chain: ['sargeras', 'ed209', 'killbill'], body: 'Code, sécurité et coût audités en parallèle, rapport consolidé.' },
  { title: 'Web → Mobile natif', chain: ['happy', 'steve', 'fluke'], body: "Happy conçoit l'API, Steve et Fluke génèrent les starters iOS & Android." },
  { title: 'Session quotidienne', chain: ['godspeed', 'bruce', '2b3'], body: 'Reprendre le contexte, avancer la tâche, clôturer proprement.' },
];

/* ── Grande carte Hearthstone — tilt holographique (desktop) + swipe Tinder (mobile) ── */
function HearthCard({ a, swipe, onSwipe, w }) {
  const { Badge, Icon } = DSt;
  const [t, setT] = React.useState({ rx: 0, ry: 0, mx: 50, my: 50, on: false });
  const [drag, setDrag] = React.useState({ x: 0, active: false, fly: 0 });
  const start = React.useRef(null);
  const fired = React.useRef(false);
  const fire = (dir) => { if (!fired.current) { fired.current = true; if (onSwipe) onSwipe(dir); } };
  const move = (e) => {
    if (swipe) return;
    const r = e.currentTarget.getBoundingClientRect();
    const px = (e.clientX - r.left) / r.width, py = (e.clientY - r.top) / r.height;
    setT({ rx: -(py - 0.5) * 13, ry: (px - 0.5) * 15, mx: px * 100, my: py * 100, on: true });
  };
  const leave = () => { if (!swipe) setT({ rx: 0, ry: 0, mx: 50, my: 50, on: false }); };
  /* ── gestes tactiles ── */
  const down = (e) => {
    if (!swipe || drag.fly) return;
    start.current = e.clientX;
    setDrag((d) => ({ ...d, active: true }));
    try { e.currentTarget.setPointerCapture(e.pointerId); } catch (_) {}
  };
  const drg = (e) => { if (swipe && start.current != null) setDrag((d) => ({ ...d, x: e.clientX - start.current })); };
  const up = (e) => {
    if (!swipe || start.current == null) return;
    const dx = e.clientX - start.current; start.current = null;
    const TH = 78;
    const dir = dx > TH ? 1 : dx < -TH ? -1 : 0;
    setDrag({ x: 0, active: false, fly: dir });
    if (dir) setTimeout(() => fire(dir), 430); // repli : onTransitionEnd peut ne pas se déclencher
  };
  const ended = (e) => { if (drag.fly && e.propertyName === 'transform') fire(drag.fly); };
  const x = window.agentExtra(a);

  let transform, transition;
  if (swipe) {
    if (drag.fly) { transform = `translateX(${drag.fly * 130}vw) rotate(${drag.fly * 20}deg)`; transition = 'transform .4s cubic-bezier(.4,0,.7,1), opacity .4s'; }
    else { transform = `translateX(${drag.x}px) rotate(${drag.x * 0.045}deg)`; transition = drag.active ? 'transform .05s linear' : 'transform .35s cubic-bezier(.2,.8,.2,1)'; }
  } else {
    transform = `rotateX(${t.rx}deg) rotateY(${t.ry}deg) scale(${t.on ? 1.02 : 1})`;
    transition = t.on ? 'none' : 'transform .4s cubic-bezier(.2,0,.2,1)';
  }
  const fwd = swipe ? Math.max(0, Math.min(1, drag.x / 78)) : 0;
  const bwd = swipe ? Math.max(0, Math.min(1, -drag.x / 78)) : 0;
  const stamp = (op, side, color, label) => (
    <div style={{ position: 'absolute', top: 30, [side]: 22, zIndex: 9, pointerEvents: 'none', opacity: op,
      transform: `rotate(${side === 'left' ? -14 : 14}deg) scale(${0.7 + op * 0.3})`, transition: drag.active ? 'none' : 'opacity .2s',
      fontFamily: 'ui-monospace, SF Mono, Menlo, monospace', fontSize: 17, fontWeight: 700, letterSpacing: '.14em',
      color, border: `3px solid ${color}`, borderRadius: 7, padding: '5px 12px', background: 'rgba(8,0,18,.45)', textShadow: `0 0 12px ${color}` }}>{label}</div>
  );

  return (
    <div style={{ perspective: 1100, animation: swipe ? 'ulkDeal .34s cubic-bezier(.2,.8,.2,1) both' : 'none' }}>
      <div onMouseMove={move} onMouseLeave={leave}
        onPointerDown={down} onPointerMove={drg} onPointerUp={up} onPointerCancel={up} onTransitionEnd={ended}
        style={{ position: 'relative', width: w || 'min(330px, 86vw)', aspectRatio: 0.69, borderRadius: 16, overflow: 'hidden',
          border: '1px solid var(--ar-magenta-ink)', background: 'var(--ar-ink)',
          transform, transition, opacity: (swipe && drag.fly) ? 0.12 : 1,
          touchAction: swipe ? 'pan-y' : 'auto', cursor: swipe ? (drag.active ? 'grabbing' : 'grab') : 'default',
          boxShadow: `0 30px 60px rgba(13,0,25,.5), 0 0 ${t.on ? 44 : 26}px rgba(255,0,255,${t.on ? 0.5 : 0.28})`,
          transformStyle: 'preserve-3d' }}>
        {swipe && stamp(fwd, 'left', 'var(--ar-magenta)', 'SUIVANT ›')}
        {swipe && stamp(bwd, 'right', '#5BE7FA', '‹ RETOUR')}
        <img src={RAWt(a.sphere)} alt="" draggable="false" className="ulk-engraving" style={{ position: 'absolute', inset: 0, width: '100%', height: '100%', objectFit: 'cover', objectPosition: 'center 14%', pointerEvents: 'none' }} />
        <div style={{ position: 'absolute', inset: 0, background: 'linear-gradient(180deg, rgba(10,0,20,.5) 0%, rgba(10,0,20,0) 26%, rgba(10,0,20,0) 44%, rgba(10,0,20,.82) 74%, rgba(10,0,20,.96) 100%)' }} />
        {/* cadre intérieur doré-magenta */}
        <div style={{ position: 'absolute', inset: 9, border: '1.5px solid rgba(255,0,255,.4)', borderRadius: 10, pointerEvents: 'none', zIndex: 4 }} />
        <div style={{ position: 'absolute', inset: 13, border: '1px solid rgba(0,229,255,.18)', borderRadius: 8, pointerEvents: 'none', zIndex: 4 }} />
        {/* reflet holographique */}
        <div style={{ position: 'absolute', inset: 0, zIndex: 6, pointerEvents: 'none', mixBlendMode: 'screen', opacity: t.on ? 1 : 0, transition: 'opacity .25s',
          background: `radial-gradient(circle at ${t.mx}% ${t.my}%, rgba(255,255,255,.4), rgba(255,0,255,.16) 28%, transparent 52%), linear-gradient(${t.ry * 4 + 110}deg, transparent 38%, rgba(0,229,255,.18) 48%, rgba(255,0,255,.2) 53%, transparent 62%)` }} />
        {/* numéro + modèle */}
        <div style={{ position: 'absolute', top: 16, left: 18, right: 18, display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', zIndex: 7 }}>
          <span style={{ fontFamily: 'var(--ar-font-numeral)', fontWeight: 500, fontSize: 30, color: '#F4B8EE', textShadow: '0 1px 8px rgba(0,0,0,.8)' }}>{String(a.n).padStart(2, '0')}</span>
          <Badge model={a.model} onDark>{a.model.charAt(0).toUpperCase() + a.model.slice(1)}</Badge>
        </div>
        {/* bas : nom + sphère + lore */}
        <div style={{ position: 'absolute', bottom: 0, left: 0, right: 0, padding: '0 22px 24px', zIndex: 7, textAlign: 'center' }}>
          <div style={{ display: 'inline-flex', alignItems: 'center', gap: 7, marginBottom: 6 }}>
            <Icon sphere={a.sphere} size={16} color="#5BE7FA" />
            <span style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 11, fontWeight: 600, letterSpacing: '.12em', textTransform: 'uppercase', color: '#F4B8EE' }}>{a.sphereName}</span>
          </div>
          <div style={{ fontFamily: 'var(--ar-font-display)', fontSize: 38, color: '#F4ECFF', lineHeight: 1, textShadow: '0 2px 10px rgba(0,0,0,.6)' }}>{a.name}</div>
          <p style={{ fontFamily: 'var(--ar-font-serif)', fontStyle: 'italic', fontSize: 14, lineHeight: 1.45, color: '#D6C8EE', margin: '10px 0 0' }}>« {x.quote} »</p>
        </div>
      </div>
    </div>
  );
}

function TiragePage() {
  const { Page, Kicker, Button } = window;
  const { Icon } = DSt;
  const [sphereF, setSphereF] = React.useState('all');
  const list = window.ALL_AGENTS.filter((a) => sphereF === 'all' || a.sphere === sphereF);
  const [i, setI] = React.useState(0);
  const [invoked, setInvoked] = React.useState(false);
  const [isMobile, setIsMobile] = React.useState(() => typeof window !== 'undefined' && window.matchMedia('(max-width: 680px)').matches);
  React.useEffect(() => {
    const mq = window.matchMedia('(max-width: 680px)');
    const h = () => setIsMobile(mq.matches);
    mq.addEventListener('change', h); return () => mq.removeEventListener('change', h);
  }, []);
  const idx = ((i % list.length) + list.length) % list.length;
  const a = list[idx];
  const cardW = isMobile ? 'min(360px, 90vw)' : 'min(330px, 86vw)';
  const go = (d) => { setInvoked(false); setI((v) => v + d); };
  React.useEffect(() => { setI(0); }, [sphereF]);
  React.useEffect(() => {
    const h = (e) => { if (e.key === 'ArrowRight') go(1); if (e.key === 'ArrowLeft') go(-1); };
    window.addEventListener('keydown', h); return () => window.removeEventListener('keydown', h);
  }, [list.length]);

  const chip = (active, label, on, icon, k) => (
    <button key={k} onClick={on} style={{ flexShrink: 0, display: 'inline-flex', alignItems: 'center', gap: 6, fontFamily: 'var(--ar-font-serif)', fontSize: 14, fontWeight: 600,
      padding: '6px 13px', borderRadius: 3, cursor: 'pointer', border: `1px solid ${active ? 'var(--ar-magenta-ink)' : 'var(--ar-line-strong)'}`,
      background: active ? 'var(--ar-magenta-soft)' : 'var(--ar-surface)', color: active ? 'var(--ar-magenta-ink)' : 'var(--ar-ink-2)' }}>
      {icon && <Icon sphere={icon} size={14} color={active ? 'var(--ar-magenta-ink)' : 'var(--ar-aqua-ink)'} />}{label}</button>
  );

  const ctrl = (label, on, primary) => (
    <button onClick={on} style={{ fontFamily: 'ui-monospace, SF Mono, Menlo, monospace', fontSize: 13, fontWeight: 600, letterSpacing: '.08em',
      width: 54, height: 54, borderRadius: '50%', cursor: 'pointer', border: `1px solid ${primary ? 'var(--ar-magenta-ink)' : 'var(--ar-line-strong)'}`,
      background: primary ? 'var(--ar-ink)' : 'var(--ar-surface)', color: primary ? '#F4ECFF' : 'var(--ar-ink-2)', boxShadow: primary ? '0 0 18px rgba(255,0,255,.3)' : 'none' }}>{label}</button>
  );

  /* boutons d'action ronds — mode Tinder mobile */
  const action = (node, label, on, size, primary) => (
    <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 7 }}>
      <button onClick={on} style={{ display: 'grid', placeItems: 'center', width: size, height: size, borderRadius: '50%', cursor: 'pointer',
        border: `1px solid ${primary ? 'var(--ar-magenta-ink)' : 'var(--ar-line-strong)'}`, background: primary ? 'var(--ar-ink)' : 'var(--ar-surface)',
        color: primary ? '#F4ECFF' : 'var(--ar-ink-2)', boxShadow: primary ? '0 0 24px rgba(255,0,255,.4)' : 'var(--ar-shadow-soft)',
        fontFamily: 'ui-monospace, monospace', fontSize: Math.round(size * 0.42), fontWeight: 600, lineHeight: 1 }}>{node}</button>
      <span style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 10, fontWeight: 600, letterSpacing: '.12em', textTransform: 'uppercase', color: primary ? 'var(--ar-magenta-ink)' : 'var(--ar-ink-3)' }}>{label}</span>
    </div>
  );

  return (
    <Page active="tirage.html">
      <header className="ulk-wrap ulk-tirage-head" style={{ textAlign: 'center' }}>
        <Kicker style={{ textAlign: 'center' }}>Le tirage</Kicker>
        <h1 style={{ fontFamily: 'var(--ar-font-display)', fontSize: isMobile ? 27 : 'clamp(38px,4.6vw,58px)', color: 'var(--ar-ink)', margin: isMobile ? '6px 0 0' : '12px 0 0' }}>{isMobile ? 'Tirez une carte' : 'Feuilletez le panthéon'}</h1>
        {!isMobile && (
          <p style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 17, color: 'var(--ar-ink-2)', maxWidth: '52ch', margin: '12px auto 0', lineHeight: 1.6 }}>
            98 arcanes, une à la fois. Inclinez la carte, parcourez les sphères, invoquez l'agent.
          </p>
        )}
      </header>

      <div className={isMobile ? 'ulk-chips-scroll' : 'ulk-wrap'} style={isMobile
        ? { padding: '14px 16px 2px', display: 'flex', flexWrap: 'nowrap', gap: 8, overflowX: 'auto', WebkitOverflowScrolling: 'touch' }
        : { padding: '20px 16px 0', display: 'flex', flexWrap: 'wrap', gap: 8, justifyContent: 'center' }}>
        {chip(sphereF === 'all', 'Toutes', () => setSphereF('all'), null, 'all')}
        {window.SPHERES.map((s) => chip(sphereF === s.slug, s.name.replace('Les ', ''), () => setSphereF(s.slug), s.slug, s.slug))}
      </div>

      {/* Deck */}
      <div style={{ position: 'relative', display: 'grid', placeItems: 'center', padding: isMobile ? '18px 0 4px' : '36px 0 8px', minHeight: isMobile ? 'min(74vh, 560px)' : 540 }}>
        {/* cartes fantômes derrière */}
        <div style={{ position: 'absolute', width: cardW, aspectRatio: 0.69, borderRadius: 16, background: 'var(--ar-surface-2)', border: '1px solid var(--ar-line)', transform: 'translateY(14px) rotate(-5deg) scale(.93)', opacity: .5 }} />
        <div style={{ position: 'absolute', width: cardW, aspectRatio: 0.69, borderRadius: 16, background: 'var(--ar-surface)', border: '1px solid var(--ar-line-strong)', transform: 'translateY(8px) rotate(4deg) scale(.96)', opacity: .7 }} />
        <HearthCard key={a.slug + idx} a={a} swipe={isMobile} w={cardW} onSwipe={(dir) => go(dir)} />
      </div>

      {/* Indice gestuel — mobile */}
      {isMobile && (
        <div style={{ textAlign: 'center', padding: '4px 16px 0', fontFamily: 'ui-monospace, SF Mono, Menlo, monospace', fontSize: 11, letterSpacing: '.12em', textTransform: 'uppercase', color: 'var(--ar-ink-3)' }}>
          ‹ Glissez la carte → &nbsp;·&nbsp; touchez Invoquer
        </div>
      )}

      {/* Contrôles */}
      {isMobile ? (
        <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 10, padding: '6px 16px 0' }}>
          <div style={{ fontFamily: 'var(--ar-font-numeral)', fontWeight: 500, fontSize: 19, color: 'var(--ar-magenta-ink)' }}>{idx + 1} / {list.length}</div>
          <div style={{ display: 'flex', alignItems: 'flex-end', gap: 20 }}>
            {action('‹', 'Retour', () => go(-1), 56)}
            {action(<Icon name="interface-essential-crown" size={28} color="#F4ECFF" />, 'Invoquer', () => setInvoked(true), 72, true)}
            {action('›', 'Suivant', () => go(1), 56)}
          </div>
        </div>
      ) : (
        <div className="ulk-wrap" style={{ padding: '8px 32px 0', display: 'flex', alignItems: 'center', justifyContent: 'center', gap: 22 }}>
          {ctrl('←', () => go(-1))}
          <div style={{ textAlign: 'center', minWidth: 120 }}>
            <div style={{ fontFamily: 'var(--ar-font-numeral)', fontWeight: 500, fontSize: 22, color: 'var(--ar-magenta-ink)' }}>{idx + 1} / {list.length}</div>
            <Button as="button" onClick={() => setInvoked(true)} size="sm" style={{ marginTop: 8 }}>Invoquer</Button>
          </div>
          {ctrl('→', () => go(1), true)}
        </div>
      )}

      {/* Workflows */}
      <section className="ulk-wrap ulk-tirage-sec">
        <Kicker>Les workflows</Kicker>
        <h2 style={{ fontFamily: 'var(--ar-font-display)', fontSize: 36, color: 'var(--ar-ink)', margin: '10px 0 24px' }}>Enchaînements possibles</h2>
        <div className="ulk-wf-grid">
          {WORKFLOWS.map((w) => (
            <div key={w.title} className="ulk-card" style={{ border: '1px solid var(--ar-line-strong)', borderRadius: 10, background: 'var(--ar-surface)', padding: '22px 24px', boxShadow: 'var(--ar-shadow-soft)' }}>
              <div style={{ fontFamily: 'var(--ar-font-display)', fontSize: 24, color: 'var(--ar-ink)' }}>{w.title}</div>
              <p style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 15, lineHeight: 1.5, color: 'var(--ar-ink-2)', margin: '6px 0 16px' }}>{w.body}</p>
              <div style={{ display: 'flex', alignItems: 'center', gap: 4, flexWrap: 'wrap' }}>
                {w.chain.map((id, k) => {
                  const ag = window.ALL_AGENTS.find((y) => y.slug === id);
                  return (
                    <React.Fragment key={id}>
                      {k > 0 && <span style={{ color: 'var(--ar-magenta-ink)', fontFamily: 'ui-monospace, monospace', fontSize: 13 }}>→</span>}
                      <a href={`agent.html?slug=${id}`} style={{ display: 'inline-flex', alignItems: 'center', gap: 6, textDecoration: 'none', padding: '6px 11px', borderRadius: 3, border: '1px solid var(--ar-line)', background: 'var(--ar-surface-2)' }}>
                        {ag && <Icon sphere={ag.sphere} size={14} />}
                        <span style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 13, fontWeight: 600, color: 'var(--ar-ink)' }}>{ag ? ag.name : id}</span>
                      </a>
                    </React.Fragment>
                  );
                })}
              </div>
            </div>
          ))}
        </div>
      </section>

      {invoked && <InvokePanel a={a} onClose={() => setInvoked(false)} />}
    </Page>
  );
}

/* ── Rituel d'invocation (overlay magique, reste sur la page) ── */
function InvokePanel({ a, onClose }) {
  const { Code } = window;
  const { Badge, Icon } = DSt;
  const x = window.agentExtra(a);
  React.useEffect(() => {
    const h = (e) => { if (e.key === 'Escape') onClose(); };
    window.addEventListener('keydown', h); return () => window.removeEventListener('keydown', h);
  }, []);
  const corner = (pos) => <span style={{ position: 'absolute', width: 14, height: 14, borderColor: 'var(--ar-magenta)', borderStyle: 'solid', zIndex: 3, ...pos }} />;
  return (
    <div className="ulk-invoke-bd" onClick={onClose} style={{ position: 'fixed', inset: 0, zIndex: 100, display: 'grid', placeItems: 'center', padding: 24,
      background: 'rgba(8,0,18,.74)', backdropFilter: 'blur(8px)', WebkitBackdropFilter: 'blur(8px)' }}>
      {/* explosion de sigil */}
      <span className="ulk-burst" style={{ position: 'absolute', top: '50%', left: '50%', width: 420, height: 420, borderRadius: '50%', pointerEvents: 'none',
        background: 'radial-gradient(circle, rgba(255,0,255,.5), rgba(0,229,255,.22) 40%, transparent 66%)' }} />
      <div className="ulk-invoke-panel" onClick={(e) => e.stopPropagation()} style={{ position: 'relative', width: 'min(560px, 94vw)', maxHeight: '88vh', overflowY: 'auto',
        background: 'radial-gradient(130% 90% at 50% 0%, #25004A 0%, #15002A 55%, #0D0019 100%)', border: '1px solid var(--ar-magenta)', borderRadius: 14, padding: '30px 32px' }}>
        {corner({ top: 9, left: 9, borderWidth: '2px 0 0 2px' })}
        {corner({ top: 9, right: 9, borderWidth: '2px 2px 0 0' })}
        {corner({ bottom: 9, left: 9, borderWidth: '0 0 2px 2px' })}
        {corner({ bottom: 9, right: 9, borderWidth: '0 2px 2px 0' })}
        <button onClick={onClose} aria-label="Fermer" style={{ position: 'absolute', top: 14, right: 16, zIndex: 4, background: 'none', border: 'none', cursor: 'pointer',
          fontFamily: 'ui-monospace, monospace', fontSize: 18, color: '#C9B8E8' }}>✕</button>
        <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
          <span style={{ display: 'grid', placeItems: 'center', width: 52, height: 52, borderRadius: '50%', background: 'radial-gradient(circle at 50% 32%, #2A0050, #140026)', border: '1px solid var(--ar-magenta)', boxShadow: '0 0 22px rgba(255,0,255,.45)' }}>
            <Icon sphere={a.sphere} size={26} color="#7DF0FF" />
          </span>
          <div>
            <div style={{ display: 'flex', alignItems: 'center', gap: 9 }}>
              <span style={{ fontFamily: 'var(--ar-font-numeral)', fontWeight: 500, fontSize: 18, color: '#F4B8EE' }}>{String(a.n).padStart(2, '0')}</span>
              <Badge model={a.model} onDark>{a.model.charAt(0).toUpperCase() + a.model.slice(1)}</Badge>
            </div>
            <div style={{ fontFamily: 'var(--ar-font-ui)', fontSize: 9, fontWeight: 600, letterSpacing: '.16em', textTransform: 'uppercase', color: '#5BE7FA', marginTop: 4 }}>{a.sphereName} · {a.subtitle}</div>
          </div>
        </div>
        <h2 style={{ fontFamily: 'var(--ar-font-display)', fontSize: 48, color: '#F4ECFF', margin: '14px 0 0', lineHeight: 1 }}>{a.name}</h2>
        <p style={{ fontFamily: 'var(--ar-font-serif)', fontStyle: 'italic', fontSize: 17, lineHeight: 1.45, color: '#E8B8E0', margin: '12px 0 0' }}>« {x.quote} »</p>
        <p style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 15.5, lineHeight: 1.6, color: '#C9B8E8', margin: '16px 0 0' }}>{x.office}</p>
        <div style={{ display: 'flex', flexWrap: 'wrap', gap: 7, margin: '18px 0 0' }}>
          {x.tools.map((t) => <span key={t} style={{ fontFamily: 'ui-monospace, monospace', fontSize: 11.5, padding: '4px 9px', borderRadius: 3, background: 'rgba(255,0,255,.1)', color: '#F4B8EE', border: '1px solid rgba(255,0,255,.25)' }}>{t}</span>)}
        </div>
        <div style={{ margin: '18px 0 0' }}><Code label="invocation">{x.invocation.split(' · ').join('\n')}</Code></div>
        <div style={{ display: 'flex', gap: 10, margin: '20px 0 0', alignItems: 'center', flexWrap: 'wrap' }}>
          <a href={`agent.html?slug=${a.slug}`} style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 15, fontWeight: 600, color: '#F4B8EE', textDecoration: 'none' }}>Fiche complète →</a>
          <span style={{ flex: 1 }} />
          <button onClick={onClose} style={{ fontFamily: 'ui-monospace, monospace', fontSize: 11, fontWeight: 600, letterSpacing: '.1em', textTransform: 'uppercase', padding: '9px 16px', borderRadius: 3, cursor: 'pointer', background: 'transparent', border: '1px solid rgba(255,255,255,.2)', color: '#C9B8E8' }}>Congédier</button>
        </div>
      </div>
    </div>
  );
}

Object.assign(window, { TiragePage });
