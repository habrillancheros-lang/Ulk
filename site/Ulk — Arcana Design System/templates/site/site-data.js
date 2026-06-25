/* ulk · Arcana — données partagées du site (template).
   Enregistre window.ULK_DATA. Chargé en <helmet> par chaque DC du template.
   Source : ui_kits/site/data.jsx (registry + sphere-mapping + brief Arcana). */
(function () {
  const RAW = (img) => `../../assets/illustrations/raw/${img}.${img === 'gardiens' ? 'png' : 'jpg'}`;
  const SEAL = '../../assets/logo/ulk-seal.png';
  const pad = (n) => String(n).padStart(2, '0');

  const SPHERES = [
    { no: '01', slug: 'souverains', name: 'Les Souverains', subtitle: 'Orchestration',
      blurb: "Les dieux majeurs qui convoquent et dirigent le panthéon. Toute campagne commence par un Souverain.",
      agents: [
        { n: 25, name: 'Bruce', model: 'opus', desc: "Orchestrateur principal. Il convoque, dirige, délègue. Le panthéon commence ici." },
        { n: 18, name: 'Blackemperor', model: 'opus', desc: "Stratège de l'ombre. Décompose les campagnes longues en manœuvres." },
        { n: 74, name: 'Thor', model: 'opus', desc: "La foudre du build. Frappe fort, frappe vite, ne rate jamais sa cible." },
        { n: 75, name: 'Loki', model: 'opus', desc: "L'esprit retors. Explore les pistes que les autres n'osent pas." },
        { n: 47, name: 'Lovecraft', model: 'opus', desc: "Gardien de la mémoire indicible. Capture le contexte au fil des sessions." },
        { n: 35, name: 'Project-Decomposer', model: 'sonnet', desc: "Découpe l'épopée en tâches mortelles, atomiques, ordonnançables." },
      ] },
    { no: '02', slug: 'oracles', name: 'Les Oracles', subtitle: 'Stratégie & conseil',
      blurb: "Ceux qui lisent l'avenir du produit. On les consulte avant d'agir, jamais après.",
      agents: [
        { n: 61, name: 'Obiwan', model: 'opus', desc: "Le mentor produit. Pose les bonnes questions avant les bonnes réponses." },
        { n: 50, name: 'Tony', model: 'opus', desc: "Architecte visionnaire. Voit le système entier avant la première ligne." },
        { n: 46, name: 'Rodin', model: 'sonnet', desc: "Sculpte la forme du produit. Retire la matière jusqu'à l'essentiel." },
        { n: 64, name: 'Benjamin', model: 'opus', desc: "L'avocat du diable. Cherche la faille dans chaque certitude." },
        { n: 40, name: 'Astride', model: 'sonnet', desc: "Cartographe des risques. Trace la route et marque les écueils." },
      ] },
    { no: '03', slug: 'forgerons', name: 'Les Forgerons', subtitle: 'Build & création',
      blurb: "Les dieux du feu et du métal. Ils battent le code jusqu'à ce qu'il prenne forme.",
      agents: [
        { n: 27, name: 'Steve', model: 'opus', desc: "Maître iOS/macOS. Forge un starter SwiftUI compilable à partir de l'API." },
        { n: 48, name: 'Fluke', model: 'opus', desc: "Maître Android/Flutter. Kotlin, Compose, et l'offline sync en prime." },
        { n: 49, name: 'Happy', model: 'opus', desc: "Architecte d'API. Audite le web, conçoit le REST/GraphQL complet." },
        { n: 58, name: 'Stark', model: 'opus', desc: "Designer en chef. Le goût fait métal, le système fait acier." },
        { n: 31, name: 'Ranma', model: 'sonnet', desc: "Caméléon du front. Change de framework comme d'armure." },
        { n: 1, name: 'Brique', model: 'sonnet', desc: "Figma → shadcn/ui. Bat le fer du code composant par composant." },
        { n: 71, name: 'Georges', model: 'sonnet', desc: "Réalisateur de vidéos IA — tutoriels, démos, showcases." },
      ] },
    { no: '04', slug: 'juges', name: 'Les Juges', subtitle: 'Audit & sécurité',
      blurb: "Le tribunal du panthéon. Rien ne leur échappe — code, sécurité, accessibilité, goût.",
      agents: [
        { n: 45, name: 'Sargeras', model: 'opus', desc: "10 axes d'audit. Auto-détecte le stack. Rien ne lui échappe." },
        { n: 52, name: 'Ed209', model: 'opus', desc: "Sentinelle implacable. Bloque ce qui ne passe pas le seuil." },
        { n: 66, name: 'Harper', model: 'opus', desc: "Revue adversariale. N relecteurs en compétition, carotte et bâton." },
        { n: 60, name: 'Agathe', model: 'opus', desc: "Gardienne du design system. Décalée et intelligente." },
        { n: 62, name: 'Frodo', model: 'opus', desc: "Audit générationnel. Porte le fardeau de la dette jusqu'au bout." },
        { n: 67, name: 'Minitel', model: 'sonnet', desc: "UX writer. Microcopy, voice & tone, write/audit/voice/localize." },
        { n: 2, name: 'Frontend-Qa', model: 'sonnet', desc: "QA du front. Chaque état, chaque breakpoint, chaque focus." },
        { n: 8, name: 'Perf-Auditor', model: 'sonnet', desc: "Chasse les millisecondes. Budget de perf tenu au cordeau." },
      ] },
    { no: '05', slug: 'scribes', name: 'Les Scribes', subtitle: 'Documentation',
      blurb: "Les gardiens du verbe. Ils transcrivent le code en savoir transmissible.",
      agents: [
        { n: 1, name: 'Shuri', model: 'sonnet', desc: "Pipeline doc : spec → todo Kanban → sync. La doc qui se tient à jour." },
        { n: 16, name: 'Strange', model: 'sonnet', desc: "Reverse doc. Du code aux docs, et du résultat au prompt probable." },
        { n: 9, name: 'Friday', model: 'sonnet', desc: "L'assistante toujours prête. Répond, résume, référence." },
        { n: 17, name: 'Agamotto', model: 'opus', desc: "L'œil du temps. Garde la cohérence documentaire à travers les versions." },
        { n: 36, name: 'Marketing-Maestro', model: 'sonnet', desc: "Le verbe qui vend. Du changelog à la landing page." },
      ] },
    { no: '06', slug: 'gardiens', name: 'Les Gardiens', subtitle: 'Contexte & hygiène',
      blurb: "Les sentinelles silencieuses. Ils veillent sur le contexte, l'hygiène, la session.",
      agents: [
        { n: 34, name: 'Gandalf', model: 'haiku', desc: "Surveille le contexte. Tu ne passeras pas les 80 %." },
        { n: 0, name: 'Godspeed', model: 'haiku', desc: "Diagnostic éclair : stack, état, prochaine action suggérée." },
        { n: 57, name: 'Xavier', model: 'sonnet', desc: "Vérifie le contexte au démarrage. Carte mentale, zéro token." },
        { n: 11, name: 'Robocop', model: 'opus', desc: "La loi faite agent. Applique les règles sans négociation." },
        { n: 65, name: 'Verify', model: 'sonnet', desc: "Conformité spec ↔ code. Câblé dans 2b3, bruce, task-runner." },
        { n: 38, name: 'Sensei', model: 'sonnet', desc: "Le maître patient. Enseigne la voie plutôt que la solution." },
      ] },
    { no: '07', slug: 'messagers', name: 'Les Messagers', subtitle: 'Sync & déploiement',
      blurb: "Les coureurs entre les mondes. Ils portent le code d'une rive à l'autre.",
      agents: [
        { n: 21, name: 'Bifrost', model: 'sonnet', desc: "Le pont arc-en-ciel. Relie le local au distant sans rupture." },
        { n: 24, name: 'Brigitte', model: 'sonnet', desc: "Synchronise les branches. La paix entre les forks." },
        { n: 53, name: 'Routine', model: 'sonnet', desc: "Les rituels automatisés. Ce qui doit tourner, tourne." },
        { n: 63, name: 'Jean-Claude', model: 'sonnet', desc: "Support virtuel des issues. Met à jour Claude Code, gère les tickets." },
      ] },
    { no: '08', slug: 'intendants', name: 'Les Intendants', subtitle: 'Infrastructure VPS',
      blurb: "Les régisseurs du domaine. Ils tiennent l'infrastructure d'une main de fer.",
      agents: [
        { n: 0, name: 'Orchestrateur-Vps', model: 'sonnet', desc: "Le régisseur en chef. Coordonne les seize offices de l'infra." },
        { n: 2, name: 'Securite-Vps', model: 'sonnet', desc: "Durcit, ferme, surveille les portes." },
        { n: 4, name: 'Docker-Vps', model: 'sonnet', desc: "Maître des conteneurs. Images, volumes, réseaux." },
        { n: 5, name: 'Deploiement-Vps', model: 'sonnet', desc: "Met en production sans trembler." },
        { n: 7, name: 'Monitoring-Vps', model: 'sonnet', desc: "L'œil ouvert. Métriques, alertes, dashboards." },
        { n: 8, name: 'Backups-Vps', model: 'sonnet', desc: "Garde les copies. Restaure ce qui est perdu." },
      ] },
    { no: '09', slug: 'economes', name: 'Les Économes', subtitle: 'Coûts & trésor',
      blurb: "Les gardiens du trésor. Chaque token compté, chaque dépense pesée.",
      agents: [
        { n: 26, name: 'Picsou', model: 'sonnet', desc: "Compte chaque pièce. Le coffre ne fuit jamais." },
        { n: 56, name: 'Killbill', model: 'opus', desc: "Cost killer + killswitch. Coupe la dépense avant qu'elle s'emballe." },
        { n: 51, name: 'Cutkiller', model: 'sonnet', desc: "Taille dans le superflu. Le budget reste au cordeau." },
      ] },
  ];

  const slugify = (name) => name.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/(^-|-$)/g, '');

  const ALL_AGENTS = [];
  SPHERES.forEach((s) => s.agents.forEach((a) => ALL_AGENTS.push({
    ...a, sphere: s.slug, sphereNo: s.no, sphereName: s.name.replace('Les ', ''),
    subtitle: s.subtitle, slug: slugify(a.name), num: pad(a.n),
  })));

  const QUICKSTART = [
    { step: '01', title: 'Installer', code: 'brew install izo/tap/ulk\nulk install' },
    { step: '02', title: 'Convoquer', code: 'claude\n> /ulk:bruce go' },
    { step: '03', title: 'Laisser œuvrer', code: '# 98 agents · 9 sphères\n# prêts dans ~/.claude/' },
  ];

  const PIPELINE = [
    { n: '01', title: 'Convoquer', agent: 'Souverains', icon: 'souverains', body: "Bruce diagnostique, décompose, délègue. La campagne commence." },
    { n: '02', title: 'Conseiller', agent: 'Oracles', icon: 'oracles', body: "Les Oracles lisent l'avenir du produit avant la première ligne." },
    { n: '03', title: 'Forger', agent: 'Forgerons', icon: 'forgerons', body: "Le code prend forme. iOS, Android, API, front — battus au feu." },
    { n: '04', title: 'Juger', agent: 'Juges', icon: 'juges', body: "Dix axes d'audit. Rien ne franchit le seuil sans verdict." },
    { n: '05', title: 'Garder', agent: 'Gardiens', icon: 'gardiens', body: "Contexte, hygiène, déploiement. Les sentinelles veillent." },
  ];

  // Génère les compléments d'une fiche d'agent (office, citation, outils, etc.)
  const TOOLS = ['Read', 'Write', 'Edit', 'Bash', 'Grep', 'Glob', 'WebFetch', 'Task'];
  const EFFORT = { opus: 'Élevé', sonnet: 'Moyen', haiku: 'Léger' };
  function agentExtra(a) {
    const s = SPHERES.find((x) => x.slug === a.sphere);
    const sib = s.agents.filter((x) => x.name !== a.name).slice(0, 3).map((x) => slugify(x.name));
    const tcount = a.model === 'opus' ? 6 : a.model === 'sonnet' ? 4 : 3;
    return {
      quote: a.desc.split('. ')[0] + '.',
      office: a.desc + ' ' + s.blurb,
      effort: EFFORT[a.model], phase: s.subtitle,
      durability: a.model === 'opus' ? 'Session longue' : a.model === 'haiku' ? 'Éclair' : 'Standard',
      type: 'Arcane · ' + s.name.replace('Les ', ''),
      tools: TOOLS.slice(0, tcount),
      invocation: `/ulk:${a.slug} · go`,
      handoffs: sib,
    };
  }

  window.ULK_DATA = { SPHERES, ALL_AGENTS, QUICKSTART, PIPELINE, RAW, SEAL, pad, slugify, agentExtra };
})();
