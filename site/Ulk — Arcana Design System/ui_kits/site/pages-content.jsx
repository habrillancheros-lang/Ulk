/* ulk · Arcana — pages contenu : Install, CLI, Skills, IA, Use-cases, Docs, Blog, Crédits. */
const DSc = window.UlkArcanaDesignSystem_d796c7;
const RAWP = (img) => `../../assets/illustrations/raw/${img}.${img === 'gardiens' ? 'png' : 'jpg'}`;

/* Mini-rendu Markdown (titres, gras, code inline, fences, listes). */
function Markdown({ src }) {
  const { Code } = window;
  const blocks = [];
  const lines = src.split('\n');
  let i = 0, key = 0;
  let list = null;
  const flushList = () => { if (list) { blocks.push(<ul key={key++} style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 17, lineHeight: 1.7, color: 'var(--ar-ink-2)', paddingLeft: 22, margin: '8px 0' }}>{list}</ul>); list = null; } };
  const inline = (t) => {
    const parts = t.split(/(\*\*[^*]+\*\*|`[^`]+`)/g);
    return parts.map((p, j) => {
      if (p.startsWith('**')) return <strong key={j} style={{ color: 'var(--ar-ink)' }}>{p.slice(2, -2)}</strong>;
      if (p.startsWith('`')) return <code key={j} style={{ fontFamily: 'ui-monospace, monospace', fontSize: 13, background: 'var(--ar-surface-2)', padding: '2px 6px', borderRadius: 3, color: 'var(--ar-magenta-ink)' }}>{p.slice(1, -1)}</code>;
      return p;
    });
  };
  while (i < lines.length) {
    const ln = lines[i];
    if (ln.startsWith('```')) {
      flushList();
      const buf = []; i++;
      while (i < lines.length && !lines[i].startsWith('```')) { buf.push(lines[i]); i++; }
      blocks.push(<div key={key++} style={{ margin: '14px 0' }}><Code>{buf.join('\n')}</Code></div>); i++;
      continue;
    }
    if (ln.startsWith('## ')) { flushList(); blocks.push(<h2 key={key++} style={{ fontFamily: 'var(--ar-font-display)', fontSize: 28, color: 'var(--ar-ink)', margin: '34px 0 10px' }}>{inline(ln.slice(3))}</h2>); i++; continue; }
    if (ln.startsWith('### ')) { flushList(); blocks.push(<h3 key={key++} style={{ fontFamily: 'var(--ar-font-display)', fontSize: 21, color: 'var(--ar-ink)', margin: '24px 0 8px' }}>{inline(ln.slice(4))}</h3>); i++; continue; }
    if (ln.startsWith('- ')) { list = list || []; list.push(<li key={key++} style={{ margin: '4px 0' }}>{inline(ln.slice(2))}</li>); i++; continue; }
    if (ln.trim() === '') { flushList(); i++; continue; }
    flushList();
    blocks.push(<p key={key++} style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 17, lineHeight: 1.65, color: 'var(--ar-ink-2)', margin: '12px 0' }}>{inline(ln)}</p>); i++;
  }
  flushList();
  return <div>{blocks}</div>;
}

/* En-tête de page simple. */
function PageHead({ kicker, title, lede }) {
  const { Kicker } = window;
  return (
    <header className="ulk-wrap" style={{ paddingTop: 52, paddingBottom: 8 }}>
      <Kicker>{kicker}</Kicker>
      <h1 style={{ fontFamily: 'var(--ar-font-display)', fontSize: 'clamp(38px,4.6vw,56px)', color: 'var(--ar-ink)', margin: '12px 0 0' }}>{title}</h1>
      {lede && <p style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 18, color: 'var(--ar-ink-2)', maxWidth: '58ch', margin: '14px 0 0', lineHeight: 1.6 }}>{lede}</p>}
    </header>
  );
}

