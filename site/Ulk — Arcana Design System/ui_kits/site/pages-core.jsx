/* ulk · Arcana — pages principales : Accueil, Panthéon, Agents, Fiche agent. */
const DS = window.UlkArcanaDesignSystem_d796c7;
const RAWP = (img) => `../../assets/illustrations/raw/${img}.${img === 'gardiens' ? 'png' : 'jpg'}`;
const qs = (k) => new URLSearchParams(location.search).get(k);

/* ── Console arcane (hero accueil) — ni macOS, ni CRT ── */
function HeroSpread() {
  const L = ({ children, c }) => <div style={{ color: c || '#C9B8E8', whiteSpace: 'pre-wrap' }}>{children}</div>;
  const corner = (pos) => (
    <span style={{ position: 'absolute', width: 13, height: 13, borderColor: 'var(--ar-magenta-ink)', borderStyle: 'solid', zIndex: 4, pointerEvents: 'none',
      ...pos }} />
  );
  return (
    <div style={{ position: 'relative', borderRadius: 10, overflow: 'hidden', background: '#0D0019', border: '1px solid var(--ar-magenta-ink)', boxShadow: 'var(--ar-shadow-spread), 0 0 46px rgba(255,0,255,0.16)' }}>
      <img src={RAWP('souverains')} alt="" className="ulk-engraving" style={{ position: 'absolute', inset: 0, width: '100%', height: '100%', objectFit: 'cover', objectPosition: 'center 16%', opacity: 0.09 }} />
      {corner({ top: 7, left: 7, borderWidth: '1.5px 0 0 1.5px' })}
      {corner({ top: 7, right: 7, borderWidth: '1.5px 1.5px 0 0' })}
      {corner({ bottom: 7, left: 7, borderWidth: '0 0 1.5px 1.5px' })}
      {corner({ bottom: 7, right: 7, borderWidth: '0 1.5px 1.5px 0' })}
      <div style={{ position: 'relative', display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '11px 18px', borderBottom: '1px solid rgba(255,0,255,0.18)', fontFamily: 'ui-monospace, SF Mono, Menlo, monospace', fontSize: 11, letterSpacing: '.18em', textTransform: 'uppercase' }}>
        <span style={{ color: '#5BE7FA', textShadow: '0 0 8px rgba(0,229,255,.5)' }}><span style={{ color: '#E86FD0' }}>◈</span>&nbsp; Ulk · console arcane</span>
        <span style={{ color: '#7A6A92' }}>v6.0</span>
      </div>
      <div style={{ position: 'relative', padding: '20px 22px 22px', fontFamily: 'ui-monospace, SF Mono, Menlo, monospace', fontSize: 13.5, lineHeight: 1.75, textShadow: '0 0 7px rgba(170,110,255,0.28)' }}>
        <L c="#5BE7FA">$ brew install izo/tap/ulk &amp;&amp; ulk install</L>
        <L c="#7A6A92">  ✓ 98 agents · 9 sphères → ~/.claude/</L>
        <L>{' '}</L>
        <L c="#5BE7FA">$ claude</L>
        <L><span style={{ color: '#E86FD0' }}>&gt; /ulk:bruce</span> go</L>
        <L>{' '}</L>
        <L c="#F4B8EE">  ⟡ Bruce · Orchestrateur (opus)</L>
        <L c="#C9B8E8">  Diagnostic via Godspeed… stack : Astro détectée.</L>
        <L c="#C9B8E8">  Spec + backlog Kanban générés.</L>
        <L c="#F4ECFF">  On démarre ? <span style={{ background: '#E86FD0', color: '#0D0019', boxShadow: '0 0 10px rgba(255,0,255,.6)' }}>&nbsp;▍&nbsp;</span></L>
      </div>
    </div>
  );
}

