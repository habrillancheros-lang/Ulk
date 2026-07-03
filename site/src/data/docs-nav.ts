import { getCollection, type CollectionEntry } from 'astro:content';

// Ordre d'affichage des sections dans la sidebar (les autres suivent, alpha).
export const SECTION_ORDER = ['Guide', 'Référence', 'Concepts'];

export type DocEntry = CollectionEntry<'docs'>;

/** Entrées `docs` publiées, triées par `order` (frontmatter). */
export async function getPublishedDocs(): Promise<DocEntry[]> {
  return (await getCollection('docs'))
    .filter(e => e.data.published && !e.data.draft)
    .sort((a, b) => a.data.order - b.data.order);
}

/** Regroupe des entrées déjà triées par `section`, en préservant l'ordre intra-section. */
export function groupBySection(entries: DocEntry[]): Map<string, DocEntry[]> {
  const grouped = new Map<string, DocEntry[]>();
  for (const e of entries) {
    const s = e.data.section;
    if (!grouped.has(s)) grouped.set(s, []);
    grouped.get(s)!.push(e);
  }
  return grouped;
}

/** Clés de section triées selon SECTION_ORDER (inconnues → fin, alpha). */
export function sortSections(sectionKeys: string[]): string[] {
  return [...sectionKeys].sort((a, b) => {
    const ia = SECTION_ORDER.indexOf(a);
    const ib = SECTION_ORDER.indexOf(b);
    if (ia === -1 && ib === -1) return a.localeCompare(b);
    if (ia === -1) return 1;
    if (ib === -1) return -1;
    return ia - ib;
  });
}