/* ── INSTALL ── */
function Install() {
  const { Page, Code, Kicker } = window;
  return (
    <Page active="install.html">
      <PageHead kicker="Démarrer" title="Installation" lede="ulk s'installe dans ~/.claude/ via Homebrew ou le dépôt cloné. Rien n'est écrit hors de ce répertoire." />
      <section className="ulk-wrap ulk-g2" style={{ paddingTop: 32, '--g': '28px' }}>
        <div>
          <Kicker>Homebrew (recommandé)</Kicker>
          <div style={{ marginTop: 12 }}><Code label="bash">{`brew install izo/tap/ulk\nulk install`}</Code></div>
        </div>
        <div>
          <Kicker>Depuis le dépôt</Kicker>
          <div style={{ marginTop: 12 }}><Code label="bash">{`git clone https://github.com/izo/ulk\ncd ulk\n./install.sh`}</Code></div>
        </div>
      </section>
      <section className="ulk-wrap" style={{ paddingTop: 40 }}>
        <Kicker>Flags courants</Kicker>
        <div style={{ marginTop: 14, border: '1px solid var(--ar-line-strong)', borderRadius: 8, overflow: 'hidden' }}>
          {[
            ['--dry-run', 'Simuler sans écrire de fichiers'],
            ['--with-vps', 'Inclure les 17 agents VPS'],
            ['--with-teams', 'Agent Teams (expérimental)'],
            ['--with-context-mode', 'Économie de tokens : sorties verboses en SQLite'],
            ['--with-memory-loop', 'Mémoire persistante entre sessions'],
            ['--with-figma-mcp', 'Configurer le serveur MCP Figma'],
            ['--install-deps', 'Installer les CLIs recommandés manquants'],
          ].map(([f, d], i) => (
            <div key={f} className="ulk-kv" style={{ '--kv': '280px', padding: '12px 18px', borderTop: i ? '1px solid var(--ar-line)' : 'none', background: 'var(--ar-surface)' }}>
              <code style={{ fontFamily: 'ui-monospace, monospace', fontSize: 13, color: 'var(--ar-magenta-ink)' }}>{f}</code>
              <span style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 15, color: 'var(--ar-ink-2)' }}>{d}</span>
            </div>
          ))}
        </div>
      </section>
      <section className="ulk-wrap" style={{ paddingTop: 40 }}>
        <Kicker>Première commande</Kicker>
        <div className="ulk-g3" style={{ marginTop: 14, '--g': '18px' }}>
          {window.QUICKSTART.map((q) => (
            <div key={q.step} style={{ display: 'flex', flexDirection: 'column' }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 9, marginBottom: 10 }}>
                <span style={{ fontFamily: 'var(--ar-font-numeral)', fontWeight: 500, fontSize: 20, color: 'var(--ar-magenta-ink)' }}>{q.step}</span>
                <span style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 12, fontWeight: 600, color: 'var(--ar-ink)' }}>{q.title}</span>
              </div>
              <Code grow>{q.code}</Code>
            </div>
          ))}
        </div>
        <p style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 16, color: 'var(--ar-ink-2)', marginTop: 24, maxWidth: '64ch', lineHeight: 1.6 }}>
          Mise à jour : <code style={{ fontFamily: 'ui-monospace, monospace', fontSize: 13, color: 'var(--ar-magenta-ink)' }}>git pull &amp;&amp; ./install.sh</code> — l'installeur réinstalle proprement, sans migration manuelle.
        </p>
      </section>
    </Page>
  );
}

/* ── CLI ── */
function Cli() {
  const { Page, Code, Kicker } = window;
  return (
    <Page active="install.html">
      <PageHead kicker="CLI Go · v6" title="La ligne de commande" lede="Binaire Go unique distribué via Homebrew. État persistant dans ~/.ulk/state.json, backup/rollback automatique, 72 modules typés." />
      <section className="ulk-wrap" style={{ paddingTop: 32 }}>
        <div style={{ border: '1px solid var(--ar-line-strong)', borderRadius: 8, overflow: 'hidden' }}>
          {window.CLI_COMMANDS.map(([cmd, desc], i) => (
            <div key={cmd} className="ulk-kv" style={{ '--kv': '320px', padding: '13px 18px', borderTop: i ? '1px solid var(--ar-line)' : 'none', background: 'var(--ar-surface)' }}>
              <code style={{ fontFamily: 'ui-monospace, monospace', fontSize: 13, color: 'var(--ar-magenta-ink)' }}>{cmd}</code>
              <span style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 15, color: 'var(--ar-ink-2)' }}>{desc}</span>
            </div>
          ))}
        </div>
      </section>
      <section className="ulk-wrap" style={{ paddingTop: 36 }}>
        <Kicker>Par où commencer</Kicker>
        <div className="ulk-g2" style={{ marginTop: 14, '--g': '12px' }}>
          {[
            ['/ulk:bruce', "Point d'entrée — détecte l'état du projet et orchestre tout"],
            ['/ulk:godspeed', 'Diagnostic rapide : stack, état, prochaine action'],
            ['/ulk:shuri', 'Pipeline doc : spec → todo Kanban → sync'],
            ['/ulk:sargeras', 'Audit omniscient 10 axes avec score et verdict'],
            ['/ulk:2b3', 'Checkpoint fin de session : lint → docs → commit'],
            ['/ulk:killbill', 'Cost killer + killswitch réel'],
          ].map(([c, d]) => (
            <div key={c} style={{ display: 'flex', gap: 12, alignItems: 'baseline', padding: '12px 16px', border: '1px solid var(--ar-line)', borderRadius: 6, background: 'var(--ar-surface)' }}>
              <code style={{ fontFamily: 'ui-monospace, monospace', fontSize: 13, color: 'var(--ar-magenta-ink)', whiteSpace: 'nowrap' }}>{c}</code>
              <span style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 14, color: 'var(--ar-ink-2)' }}>{d}</span>
            </div>
          ))}
        </div>
      </section>
    </Page>
  );
}