/* ── ACCUEIL ── */
function Accueil() {
  const { Page, Kicker, SectionTitle, Code } = window;
  const { Button, Icon } = DS;
  return (
    <Page active="index.html">
      {/* Hero */}
      <header className="ulk-wrap ulk-hero" style={{ paddingTop: 64, paddingBottom: 40 }}>
        <div>
          <Kicker>Open Source · Claude Code</Kicker>
          <h1 style={{ fontFamily: 'var(--ar-font-display)', fontSize: 'clamp(44px,5.4vw,72px)', lineHeight: 1.02, color: 'var(--ar-ink)', margin: '18px 0 0' }}>
            Un panthéon<br />d'agents pour<br /><span style={{ color: 'var(--ar-magenta-ink)' }}>Claude Code.</span>
          </h1>
          <p style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 19, lineHeight: 1.6, color: 'var(--ar-ink-2)', maxWidth: '46ch', margin: '20px 0 28px' }}>
            98 agents IA spécialisés, organisés en 9 sphères de pouvoir. Orchestrer, forger, juger, garder. Vous n'avez qu'un nom à retenir : <strong style={{ color: 'var(--ar-ink)' }}>Bruce</strong>.
          </p>
          <div style={{ display: 'flex', gap: 12, flexWrap: 'wrap' }}>
            <Button as="a" href="install.html">Installer ulk</Button>
            <Button as="a" href="pantheon.html" variant="ghost">Explorer le panthéon</Button>
          </div>
        </div>
        <HeroSpread />
      </header>

      {/* Quick start */}
      <section className="ulk-wrap" style={{ paddingTop: 40, paddingBottom: 40 }}>
        <Kicker>Démarrer en 30 secondes</Kicker>
        <div className="ulk-g3" style={{ '--g': '18px', marginTop: 18 }}>
          {window.QUICKSTART.map((q) => (
            <div key={q.step} style={{ display: 'flex', flexDirection: 'column' }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 9, marginBottom: 10 }}>
                <span style={{ fontFamily: 'var(--ar-font-numeral)', fontWeight: 500, fontSize: 20, color: 'var(--ar-magenta-ink)' }}>{q.step}</span>
                <span style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 12, fontWeight: 600, letterSpacing: '.06em', color: 'var(--ar-ink)' }}>{q.title}</span>
              </div>
              <Code grow>{q.code}</Code>
            </div>
          ))}
        </div>
      </section>

      {/* Pipeline */}
      <section className="ulk-wrap" style={{ paddingTop: 40, paddingBottom: 40 }}>
        <Kicker>Le pipeline</Kicker>
        <SectionTitle style={{ marginTop: 10, marginBottom: 28 }}>Un cycle de projet, cinq offices</SectionTitle>
        <div className="ulk-g5" style={{ '--g': '14px' }}>
          {window.PIPELINE.map((p, i) => (
            <div key={p.n} className="ulk-card" style={{ position: 'relative', border: '1px solid var(--ar-line-strong)', borderRadius: 8, background: 'var(--ar-surface)', padding: '18px 16px', boxShadow: 'var(--ar-shadow-soft)' }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
                <Icon sphere={p.icon} size={22} />
                <span style={{ fontFamily: 'var(--ar-font-numeral)', fontWeight: 500, fontSize: 16, color: 'var(--ar-ink-3)' }}>{p.n}</span>
              </div>
              <div style={{ fontFamily: 'var(--ar-font-display)', fontSize: 19, color: 'var(--ar-ink)', marginTop: 12 }}>{p.title}</div>
              <div style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 9, fontWeight: 600, letterSpacing: '.12em', textTransform: 'uppercase', color: 'var(--ar-magenta-ink)', marginTop: 4 }}>{p.agent}</div>
              <p style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 13, lineHeight: 1.5, color: 'var(--ar-ink-3)', margin: '8px 0 0' }}>{p.body}</p>
            </div>
          ))}
        </div>
      </section>

      {/* Orchestration — graphe mystique */}
      <section className="ulk-wrap" style={{ paddingTop: 40, paddingBottom: 40 }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-end', marginBottom: 24 }}>
          <div><Kicker>Orchestration</Kicker><SectionTitle style={{ marginTop: 10 }}>Bruce convoque le panthéon</SectionTitle></div>
          <a href="use-cases.html" style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 15, fontWeight: 600, color: 'var(--ar-magenta-ink)', textDecoration: 'none' }}>Les cas d'usage →</a>
        </div>
        <window.MysticGraph />
      </section>

      {/* Panthéon teaser */}
      <section className="ulk-wrap" style={{ paddingTop: 40, paddingBottom: 20 }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-end', marginBottom: 24 }}>
          <div><Kicker>Les 9 sphères</Kicker><SectionTitle style={{ marginTop: 10 }}>Le panthéon</SectionTitle></div>
          <a href="pantheon.html" style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 12, fontWeight: 600, color: 'var(--ar-magenta-ink)', textDecoration: 'none' }}>Tirer les cartes →</a>
        </div>
        <div className="ulk-g3" style={{ '--g': '20px' }}>
          {window.SPHERES.slice(0, 3).map((s) => (
            <DS.TarotCard key={s.slug} number={s.no} name={s.name} role={`${s.subtitle} · ${s.agents.length} agents`}
              sphere={s.slug} img={RAWP(s.img)} count={`${s.agents.length} agents`} as="a" href={`pantheon.html?sphere=${s.slug}`} />
          ))}
        </div>
      </section>
    </Page>
  );
}

