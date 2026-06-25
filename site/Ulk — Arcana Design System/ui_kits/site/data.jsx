/* ulk · Arcana — données du panthéon (UI kit).
   Source : framework/agents/registry + sphere-mapping.ts + brief Arcana.
   Modèle : opus / haiku selon le brief, sonnet par défaut. */

const toRoman = (n) => {
  const map = [[1000,'M'],[900,'CM'],[500,'D'],[400,'CD'],[100,'C'],[90,'XC'],
    [50,'L'],[40,'XL'],[10,'X'],[9,'IX'],[5,'V'],[4,'IV'],[1,'I']];
  let r = ''; for (const [v, s] of map) { while (n >= v) { r += s; n -= v; } } return r;
};

const SPHERES = [
  {
    no: '01', slug: 'souverains', name: 'Les Souverains', subtitle: 'Orchestration',
    img: 'souverains', icon: 'rotate-360',
    blurb: "Les dieux majeurs qui convoquent et dirigent le panthéon. Toute campagne commence par un Souverain.",
    agents: [
      { n: 25, name: 'Bruce', model: 'opus', desc: "Orchestrateur principal. Il convoque, dirige, délègue. Le panthéon commence ici." },
      { n: 18, name: 'Blackemperor', model: 'opus', desc: "Stratège de l'ombre. Décompose les campagnes longues en manœuvres." },
      { n: 74, name: 'Thor', model: 'opus', desc: "La foudre du build. Frappe fort, frappe vite, ne rate jamais sa cible." },
      { n: 75, name: 'Loki', model: 'opus', desc: "L'esprit retors. Explore les pistes que les autres n'osent pas." },
      { n: 47, name: 'Lovecraft', model: 'opus', desc: "Gardien de la mémoire indicible. Capture le contexte au fil des sessions." },
      { n: 35, name: 'Project-Decomposer', model: 'sonnet', desc: "Découpe l'épopée en tâches mortelles, atomiques, ordonnançables." },
    ],
  },
  {
    no: '02', slug: 'oracles', name: 'Les Oracles', subtitle: 'Stratégie & conseil',
    img: 'oracles', icon: 'idea',
    blurb: "Ceux qui lisent l'avenir du produit. On les consulte avant d'agir, jamais après.",
    agents: [
      { n: 61, name: 'Obiwan', model: 'opus', desc: "Le mentor produit. Pose les bonnes questions avant les bonnes réponses." },
      { n: 50, name: 'Tony', model: 'opus', desc: "Architecte visionnaire. Voit le système entier avant la première ligne." },
      { n: 46, name: 'Rodin', model: 'sonnet', desc: "Sculpte la forme du produit. Retire la matière jusqu'à l'essentiel." },
      { n: 64, name: 'Benjamin', model: 'opus', desc: "L'avocat du diable. Cherche la faille dans chaque certitude." },
      { n: 40, name: 'Astride', model: 'sonnet', desc: "Cartographe des risques. Trace la route et marque les écueils." },
    ],
  },
  {
    no: '03', slug: 'forgerons', name: 'Les Forgerons', subtitle: 'Build & création',
    img: 'forgerons', icon: 'tool-kit',
    blurb: "Les dieux du feu et du métal. Ils battent le code jusqu'à ce qu'il prenne forme.",
    agents: [
      { n: 27, name: 'Steve', model: 'opus', desc: "Maître iOS/macOS. Forge un starter SwiftUI compilable à partir de l'API." },
      { n: 48, name: 'Fluke', model: 'opus', desc: "Maître Android/Flutter. Kotlin, Compose, et l'offline sync en prime." },
      { n: 49, name: 'Happy', model: 'opus', desc: "Architecte d'API. Audite le web, conçoit le REST/GraphQL complet." },
      { n: 58, name: 'Stark', model: 'opus', desc: "Designer en chef. Le goût fait métal, le système fait acier." },
      { n: 31, name: 'Ranma', model: 'sonnet', desc: "Caméléon du front. Change de framework comme d'armure." },
      { n: 1, name: 'Brique', model: 'sonnet', desc: "Figma → shadcn/ui. Bat le fer du code composant par composant." },
      { n: 71, name: 'Georges', model: 'sonnet', desc: "Réalisateur de vidéos IA — tutoriels, démos, showcases." },
      { n: 5, name: 'Svg-Analyzer', model: 'sonnet', desc: "Lit le vecteur, en extrait la structure et l'intention." },
      { n: 6, name: 'Pencil-Generator', model: 'sonnet', desc: "Trace les croquis d'interface avant la fonte du code." },
    ],
  },
  {
    no: '04', slug: 'juges', name: 'Les Juges', subtitle: 'Audit & sécurité',
    img: 'juges', icon: 'scales',
    blurb: "Le tribunal du panthéon. Rien ne leur échappe — code, sécurité, accessibilité, goût.",
    agents: [
      { n: 45, name: 'Sargeras', model: 'opus', desc: "10 axes d'audit. Auto-détecte le stack. Rien ne lui échappe." },
      { n: 52, name: 'Ed209', model: 'opus', desc: "Sentinelle implacable. Bloque ce qui ne passe pas le seuil." },
      { n: 66, name: 'Harper', model: 'opus', desc: "Revue adversariale. N relecteurs en compétition, carotte et bâton." },
      { n: 73, name: 'Harvey', model: 'opus', desc: "L'avocat qui gagne. Plaide la cause du code défendable." },
      { n: 60, name: 'Agathe', model: 'opus', desc: "Gardienne du design system. Décalée et intelligente." },
      { n: 62, name: 'Frodo', model: 'opus', desc: "Audit générationnel. Porte le fardeau de la dette jusqu'au bout." },
      { n: 5, name: 'Vision', model: 'sonnet', desc: "L'œil qui voit tout. Diff visuel pixel par pixel." },
      { n: 67, name: 'Minitel', model: 'sonnet', desc: "UX writer. Microcopy, voice & tone, write/audit/voice/localize." },
      { n: 41, name: 'Amiral', model: 'sonnet', desc: "Commande la flotte des audits. Coordonne les escadres." },
      { n: 59, name: 'Alex', model: 'sonnet', desc: "Musitech. Audite ce qui sonne autant que ce qui compile." },
      { n: 42, name: 'Claude-Md-Optimizer', model: 'sonnet', desc: "Affûte les CLAUDE.md. Moins de tokens, plus de signal." },
      { n: 72, name: 'Hardcode', model: 'sonnet', desc: "Traque les valeurs en dur. Aucune constante magique ne survit." },
      { n: 69, name: 'Feedback-Loop', model: 'sonnet', desc: "Méta-analyse des échecs inter-sessions. Apprend des cicatrices." },
      { n: 70, name: 'Skills-Radar', model: 'sonnet', desc: "Veille hebdomadaire des community skills. Le radar ne dort jamais." },
      { n: 2, name: 'Frontend-Qa', model: 'sonnet', desc: "QA du front. Chaque état, chaque breakpoint, chaque focus." },
      { n: 3, name: 'Visual-Auditor', model: 'sonnet', desc: "Auditeur visuel. Espacement, alignement, rythme typographique." },
      { n: 4, name: 'Backoffice-Auditor', model: 'sonnet', desc: "Inspecte l'envers du décor. Tables, formulaires, droits." },
      { n: 7, name: 'Shadcn-Migrator', model: 'sonnet', desc: "Migre vers shadcn/ui sans casser une ombre." },
      { n: 6, name: 'A11y-Auditor', model: 'sonnet', desc: "Accessibilité RAWeb/RAAM. Personne n'est laissé à la porte." },
      { n: 8, name: 'Perf-Auditor', model: 'sonnet', desc: "Chasse les millisecondes. Budget de perf tenu au cordeau." },
      { n: 32, name: 'Seo-Auditor', model: 'sonnet', desc: "Audit SEO + GEO universel. Visible des humains et des machines." },
    ],
  },
  {
    no: '05', slug: 'scribes', name: 'Les Scribes', subtitle: 'Documentation',
    img: 'scribes', icon: 'book',
    blurb: "Les gardiens du verbe. Ils transcrivent le code en savoir transmissible.",
    agents: [
      { n: 1, name: 'Shuri', model: 'sonnet', desc: "Pipeline doc : spec → todo Kanban → sync. La doc qui se tient à jour." },
      { n: 16, name: 'Strange', model: 'sonnet', desc: "Reverse doc. Du code aux docs, et du résultat au prompt probable." },
      { n: 9, name: 'Friday', model: 'sonnet', desc: "L'assistante toujours prête. Répond, résume, référence." },
      { n: 17, name: 'Agamotto', model: 'opus', desc: "L'œil du temps. Garde la cohérence documentaire à travers les versions." },
      { n: 39, name: 'Obsidian-Vault', model: 'sonnet', desc: "Tisse le savoir en graphe. Chaque note relie les autres." },
      { n: 36, name: 'Marketing-Maestro', model: 'sonnet', desc: "Le verbe qui vend. Du changelog à la landing page." },
      { n: 68, name: 'Doc-Reset', model: 'sonnet', desc: "Audit + réparation documentaire. Mode --fix pour repartir propre." },
    ],
  },
  {
    no: '06', slug: 'gardiens', name: 'Les Gardiens', subtitle: 'Contexte & hygiène',
    img: 'gardiens', icon: 'security',
    blurb: "Les sentinelles silencieuses. Ils veillent sur le contexte, l'hygiène, la session.",
    agents: [
      { n: 34, name: 'Gandalf', model: 'haiku', desc: "Surveille le contexte. Tu ne passeras pas les 80 %." },
      { n: 0, name: 'Godspeed', model: 'haiku', desc: "Diagnostic éclair : stack, état, prochaine action suggérée." },
      { n: 57, name: 'Xavier', model: 'sonnet', desc: "Vérifie le contexte au démarrage. Carte mentale, zéro token." },
      { n: 8, name: '2b3', model: 'sonnet', desc: "Checkpoint de fin de session : lint → docs → commit." },
      { n: 11, name: 'Robocop', model: 'opus', desc: "La loi faite agent. Applique les règles sans négociation." },
      { n: 65, name: 'Verify', model: 'sonnet', desc: "Conformité spec ↔ code. Câblé dans 2b3, bruce, task-runner." },
      { n: 54, name: 'Ci-Guard', model: 'sonnet', desc: "Garde la CI. Aucun rouge ne franchit la porte." },
      { n: 55, name: 'Context-Audit', model: 'sonnet', desc: "Health score 0-100 : MCP, CLAUDE.md, skills, settings." },
      { n: 43, name: 'Tools-Checker', model: 'haiku', desc: "Inventaire des outils. Ce qui manque, ce qui dort." },
      { n: 63, name: 'Code-Graph', model: 'sonnet', desc: "Graphe de revue. Audits monorepo 8× plus rapides." },
      { n: 4, name: 'Task-Runner', model: 'sonnet', desc: "Exécute la file des tâches. Une après l'autre, sans faillir." },
      { n: 38, name: 'Sensei', model: 'sonnet', desc: "Le maître patient. Enseigne la voie plutôt que la solution." },
    ],
  },
  {
    no: '07', slug: 'messagers', name: 'Les Messagers', subtitle: 'Sync & déploiement',
    img: 'messagers', icon: 'send-alt',
    blurb: "Les coureurs entre les mondes. Ils portent le code d'une rive à l'autre.",
    agents: [
      { n: 21, name: 'Bifrost', model: 'sonnet', desc: "Le pont arc-en-ciel. Relie le local au distant sans rupture." },
      { n: 24, name: 'Brigitte', model: 'sonnet', desc: "Synchronise les branches. La paix entre les forks." },
      { n: 53, name: 'Routine', model: 'sonnet', desc: "Les rituels automatisés. Ce qui doit tourner, tourne." },
      { n: 63, name: 'Jean-Claude', model: 'sonnet', desc: "Support virtuel des issues. Met à jour Claude Code, gère les tickets." },
    ],
  },
  {
    no: '08', slug: 'intendants', name: 'Les Intendants', subtitle: 'Infrastructure VPS',
    img: 'intendants', icon: 'bare-metal-server',
    blurb: "Les régisseurs du domaine. Ils tiennent l'infrastructure d'une main de fer.",
    agents: [
      { n: 0, name: 'Orchestrateur-Vps', model: 'sonnet', desc: "Le régisseur en chef. Coordonne les seize offices de l'infra." },
      { n: 1, name: 'Audit-Vps', model: 'sonnet', desc: "Inspecte le serveur de fond en comble." },
      { n: 2, name: 'Securite-Vps', model: 'sonnet', desc: "Durcit, ferme, surveille les portes." },
      { n: 3, name: 'Reseau-Vps', model: 'sonnet', desc: "Trace les flux. DNS, pare-feu, routes." },
      { n: 4, name: 'Docker-Vps', model: 'sonnet', desc: "Maître des conteneurs. Images, volumes, réseaux." },
      { n: 5, name: 'Deploiement-Vps', model: 'sonnet', desc: "Met en production sans trembler." },
      { n: 6, name: 'Cicd-Vps', model: 'sonnet', desc: "La chaîne d'intégration, du commit au déploiement." },
      { n: 7, name: 'Monitoring-Vps', model: 'sonnet', desc: "L'œil ouvert. Métriques, alertes, dashboards." },
      { n: 8, name: 'Backups-Vps', model: 'sonnet', desc: "Garde les copies. Restaure ce qui est perdu." },
      { n: 9, name: 'Couts-Ressources-Vps', model: 'sonnet', desc: "Compte la dépense. CPU, RAM, disque, facture." },
      { n: 10, name: 'Incidents-Vps', model: 'sonnet', desc: "Gère la crise. Détecte, contient, post-mortem." },
      { n: 11, name: 'Migration-Vps', model: 'sonnet', desc: "Déplace sans casser. D'un hôte à l'autre." },
      { n: 12, name: 'Documentation-Vps', model: 'sonnet', desc: "Consigne l'infra. Runbooks et schémas." },
      { n: 13, name: 'Compliance-Vps', model: 'sonnet', desc: "Tient les normes. RGPD, journaux, conformité." },
      { n: 14, name: 'Cleanup-Vps', model: 'sonnet', desc: "Balaie les orphelins. Disque propre, esprit clair." },
      { n: 15, name: 'Environnements-Vps', model: 'sonnet', desc: "Sépare dev, staging, prod. Chacun son monde." },
      { n: 16, name: 'Installateur-Vps', model: 'sonnet', desc: "Prépare la terre. Provisionne le serveur nu." },
    ],
  },
  {
    no: '09', slug: 'economes', name: 'Les Économes', subtitle: 'Coûts & trésor',
    img: 'economes', icon: 'piggy-bank',
    blurb: "Les gardiens du trésor. Chaque token compté, chaque dépense pesée.",
    agents: [
      { n: 26, name: 'Picsou', model: 'sonnet', desc: "Compte chaque pièce. Le coffre ne fuit jamais." },
      { n: 56, name: 'Killbill', model: 'opus', desc: "Cost killer + killswitch. Coupe la dépense avant qu'elle s'emballe." },
      { n: 51, name: 'Cutkiller', model: 'sonnet', desc: "Taille dans le superflu. Le budget reste au cordeau." },
    ],
  },
];

const MODEL_LABEL = { opus: 'Opus', sonnet: 'Sonnet', haiku: 'Haiku' };
const SPHERE_LABEL = (s) => `${s.name.replace('Les ', '')} · ${s.subtitle}`;

Object.assign(window, { SPHERES, toRoman, MODEL_LABEL, SPHERE_LABEL });