/* ── SKILLS ── */
function Skills() {
  const { Page, Kicker } = window;
  const { Icon } = DSc;
  return (
    <Page active="install.html">
      <PageHead kicker="Écosystème" title="Skills" lede="ulk bundle des collections de skills communautaires, et en propose d'autres en opt-in. Chaque skill est attribuée à son auteur d'origine." />
      <section className="ulk-wrap" style={{ paddingTop: 32 }}>
        <Kicker>Bundlés par défaut</Kicker>
        <div className="ulk-g2" style={{ marginTop: 16, '--g': '14px' }}>
          {window.SKILLS.map((s) => (
            <div key={s.family} className="ulk-card" style={{ border: '1px solid var(--ar-line-strong)', borderRadius: 8, padding: '18px 20px', background: 'var(--ar-surface)' }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline' }}>
                <span style={{ fontFamily: 'var(--ar-font-display)', fontSize: 21, color: 'var(--ar-ink)' }}>{s.family}</span>
                <span style={{ fontFamily: 'var(--ar-font-numeral)', fontWeight: 500, fontSize: 18, color: 'var(--ar-magenta-ink)' }}>{String(s.count).padStart(2, '0')}</span>
              </div>
              <div style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 10, letterSpacing: '.04em', color: 'var(--ar-ink-3)', marginTop: 2 }}>{s.source}</div>
              <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6, marginTop: 12 }}>
                {s.items.map((it) => (
                  <span key={it} style={{ fontFamily: 'ui-monospace, monospace', fontSize: 10.5, padding: '3px 8px', borderRadius: 3, background: 'var(--ar-surface-2)', color: 'var(--ar-ink-3)' }}>{it}</span>
                ))}
              </div>
            </div>
          ))}
        </div>
      </section>
      <section className="ulk-wrap" style={{ paddingTop: 36 }}>
        <Kicker>Opt-in</Kicker>
        <div style={{ marginTop: 14, border: '1px solid var(--ar-line-strong)', borderRadius: 8, overflow: 'hidden' }}>
          {window.SKILLS_OPTIN.map(([f, d], i) => (
            <div key={f} className="ulk-kv" style={{ '--kv': '320px', padding: '12px 18px', borderTop: i ? '1px solid var(--ar-line)' : 'none', background: 'var(--ar-surface)' }}>
              <code style={{ fontFamily: 'ui-monospace, monospace', fontSize: 12.5, color: 'var(--ar-magenta-ink)' }}>{f}</code>
              <span style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 15, color: 'var(--ar-ink-2)' }}>{d}</span>
            </div>
          ))}
        </div>
      </section>
    </Page>
  );
}

/* ── MULTI-LLM ── */
function Ia() {
  const { Page, Code, Kicker } = window;
  return (
    <Page active="install.html">
      <PageHead kicker="Portabilité · v6" title="Multi-LLM" lede="ulk est portable vers trois CLI IA alternatives via ulk export. Les fichiers de contexte et sous-agents sont versionnés dans le repo." />
      <section className="ulk-wrap ulk-g2" style={{ paddingTop: 32, '--g': '14px' }}>
        {window.MULTI_LLM.map((m) => (
          <div key={m.file} className="ulk-card" style={{ border: '1px solid var(--ar-line-strong)', borderRadius: 8, padding: '18px 20px', background: 'var(--ar-surface)' }}>
            <code style={{ fontFamily: 'ui-monospace, monospace', fontSize: 14, color: 'var(--ar-magenta-ink)', fontWeight: 600 }}>{m.file}</code>
            <div style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 11, fontWeight: 600, letterSpacing: '.1em', textTransform: 'uppercase', color: 'var(--ar-aqua-ink)', margin: '8px 0 6px' }}>{m.platform}</div>
            <p style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 15, color: 'var(--ar-ink-2)', margin: 0, lineHeight: 1.5 }}>{m.body}</p>
          </div>
        ))}
      </section>
      <section className="ulk-wrap" style={{ paddingTop: 36 }}>
        <Kicker>Exporter</Kicker>
        <div style={{ marginTop: 14 }}>
          <Code label="bash">{`ulk export --target codex    # → AGENTS.md\nulk export --target gemini   # → GEMINI.md + .gemini/agents/\nulk export --target mistral  # → .vibe/agents/\nulk export --target all      # → tous les formats`}</Code>
        </div>
      </section>
    </Page>
  );
}