/* ── PANTHÉON (index + détail sphère via ?sphere) ── */
function Pantheon() {
  const { Page, Kicker, SectionTitle } = window;
  const { TarotCard, AgentCard, Icon } = DS;
  const slug = qs('sphere');
  const sphere = slug && window.SPHERES.find((s) => s.slug === slug);

  if (sphere) {
    return (
      <Page active="pantheon.html">
        <div className="ulk-wrap" style={{ paddingTop: 28 }}>
          <a href="pantheon.html" style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 11, fontWeight: 600, letterSpacing: '.1em', textTransform: 'uppercase', color: 'var(--ar-ink-3)', textDecoration: 'none' }}>← Les 9 sphères</a>
        </div>
        <div className="ulk-wrap">
          <div data-sphere={sphere.slug} style={{ margin: '18px 0 0', position: 'relative', borderRadius: 8, overflow: 'hidden', border: '1px solid var(--ar-ink)', height: 300, background: 'var(--ar-ink)' }}>
            <img src={RAWP(sphere.img)} alt="" className="ulk-engraving" style={{ position: 'absolute', inset: 0, width: '100%', height: '100%', objectFit: 'cover', objectPosition: 'center 25%' }} />
            <div style={{ position: 'absolute', inset: 0, background: 'linear-gradient(90deg, rgba(10,0,20,.95) 8%, rgba(10,0,20,.78) 42%, rgba(10,0,20,.15) 78%, rgba(10,0,20,0) 100%)' }} />
            <div style={{ position: 'absolute', inset: 9, border: '1px solid rgba(255,0,255,.26)', borderRadius: 6 }} />
            <div style={{ position: 'relative', padding: 'clamp(22px,5vw,38px) clamp(20px,5vw,44px)', maxWidth: 560 }}>
              <div style={{ fontFamily: 'var(--ar-font-numeral)', fontWeight: 500, fontSize: 26, letterSpacing: '.04em', color: '#F4B8EE' }}>{sphere.no}</div>
              <h1 style={{ fontFamily: 'var(--ar-font-display)', fontSize: 'clamp(32px,8vw,46px)', color: '#F4ECFF', margin: '6px 0 0', lineHeight: 1 }}>{sphere.name}</h1>
              <div style={{ display: 'flex', alignItems: 'center', gap: 8, fontFamily: 'var(--ar-font-serif)', fontSize: 10, fontWeight: 600, letterSpacing: '.2em', textTransform: 'uppercase', color: '#F4B8EE', marginTop: 12 }}>
                <Icon sphere={sphere.slug} size={15} color="#5BE7FA" /><span>{sphere.subtitle} · {sphere.agents.length} agents</span>
              </div>
              <p style={{ fontFamily: 'var(--ar-font-serif)', fontStyle: 'italic', fontSize: 17, lineHeight: 1.55, color: '#D6C8EE', marginTop: 14, maxWidth: '40ch' }}>{sphere.blurb}</p>
            </div>
          </div>
        </div>
        <div className="ulk-wrap" style={{ paddingTop: 36 }}>
          <Kicker>Les arcanes de la sphère</Kicker>
          <div className="ulk-g4" style={{ '--g': '16px', marginTop: 18 }}>
            {sphere.agents.map((a) => (
              <AgentCard key={a.name + a.n} number={String(a.n).padStart(2, '0')} name={a.name} sphere={sphere.slug}
                sphereLabel={`${sphere.name.replace('Les ', '')} · ${sphere.subtitle}`} model={a.model} description={a.desc}
                img={RAWP(sphere.img)} as="a" href={`agent.html?slug=${a.name.toLowerCase().replace(/[^a-z0-9]+/g, '-')}`} />
            ))}
          </div>
        </div>
      </Page>
    );
  }

  return (
    <Page active="pantheon.html">
      <header className="ulk-wrap" style={{ paddingTop: 56, paddingBottom: 8, textAlign: 'center' }}>
        <Kicker style={{ textAlign: 'center' }}>98 arcanes · 9 sphères</Kicker>
        <h1 style={{ fontFamily: 'var(--ar-font-display)', fontSize: 'clamp(40px,5vw,62px)', color: 'var(--ar-ink)', margin: '14px 0 0' }}>Le Panthéon</h1>
        <p style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 18, color: 'var(--ar-ink-2)', maxWidth: '52ch', margin: '14px auto 0', lineHeight: 1.6 }}>
          Chaque sphère préside à un office. Tirez une carte, convoquez la divinité, laissez-la œuvrer.
        </p>
      </header>
      <div className="ulk-wrap ulk-g3" style={{ paddingTop: 36, '--g': '22px' }}>
        {window.SPHERES.map((s) => (
          <TarotCard key={s.slug} number={s.no} name={s.name} role={`${s.subtitle} · ${s.agents.slice(0, 3).map((a) => a.name).join(' · ')}`}
            sphere={s.slug} img={RAWP(s.img)} count={`${s.agents.length} agents`} as="a" href={`pantheon.html?sphere=${s.slug}`} />
        ))}
      </div>
    </Page>
  );
}

