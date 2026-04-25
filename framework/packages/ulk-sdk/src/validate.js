import { readFileSync, readdirSync, statSync } from 'node:fs';
import { resolve, basename } from 'node:path';
import { parseFrontmatter } from './lib/frontmatter.js';

const REQUIRED_FIELDS = ['name', 'type', 'description', 'tools', 'model', 'invocation'];
const VALID_MODELS = ['opus', 'sonnet', 'haiku'];
const VALID_TYPES = ['custom-command'];

/**
 * Validate a single agent file. Returns array of issue strings (empty = valid).
 */
export function validateFile(filePath) {
  let content;
  try {
    content = readFileSync(filePath, 'utf8');
  } catch {
    return [`Cannot read file: ${filePath}`];
  }

  const { data } = parseFrontmatter(content);
  const issues = [];

  // Check required fields
  for (const field of REQUIRED_FIELDS) {
    if (!data[field]) issues.push(`Missing required field: ${field}`);
  }

  // Check type
  if (data.type && !VALID_TYPES.includes(data.type)) {
    issues.push(`Invalid type "${data.type}" — expected: ${VALID_TYPES.join(', ')}`);
  }

  // Check model
  if (data.model && !VALID_MODELS.includes(data.model)) {
    issues.push(`Invalid model "${data.model}" — expected: ${VALID_MODELS.join(', ')}`);
  }

  // Check filename convention NN-name.md
  const file = basename(filePath);
  if (!/^\d{2,}-\S+\.md$/.test(file)) {
    issues.push(`Filename "${file}" doesn't follow NN-name.md convention`);
  }

  return issues;
}

/**
 * Collect .md files from paths (files or directories).
 */
function collectFiles(paths) {
  const files = [];
  for (const p of paths) {
    let stat;
    try { stat = statSync(p); } catch { continue; }
    if (stat.isDirectory()) {
      for (const entry of readdirSync(p)) {
        if (/^\d{2,}-\S+\.md$/.test(entry)) files.push(resolve(p, entry));
      }
    } else {
      files.push(resolve(p));
    }
  }
  return files;
}

export function runValidate(args) {
  if (args.length === 0) {
    console.error('Usage: ulk-sdk validate <file-or-dir> [...]');
    process.exit(1);
  }

  const files = collectFiles(args.map((a) => resolve(a)));
  if (files.length === 0) {
    console.log('No .md files found.');
    return;
  }

  let errorCount = 0;
  let warnCount = 0;

  for (const file of files) {
    const issues = validateFile(file);
    const label = basename(file);
    if (issues.length === 0) {
      console.log(`  ✅ ${label}`);
    } else {
      console.log(`  ❌ ${label}`);
      for (const issue of issues) {
        console.log(`     • ${issue}`);
        errorCount++;
      }
    }
  }

  console.log(`\n${files.length} file(s) checked — ${errorCount} error(s), ${warnCount} warning(s)`);
  if (errorCount > 0) process.exit(1);
}
