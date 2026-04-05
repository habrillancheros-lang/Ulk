#!/usr/bin/env node
import { runCreate } from './create.js';
import { runValidate } from './validate.js';
import { runNextId } from './next-id.js';

const [, , command, ...args] = process.argv;

const HELP = `
ulk-sdk — CLI SDK for ulk agent authoring

COMMANDS
  create <name> [flags]   Scaffold a new agent
    --model opus|sonnet   Model (default: sonnet)
    --tools "..."         Comma-separated tools (default: Read, Glob, Grep, Bash, Write)
    --description "..."   Short description
    --repo <path>         ulk repo root (default: cwd)

  validate <path> [...]   Lint agent files (file or directory)

  next-id [repo-path]     Print next available agent ID

  help                    Show this help

EXAMPLES
  ulk-sdk create my-auditor --model opus --repo ~/ulk
  ulk-sdk validate agents/
  ulk-sdk validate agents/47-my-auditor.md
  ulk-sdk next-id
`;

switch (command) {
  case 'create':
    runCreate(args);
    break;
  case 'validate':
    runValidate(args);
    break;
  case 'next-id':
    runNextId(args);
    break;
  case 'help':
  case '--help':
  case '-h':
  case undefined:
    console.log(HELP);
    break;
  default:
    console.error(`Unknown command: ${command}`);
    console.log(HELP);
    process.exit(1);
}