/* ── AGENTS (index, filtrable) ── */
function AgentsIndex() {
  const { Page, Kicker } = window;
  const { AgentCard, Icon } = DS;
  const [sphereF, setSphereF] = React.useState('all');
  const [modelF, setModelF] = React.useState('all');
  const agents = window.ALL_AGENTS.filter((a) =>
    (sphereF === 'all' || a.sphere === sphereF) && (modelF === 'all' || a.model === modelF));

  const chip = (active, label, on, icon, ckey) => (
    <button key={ckey} onClick={on} style={{
      display: 'inline-flex', alignItems: 'center', gap: 6,
      fontFamily: 'var(--ar-font-serif)', fontSize: 11, fontWeight: 600, letterSpacing: '.04em',
      padding: '7px 13px', borderRadius: 3, cursor: 'pointer',
      border: `1px solid ${active ? 'var(--ar-magenta-ink)' : 'var(--ar-line-strong)'}`,
      background: active ? 'var(--ar-magenta-soft)' : 'var(--ar-surface)',
      color: active ? 'var(--ar-magenta-ink)' : 'var(--ar-ink-2)',
    }}>{icon && <Icon sphere={icon} size={14} color={active ? 'var(--ar-magenta-ink)' : 'var(--ar-aqua-ink)'} />}{label}</button>
  );

  return (
    <Page active="agents.html">
      <header className="ulk-wrap" style={{ paddingTop: 52, paddingBottom: 8 }}>
        <Kicker>Le catalogue</Kicker>
        <h1 style={{ fontFamily: 'var(--ar-font-display)', fontSize: 'clamp(38px,4.6vw,56px)', color: 'var(--ar-ink)', margin: '12px 0 0' }}>Les 98 arcanes</h1>
        <p style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 17, color: 'var(--ar-ink-2)', maxWidth: '56ch', margin: '12px 0 0', lineHeight: 1.6 }}>
          Un agent par tâche. Chacun est un fichier markdown avec un frontmatter — rôle, modèle, outils, invocation.
        </p>
      </header>
      <div className="ulk-wrap" style={{ paddingTop: 24 }}>
        <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8, marginBottom: 10 }}>
          {chip(sphereF === 'all', 'Toutes les sphères', () => setSphereF('all'), null, 'all')}
          {window.SPHERES.map((s) => chip(sphereF === s.slug, s.name.replace('Les ', ''), () => setSphereF(s.slug), s.slug, s.slug))}
        </div>
        <div style={{ display: 'flex', gap: 8 }}>
          {chip(modelF === 'all', 'Tous modèles', () => setModelF('all'), null, 'm-all')}
          {chip(modelF === 'opus', 'Opus', () => setModelF('opus'), null, 'm-opus')}
          {chip(modelF === 'sonnet', 'Sonnet', () => setModelF('sonnet'), null, 'm-sonnet')}
          {chip(modelF === 'haiku', 'Haiku', () => setModelF('haiku'), null, 'm-haiku')}
        </div>
        <div style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 11, color: 'var(--ar-ink-3)', margin: '16px 0 0' }}>{agents.length} arcanes</div>
        <div className="ulk-g4" style={{ '--g': '16px', marginTop: 12 }}>
          {agents.map((a) => (
            <AgentCard key={a.slug + a.sphere + a.n} number={String(a.n).padStart(2, '0')} name={a.name} sphere={a.sphere}
              sphereLabel={`${a.sphereName} · ${a.subtitle}`} model={a.model} description={a.desc}
              img={RAWP(a.sphere)} as="a" href={`agent.html?slug=${a.slug}`} />
          ))}
        </div>
      </div>
    </Page>
  );
}