/* ── USE CASES ── */
function UseCases() {
  const { Page } = window;
  const center = { id: 'ulk', x: 50, y: 50, s: 'souverains', n: 'ulk', r: 'Le panthéon', big: true, cmd: '/ulk:bruce go', body: "98 agents, 9 sphères, une seule porte d'entrée : Bruce." };
  const nodes = window.USE_CASES.map((u, i) => ({
    id: 'uc' + i, x: [25, 75, 25, 75][i], y: [26, 26, 80, 80][i], s: u.icon, n: u.title, r: '', cmd: u.cmd, body: u.body,
  }));
  return (
    <Page active="pantheon.html">
      <PageHead kicker="En pratique" title="Cas d'usage" lede="Des scénarios réels, de bout en bout. Survolez un nœud pour révéler son office et sa commande." />
      <section className="ulk-wrap" style={{ paddingTop: 32 }}>
        <window.MysticGraph center={center} nodes={nodes} />
      </section>
    </Page>
  );
}

/* ── DOCS index ── */
function DocsIndex() {
  const { Page } = window;
  const { Icon } = DSc;
  return (
    <Page active="docs.html">
      <PageHead kicker="Documentation" title="Docs" lede="Tout pour installer, configurer et étendre ulk. Du premier agent à la création de vos propres arcanes." />
      <section className="ulk-wrap ulk-g3" style={{ paddingTop: 32, '--g': '16px' }}>
        {window.DOCS.map((d) => (
          <a key={d.slug} href={`doc.html?slug=${d.slug}`} className="ulk-card" style={{ textDecoration: 'none', border: '1px solid var(--ar-line-strong)', borderRadius: 8, background: 'var(--ar-surface)', padding: '22px 22px', display: 'block', boxShadow: 'var(--ar-shadow-soft)' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
              <Icon sphere={d.icon} size={24} />
              <span style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 10, color: 'var(--ar-ink-3)' }}>{d.read}</span>
            </div>
            <div style={{ fontFamily: 'var(--ar-font-display)', fontSize: 22, color: 'var(--ar-ink)', marginTop: 14 }}>{d.title}</div>
            <p style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 14, lineHeight: 1.55, color: 'var(--ar-ink-3)', margin: '8px 0 0' }}>{d.desc}</p>
          </a>
        ))}
      </section>
    </Page>
  );
}

/* ── DOC detail (?slug) ── */
function DocDetail() {
  const { Page } = window;
  const slug = new URLSearchParams(location.search).get('slug') || 'getting-started';
  const d = window.DOCS.find((x) => x.slug === slug) || window.DOCS[0];
  const body = slug === 'getting-started' ? window.DOC_GETTING_STARTED
    : `## ${d.title}\n${d.desc}\n\nCette page de documentation est synchronisée depuis \`docs/site-docs/${slug}.md\` dans le dépôt. Le contenu complet est disponible sur le dépôt GitHub.\n\n- Source : \`docs/site-docs/${slug}.md\`\n- Temps de lecture : ${d.read}`;
  return (
    <Page active="docs.html">
      <div className="ulk-wrap" style={{ paddingTop: 28 }}>
        <a href="docs.html" style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 11, fontWeight: 600, letterSpacing: '.1em', textTransform: 'uppercase', color: 'var(--ar-ink-3)', textDecoration: 'none' }}>← Docs</a>
      </div>
      <article className="ulk-wrap" style={{ paddingTop: 14, maxWidth: 820 }}>
        <h1 style={{ fontFamily: 'var(--ar-font-display)', fontSize: 'clamp(34px,8vw,48px)', color: 'var(--ar-ink)', margin: '8px 0 6px' }}>{d.title}</h1>
        <p style={{ fontFamily: 'var(--ar-font-serif)', fontStyle: 'italic', fontSize: 18, color: 'var(--ar-ink-3)', margin: '0 0 8px' }}>{d.desc}</p>
        <Markdown src={body} />
      </article>
    </Page>
  );
}

