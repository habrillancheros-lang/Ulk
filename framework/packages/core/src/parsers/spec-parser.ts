// ============================================================================
// @ulk/core — Spec Parser
// Parses docs/spec.md files with YAML frontmatter + markdown sections
// ============================================================================

import type {
  SpecFile,
  SpecFileFrontmatter,
  SpecSection,
} from '../types/index.js';

// --- Frontmatter ---

function parseFrontmatter(content: string): {
  frontmatter: SpecFileFrontmatter;
  body: string;
} {
  const match = content.match(/^---\r?\n([\s\S]*?)\r?\n---\r?\n([\s\S]*)$/);
  if (!match) {
    return { frontmatter: {}, body: content };
  }

  const raw = match[1];
  const body = match[2];
  const frontmatter: SpecFileFrontmatter = {};

  let currentKey = '';
  let inArray = false;
  const arrayValues: string[] = [];

  for (const line of raw.split('\n')) {
    // Array continuation
    if (inArray && line.match(/^\s+-\s+/)) {
      arrayValues.push(line.replace(/^\s+-\s+/, '').trim().replace(/^["']|["']$/g, ''));
      continue;
    }

    // Flush previous array
    if (inArray && currentKey) {
      frontmatter[currentKey] = [...arrayValues] as unknown as string[];
      inArray = false;
      arrayValues.length = 0;
    }

    const colonIdx = line.indexOf(':');
    if (colonIdx === -1) continue;

    const key = line.slice(0, colonIdx).trim();
    const value = line.slice(colonIdx + 1).trim();

    if (!key) continue;
    currentKey = key;

    if (value === '' || value === '|') {
      // Start of array or multiline — next lines may be "  - item"
      inArray = true;
      arrayValues.length = 0;
      continue;
    }

    // Check if next lines are array items (handled on next iteration)
    frontmatter[key] = value.replace(/^["']|["']$/g, '');
  }

  // Flush trailing array
  if (inArray && currentKey) {
    frontmatter[currentKey] = [...arrayValues] as unknown as string[];
  }

  // Handle tags array specifically — re-parse if tags key exists but wasn't caught
  if (!frontmatter.tags) {
    const tagsMatch = raw.match(/tags:\s*\n((?:\s+-\s+.+\n?)+)/);
    if (tagsMatch) {
      frontmatter.tags = tagsMatch[1]
        .split('\n')
        .map((l) => l.replace(/^\s+-\s+/, '').trim().replace(/^["']|["']$/g, ''))
        .filter(Boolean);
    }
  }

  return { frontmatter, body };
}

// --- Section ID generation ---

function toSectionId(title: string): string {
  return title
    .toLowerCase()
    .replace(/[^\w\s-]/g, '')
    .replace(/\s+/g, '-')
    .replace(/^-+|-+$/g, '');
}

// --- Heading detection ---

interface HeadingLine {
  level: number;
  title: string;
  lineIndex: number;
}

function detectHeadings(lines: string[]): HeadingLine[] {
  const headings: HeadingLine[] = [];
  for (let i = 0; i < lines.length; i++) {
    const match = lines[i].match(/^(#{1,6})\s+(.+)$/);
    if (match) {
      headings.push({
        level: match[1].length,
        title: match[2].trim(),
        lineIndex: i,
      });
    }
  }
  return headings;
}

// --- Build section tree ---

function buildSectionTree(
  headings: HeadingLine[],
  lines: string[],
): SpecSection[] {
  if (headings.length === 0) return [];

  const sections: SpecSection[] = [];
  const stack: { section: SpecSection; level: number }[] = [];

  for (let i = 0; i < headings.length; i++) {
    const heading = headings[i];
    const nextLineIndex =
      i + 1 < headings.length ? headings[i + 1].lineIndex : lines.length;

    const contentLines = lines.slice(heading.lineIndex + 1, nextLineIndex);
    const content = contentLines.join('\n').trim();

    const section: SpecSection = {
      id: toSectionId(heading.title),
      title: heading.title,
      level: heading.level,
      content,
      children: [],
    };

    // Find parent: walk up the stack until we find a heading with a smaller level
    while (stack.length > 0 && stack[stack.length - 1].level >= heading.level) {
      stack.pop();
    }

    if (stack.length === 0) {
      sections.push(section);
    } else {
      stack[stack.length - 1].section.children.push(section);
    }

    stack.push({ section, level: heading.level });
  }

  return sections;
}

// --- Main parser ---

/**
 * Parse a spec.md file with YAML frontmatter and hierarchical markdown sections.
 *
 * Returns a structured SpecFile with frontmatter, document title, and
 * a nested tree of sections based on heading levels.
 */
export function parseSpecFile(
  content: string,
  filePath: string = 'docs/spec.md',
): SpecFile {
  const { frontmatter, body } = parseFrontmatter(content);
  const lines = body.split('\n');
  const headings = detectHeadings(lines);

  // Extract document title (first # heading)
  let title = frontmatter.title ?? '';
  const h1 = headings.find((h) => h.level === 1);
  if (h1) {
    title = h1.title;
  }

  // Build section tree from ## and deeper headings (skip the # title)
  const subHeadings = headings.filter((h) => h.level >= 2);
  const sections = buildSectionTree(subHeadings, lines);

  return {
    path: filePath,
    frontmatter,
    title,
    sections,
  };
}

/**
 * Find a section by its ID (searches recursively).
 */
export function findSectionById(
  sections: SpecSection[],
  id: string,
): SpecSection | undefined {
  for (const section of sections) {
    if (section.id === id) return section;
    const found = findSectionById(section.children, id);
    if (found) return found;
  }
  return undefined;
}

/**
 * Get all sections flattened (depth-first).
 */
export function flattenSections(sections: SpecSection[]): SpecSection[] {
  const result: SpecSection[] = [];
  for (const section of sections) {
    result.push(section);
    result.push(...flattenSections(section.children));
  }
  return result;
}