/* ── FICHE AGENT (?slug) ── */
function AgentDetail() {
  const { Page, Code } = window;
  const { Badge, Icon, Button } = DS;
  const slug = qs('slug') || 'bruce';
  const a = window.ALL_AGENTS.find((x) => x.slug === slug) || window.ALL_AGENTS.find((x) => x.slug === 'bruce');
  const x = window.agentExtra(a);
  const sphere = window.SPHERES.find((s) => s.slug === a.sphere);
  const siblings = sphere.agents.filter((s) => s.name !== a.name).slice(0, 5);
  const meta = [
    ['Modèle', a.model.charAt(0).toUpperCase() + a.model.slice(1)],
    ['Effort', x.effort], ['Phase', x.phase], ['Durabilité', x.durability], ['Type', x.type],
  ];

  return (
    <Page active="agents.html">
      <div className="ulk-wrap" style={{ paddingTop: 28 }}>
        <a href="agents.html" style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 11, fontWeight: 600, letterSpacing: '.1em', textTransform: 'uppercase', color: 'var(--ar-ink-3)', textDecoration: 'none' }}>← Les 98 arcanes</a>
      </div>
      <div className="ulk-wrap ulk-split" style={{ paddingTop: 20 }}>
        {/* Carte tarot de l'agent */}
        <div className="ulk-split-card" style={{ position: 'sticky', top: 80 }}>
          <div style={{ position: 'relative', aspectRatio: 0.66, borderRadius: 10, overflow: 'hidden', border: '1px solid var(--ar-magenta-ink)', background: 'var(--ar-ink)', boxShadow: 'var(--ar-shadow-card)' }}>
            <img src={RAWP(a.sphere)} alt="" className="ulk-engraving" style={{ position: 'absolute', inset: 0, width: '100%', height: '100%', objectFit: 'cover', objectPosition: 'center 16%' }} />
            <div style={{ position: 'absolute', inset: 0, background: 'linear-gradient(180deg, rgba(10,0,20,.62) 0%, rgba(10,0,20,0) 24%, rgba(10,0,20,0) 46%, rgba(10,0,20,.8) 82%, rgba(10,0,20,.94) 100%)' }} />
            <div style={{ position: 'absolute', inset: 7, border: '1px solid rgba(255,0,255,.3)', borderRadius: 6 }} />
            <div style={{ position: 'absolute', top: 12, left: 0, right: 0, textAlign: 'center', fontFamily: 'var(--ar-font-numeral)', fontWeight: 500, fontSize: 26, letterSpacing: '.04em', color: '#F4B8EE', textShadow: '0 1px 6px rgba(0,0,0,.7)' }}>{String(a.n).padStart(2, '0')}</div>
            <div style={{ position: 'absolute', bottom: 12, right: 12 }}><Icon sphere={a.sphere} size={17} color="#5BE7FA" /></div>
            <div style={{ position: 'absolute', bottom: 0, left: 0, right: 0, padding: '0 14px 18px', textAlign: 'center' }}>
              <div style={{ fontFamily: 'var(--ar-font-display)', fontSize: 28, color: '#F4ECFF' }}>{a.name}</div>
              <div style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 10, letterSpacing: '.04em', color: '#C9B8E8', marginTop: 4 }}>{a.sphereName} · {a.subtitle}</div>
            </div>
          </div>
          <a href={`pantheon.html?sphere=${a.sphere}`} style={{ display: 'block', textAlign: 'center', marginTop: 14, fontFamily: 'var(--ar-font-serif)', fontSize: 11, fontWeight: 600, letterSpacing: '.08em', color: 'var(--ar-magenta-ink)', textDecoration: 'none' }}>
            Sphère {sphere.no} · {sphere.name} →
          </a>
        </div>

        {/* Détail */}
        <div>
          <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
            <Badge model={a.model}>{a.model.charAt(0).toUpperCase() + a.model.slice(1)}</Badge>
            <span style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 10, fontWeight: 600, letterSpacing: '.14em', textTransform: 'uppercase', color: 'var(--ar-ink-3)' }}>Arcane {String(a.n).padStart(2, '0')}</span>
          </div>
          <h1 style={{ fontFamily: 'var(--ar-font-display)', fontSize: 'clamp(40px,9vw,56px)', color: 'var(--ar-ink)', margin: '10px 0 0', lineHeight: 1 }}>{a.name}</h1>
          <p style={{ fontFamily: 'var(--ar-font-serif)', fontStyle: 'italic', fontSize: 19, lineHeight: 1.5, color: 'var(--ar-magenta-ink)', margin: '14px 0 0', maxWidth: '46ch' }}>« {x.quote} »</p>

          <h2 style={{ fontFamily: 'var(--ar-font-display)', fontSize: 22, color: 'var(--ar-ink)', margin: '32px 0 8px' }}>Office</h2>
          <p style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 17, lineHeight: 1.65, color: 'var(--ar-ink-2)', margin: 0, maxWidth: '62ch' }}>{x.office}</p>

          {/* Meta grid */}
          <div className="ulk-meta" style={{ border: '1px solid var(--ar-line-strong)', borderRadius: 8, overflow: 'hidden', margin: '28px 0 0', background: 'var(--ar-surface)' }}>
            {meta.map(([k, v], i) => (
              <div key={k} style={{ padding: '14px 16px', borderLeft: i ? '1px solid var(--ar-line)' : 'none' }}>
                <div style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 8.5, fontWeight: 600, letterSpacing: '.16em', textTransform: 'uppercase', color: 'var(--ar-ink-3)' }}>{k}</div>
                <div style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 13, fontWeight: 600, color: 'var(--ar-ink)', marginTop: 5 }}>{v}</div>
              </div>
            ))}
          </div>

          {/* Outils + invocation */}
          <div className="ulk-g2" style={{ '--g': '22px', marginTop: 28 }}>
            <div>
              <h2 style={{ fontFamily: 'var(--ar-font-display)', fontSize: 22, color: 'var(--ar-ink)', margin: '0 0 12px' }}>Outils</h2>
              <div style={{ display: 'flex', flexWrap: 'wrap', gap: 7 }}>
                {x.tools.map((t) => (
                  <span key={t} style={{ fontFamily: 'ui-monospace, monospace', fontSize: 12, padding: '5px 10px', borderRadius: 3, background: 'var(--ar-surface-2)', color: 'var(--ar-ink-2)', border: '1px solid var(--ar-line)' }}>{t}</span>
                ))}
              </div>
            </div>
            <div>
              <h2 style={{ fontFamily: 'var(--ar-font-display)', fontSize: 22, color: 'var(--ar-ink)', margin: '0 0 12px' }}>Invocation</h2>
              <Code label="Claude Code">{x.invocation.split(' · ').join('\n')}</Code>
            </div>
          </div>

          {/* Handoffs */}
          <h2 style={{ fontFamily: 'var(--ar-font-display)', fontSize: 22, color: 'var(--ar-ink)', margin: '32px 0 12px' }}>Passe la main à</h2>
          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }}>
            {x.handoffs.map((h) => {
              const ha = window.ALL_AGENTS.find((y) => y.slug === h);
              return (
                <a key={h} href={`agent.html?slug=${h}`} style={{ display: 'inline-flex', alignItems: 'center', gap: 7, fontFamily: 'var(--ar-font-serif)', fontSize: 12, fontWeight: 600, padding: '7px 13px', borderRadius: 3, border: '1px solid var(--ar-line-strong)', background: 'var(--ar-surface)', color: 'var(--ar-ink-2)', textDecoration: 'none' }}>
                  {ha && <Icon sphere={ha.sphere} size={13} />}{h}
                </a>
              );
            })}
          </div>

          {/* Siblings */}
          <h2 style={{ fontFamily: 'var(--ar-font-display)', fontSize: 22, color: 'var(--ar-ink)', margin: '36px 0 12px' }}>Même sphère</h2>
          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }}>
            {siblings.map((s) => (
              <a key={s.name} href={`agent.html?slug=${s.name.toLowerCase().replace(/[^a-z0-9]+/g, '-')}`} style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 12, fontWeight: 500, padding: '7px 13px', borderRadius: 3, border: '1px solid var(--ar-line)', background: 'var(--ar-surface)', color: 'var(--ar-ink-2)', textDecoration: 'none' }}>
                <span style={{ color: 'var(--ar-magenta-ink)', fontFamily: 'var(--ar-font-numeral)' }}>{String(s.n).padStart(2, '0')}</span> {s.name}
              </a>
            ))}
          </div>
        </div>
      </div>
    </Page>
  );
}

Object.assign(window, { Accueil, Pantheon, AgentsIndex, AgentDetail });