/* ── BLOG index ── */
function BlogIndex() {
  const { Page } = window;
  const { Icon, Badge } = DSc;
  const [feat, ...rest] = window.BLOG;
  return (
    <Page active="blog.html">
      <PageHead kicker="Le journal" title="Blog" lede="La série de présentation d'ulk : du concept aux agents majeurs, en passant par l'architecture et les cas d'usage." />
      <section className="ulk-wrap" style={{ paddingTop: 32 }}>
        <a href={`blog-post.html?slug=${feat.slug}`} className="ulk-card ulk-g2" style={{ textDecoration: 'none', '--g': '28px', border: '1px solid var(--ar-line-strong)', borderRadius: 10, overflow: 'hidden', background: 'var(--ar-surface)' }}>
          <div style={{ position: 'relative', minHeight: 280, background: 'var(--ar-ink)' }}>
            <img src={RAWP(feat.sphere)} alt="" className="ulk-engraving" style={{ position: 'absolute', inset: 0, width: '100%', height: '100%', objectFit: 'cover', objectPosition: 'center 18%' }} />
            <div style={{ position: 'absolute', inset: 0, background: 'linear-gradient(180deg, rgba(10,0,20,.3), rgba(10,0,20,.7))' }} />
            <span style={{ position: 'absolute', top: 16, left: 18, fontFamily: 'var(--ar-font-numeral)', fontWeight: 500, fontSize: 22, color: '#F4B8EE' }}>{feat.no}</span>
          </div>
          <div style={{ padding: '30px 28px', display: 'flex', flexDirection: 'column', justifyContent: 'center' }}>
            <div style={{ display: 'flex', gap: 8, marginBottom: 12 }}>{feat.tags.slice(0, 2).map((t) => <Badge key={t}>{t}</Badge>)}</div>
            <h2 style={{ fontFamily: 'var(--ar-font-display)', fontSize: 30, color: 'var(--ar-ink)', margin: 0, lineHeight: 1.1 }}>{feat.titre}</h2>
            <p style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 16, lineHeight: 1.6, color: 'var(--ar-ink-2)', margin: '12px 0 0' }}>{feat.excerpt}</p>
            <div style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 11, color: 'var(--ar-ink-3)', marginTop: 16 }}>{feat.auteur} · {feat.date} · {feat.duree}</div>
          </div>
        </a>
        <div className="ulk-g3" style={{ '--g': '16px', marginTop: 18 }}>
          {rest.map((b) => (
            <a key={b.slug} href={`blog-post.html?slug=${b.slug}`} className="ulk-card" style={{ textDecoration: 'none', border: '1px solid var(--ar-line)', borderRadius: 8, background: 'var(--ar-surface)', overflow: 'hidden', display: 'block' }}>
              <div style={{ position: 'relative', height: 150, background: 'var(--ar-ink)' }}>
                <img src={RAWP(b.sphere)} alt="" className="ulk-engraving" style={{ position: 'absolute', inset: 0, width: '100%', height: '100%', objectFit: 'cover', objectPosition: 'center 18%' }} />
                <div style={{ position: 'absolute', inset: 0, background: 'linear-gradient(180deg, rgba(10,0,20,.2), rgba(10,0,20,.72))' }} />
                <span style={{ position: 'absolute', top: 12, left: 14, fontFamily: 'var(--ar-font-numeral)', fontWeight: 500, fontSize: 20, color: '#F4B8EE', textShadow: '0 1px 6px rgba(0,0,0,.6)' }}>{b.no}</span>
                <span style={{ position: 'absolute', bottom: 12, right: 12 }}><Icon sphere={b.sphere} size={18} color="#5BE7FA" /></span>
              </div>
              <div style={{ padding: '18px 22px 20px' }}>
                <div style={{ fontFamily: 'var(--ar-font-display)', fontSize: 20, color: 'var(--ar-ink)', lineHeight: 1.15 }}>{b.titre}</div>
                <p style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 14, lineHeight: 1.5, color: 'var(--ar-ink-3)', margin: '8px 0 0' }}>{b.excerpt}</p>
                <div style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 10, color: 'var(--ar-ink-3)', marginTop: 12 }}>{b.date} · {b.duree}</div>
              </div>
            </a>
          ))}
        </div>
      </section>
    </Page>
  );
}

/* ── BLOG post (?slug) ── */
function BlogDetail() {
  const { Page } = window;
  const { Badge, Icon } = DSc;
  const slug = new URLSearchParams(location.search).get('slug') || 'intro-ulk';
  const idx = Math.max(0, window.BLOG.findIndex((x) => x.slug === slug));
  const b = window.BLOG[idx] || window.BLOG[0];
  const sphere = (window.SPHERES || []).find((s) => s.slug === b.sphere) || (window.SPHERES || [])[0] || {};
  const sphereName = (sphere.name || '').replace('Les ', '');
  const initials = (b.auteur || '?').replace(/[^a-zA-Z]/g, '').slice(0, 2).toUpperCase();
  const prev = window.BLOG[idx - 1];
  const next = window.BLOG[idx + 1];
  const related = window.BLOG.filter((x) => x.slug !== b.slug).slice(0, 3);
  const body = slug === 'intro-ulk' ? window.BLOG_INTRO_BODY
    : `## Résumé\n${b.excerpt}\n\nCet article fait partie de la série de présentation d'ulk. Le texte intégral est versionné dans \`docs/presentation/blog/${b.no}-${slug}.md\`.\n\n## Au programme\n- Le contexte et la motivation\n- Les concepts clés illustrés d'exemples\n- Les commandes exactes à reproduire`;

  const metaDot = <span style={{ color: 'var(--ar-line-strong)' }}>·</span>;

  return (
    <Page active="blog.html">
      {/* Fil d'ariane */}
      <div className="ulk-wrap" style={{ paddingTop: 22 }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8, fontFamily: 'var(--ar-font-serif)', fontSize: 11, fontWeight: 600, letterSpacing: '.08em', textTransform: 'uppercase', color: 'var(--ar-ink-3)' }}>
          <a href="blog.html" style={{ color: 'inherit', textDecoration: 'none' }}>Blog</a>
          <span style={{ color: 'var(--ar-line-strong)' }}>/</span>
          <span style={{ color: 'var(--ar-magenta-ink)' }}>{sphereName || 'Série'}</span>
        </div>
      </div>

      {/* HERO éditorial plein cadre */}
      <header className="ulk-wrap" style={{ paddingTop: 16 }}>
        <div style={{ position: 'relative', borderRadius: 12, overflow: 'hidden', border: '1px solid var(--ar-ink)', background: 'var(--ar-ink)', minHeight: 380, display: 'flex', alignItems: 'flex-end' }}>
          <img src={RAWP(b.sphere)} alt="" className="ulk-engraving" style={{ position: 'absolute', inset: 0, width: '100%', height: '100%', objectFit: 'cover', objectPosition: 'center 16%' }} />
          <div style={{ position: 'absolute', inset: 0, background: 'linear-gradient(180deg, rgba(10,0,20,.45) 0%, rgba(10,0,20,.2) 28%, rgba(10,0,20,.78) 72%, rgba(10,0,20,.96) 100%)' }} />
          <div style={{ position: 'absolute', inset: 10, border: '1px solid rgba(255,0,255,.26)', borderRadius: 8, pointerEvents: 'none' }} />
          {/* badge numéro d'épisode */}
          <div style={{ position: 'absolute', top: 22, left: 24, display: 'flex', alignItems: 'center', gap: 10 }}>
            <span style={{ fontFamily: 'var(--ar-font-numeral)', fontWeight: 500, fontSize: 26, color: '#F4B8EE', textShadow: '0 1px 8px rgba(0,0,0,.6)' }}>{b.no}</span>
            <span style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 10, fontWeight: 600, letterSpacing: '.18em', textTransform: 'uppercase', color: '#D6C8EE' }}>Série · Présentation d'ulk</span>
          </div>
          <div style={{ position: 'absolute', top: 22, right: 24 }}>
            <Icon sphere={sphere.icon || 'souverains'} size={26} color="#5BE7FA" />
          </div>

          <div style={{ position: 'relative', padding: 'clamp(24px,4vw,44px)', maxWidth: 800 }}>
            <div style={{ display: 'flex', gap: 8, marginBottom: 16, flexWrap: 'wrap' }}>{b.tags.map((t) => <Badge key={t}>{t}</Badge>)}</div>
            <h1 style={{ fontFamily: 'var(--ar-font-display)', fontSize: 'clamp(36px,5vw,60px)', color: '#F4ECFF', margin: 0, lineHeight: 1.04, textShadow: '0 2px 18px rgba(0,0,0,.5)' }}>{b.titre}</h1>
            <p style={{ fontFamily: 'var(--ar-font-serif)', fontStyle: 'italic', fontSize: 'clamp(17px,1.5vw,20px)', lineHeight: 1.5, color: '#D6C8EE', margin: '16px 0 0', maxWidth: '56ch', textShadow: '0 1px 8px rgba(0,0,0,.5)' }}>{b.excerpt}</p>
          </div>
        </div>

        {/* Bandeau byline */}
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 18, flexWrap: 'wrap', padding: '20px 2px 0' }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 13 }}>
            <span style={{ width: 42, height: 42, borderRadius: '50%', background: 'var(--ar-magenta-ink)', color: 'var(--ar-paper)', display: 'flex', alignItems: 'center', justifyContent: 'center', fontFamily: 'var(--ar-font-serif)', fontWeight: 700, fontSize: 15, boxShadow: '0 0 14px rgba(255,0,255,.3)' }}>{initials}</span>
            <div>
              <div style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 15, fontWeight: 600, color: 'var(--ar-ink)' }}>{b.auteur}</div>
              <div style={{ display: 'flex', alignItems: 'center', gap: 8, fontFamily: 'var(--ar-font-serif)', fontSize: 12, color: 'var(--ar-ink-3)', marginTop: 2 }}>
                <span>{b.date}</span>{metaDot}<span>{b.duree} de lecture</span>
              </div>
            </div>
          </div>
          <a href="https://github.com/izo/Ulk" style={{ display: 'inline-flex', alignItems: 'center', gap: 8, fontFamily: 'ui-monospace, monospace', fontSize: 11, fontWeight: 600, letterSpacing: '.1em', textTransform: 'uppercase', color: 'var(--ar-ink-2)', textDecoration: 'none', border: '1px solid var(--ar-line-strong)', borderRadius: 3, padding: '8px 14px' }}>Voir la source ▸</a>
        </div>
      </header>

      {/* CORPS */}
      <article className="ulk-wrap" style={{ paddingTop: 12, maxWidth: 760 }}>
        <div style={{ height: 1, background: 'var(--ar-line)', margin: '20px 0 4px' }} />
        <Markdown src={body} />
      </article>

      {/* Convoquer Bruce */}
      <section className="ulk-wrap" style={{ paddingTop: 36, maxWidth: 760 }}>
        <a href="agent.html?slug=bruce" style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 18, textDecoration: 'none', borderRadius: 10, border: '1px solid var(--ar-line-strong)', background: 'var(--ar-surface)', padding: '20px 24px', boxShadow: 'var(--ar-shadow-soft)' }}>
          <div>
            <div style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 10, fontWeight: 600, letterSpacing: '.16em', textTransform: 'uppercase', color: 'var(--ar-magenta-ink)' }}>Passer à la pratique</div>
            <div style={{ fontFamily: 'var(--ar-font-display)', fontSize: 24, color: 'var(--ar-ink)', marginTop: 4 }}>Convoquer Bruce et démarrer</div>
          </div>
          <span style={{ flexShrink: 0, fontFamily: 'ui-monospace, monospace', fontSize: 12, fontWeight: 600, letterSpacing: '.08em', color: 'var(--ar-ink)', border: '1px solid var(--ar-magenta-ink)', borderRadius: 3, padding: '11px 18px' }}>/ulk:bruce ▸</span>
        </a>
      </section>

      {/* Navigation prev / next */}
      <nav className="ulk-wrap ulk-g2" style={{ paddingTop: 28, '--g': '16px', maxWidth: 760 }}>
        {prev ? (
          <a href={`blog-post.html?slug=${prev.slug}`} style={{ textDecoration: 'none', border: '1px solid var(--ar-line)', borderRadius: 8, background: 'var(--ar-surface)', padding: '16px 20px', display: 'block' }}>
            <div style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 10, fontWeight: 600, letterSpacing: '.14em', textTransform: 'uppercase', color: 'var(--ar-ink-3)' }}>← Précédent</div>
            <div style={{ fontFamily: 'var(--ar-font-display)', fontSize: 17, color: 'var(--ar-ink)', marginTop: 6, lineHeight: 1.15 }}>{prev.titre}</div>
          </a>
        ) : <div />}
        {next ? (
          <a href={`blog-post.html?slug=${next.slug}`} style={{ textDecoration: 'none', border: '1px solid var(--ar-line)', borderRadius: 8, background: 'var(--ar-surface)', padding: '16px 20px', display: 'block', textAlign: 'right' }}>
            <div style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 10, fontWeight: 600, letterSpacing: '.14em', textTransform: 'uppercase', color: 'var(--ar-ink-3)' }}>Suivant →</div>
            <div style={{ fontFamily: 'var(--ar-font-display)', fontSize: 17, color: 'var(--ar-ink)', marginTop: 6, lineHeight: 1.15 }}>{next.titre}</div>
          </a>
        ) : <div />}
      </nav>

      {/* À lire ensuite */}
      <section className="ulk-wrap" style={{ paddingTop: 44, paddingBottom: 8 }}>
        <div style={{ fontFamily: 'var(--ar-font-ui)', fontSize: 10, fontWeight: 500, letterSpacing: '.28em', textTransform: 'uppercase', color: 'var(--ar-magenta-ink)' }}>À lire ensuite</div>
        <div className="ulk-g3" style={{ '--g': '16px', marginTop: 16 }}>
          {related.map((r) => (
            <a key={r.slug} href={`blog-post.html?slug=${r.slug}`} className="ulk-card" style={{ textDecoration: 'none', border: '1px solid var(--ar-line)', borderRadius: 8, background: 'var(--ar-surface)', overflow: 'hidden', display: 'block' }}>
              <div style={{ position: 'relative', height: 130, background: 'var(--ar-ink)' }}>
                <img src={RAWP(r.sphere)} alt="" className="ulk-engraving" style={{ position: 'absolute', inset: 0, width: '100%', height: '100%', objectFit: 'cover', objectPosition: 'center 18%' }} />
                <div style={{ position: 'absolute', inset: 0, background: 'linear-gradient(180deg, rgba(10,0,20,.2), rgba(10,0,20,.72))' }} />
                <span style={{ position: 'absolute', top: 12, left: 14, fontFamily: 'var(--ar-font-numeral)', fontWeight: 500, fontSize: 20, color: '#F4B8EE', textShadow: '0 1px 6px rgba(0,0,0,.6)' }}>{r.no}</span>
                <span style={{ position: 'absolute', bottom: 12, right: 12 }}><Icon sphere={(window.SPHERES.find((s) => s.slug === r.sphere) || {}).icon || 'souverains'} size={18} color="#5BE7FA" /></span>
              </div>
              <div style={{ padding: '18px 22px 20px' }}>
                <div style={{ fontFamily: 'var(--ar-font-display)', fontSize: 20, color: 'var(--ar-ink)', lineHeight: 1.15 }}>{r.titre}</div>
                <p style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 14, lineHeight: 1.5, color: 'var(--ar-ink-3)', margin: '8px 0 0' }}>{r.excerpt}</p>
                <div style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 10, color: 'var(--ar-ink-3)', marginTop: 12 }}>{r.date} · {r.duree}</div>
              </div>
            </a>
          ))}
        </div>
      </section>
    </Page>
  );
}

/* ── CRÉDITS ── */
function Credits() {
  const { Page, Kicker } = window;
  const C = window.CREDITS;
  const table = (title, rows) => (
    <section className="ulk-wrap" style={{ paddingTop: 28 }}>
      <Kicker>{title}</Kicker>
      <div style={{ marginTop: 14, border: '1px solid var(--ar-line-strong)', borderRadius: 8, overflow: 'hidden' }}>
        {rows.map((r, i) => (
          <div key={i} className="ulk-kv3" style={{ padding: '12px 18px', borderTop: i ? '1px solid var(--ar-line)' : 'none', background: 'var(--ar-surface)' }}>
            <span style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 14, fontWeight: 600, color: 'var(--ar-ink)' }}>{r[0]}</span>
            <span style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 13, color: 'var(--ar-aqua-ink)' }}>{r[1]}</span>
            <span style={{ fontFamily: 'var(--ar-font-serif)', fontSize: 14, color: 'var(--ar-ink-3)' }}>{r[2]}</span>
          </div>
        ))}
      </div>
    </section>
  );
  return (
    <Page active="index.html">
      <PageHead kicker="Reconnaissance" title="Crédits" lede="ulk se tient sur les épaules de géants : gravures du domaine public, fontes libres, et des dizaines de skills communautaires open source." />
      {table('Gravures', C.illustrations.map((x) => [x.sphere, x.source, x.note]))}
      {table('Fontes', C.fonts)}
      {table('Icônes', C.icons)}
      {table('Skills (extrait)', C.skills)}
    </Page>
  );
}

Object.assign(window, { Markdown, Install, Cli, Skills, Ia, UseCases, DocsIndex, DocDetail, BlogIndex, BlogDetail, Credits });
