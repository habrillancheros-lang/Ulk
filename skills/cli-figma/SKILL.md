---
name: ulk-figma
description: "Export assets and read Figma file metadata using the figma CLI (silships). Use for file export, styles, and components. Does NOT fully replace the Figma MCP — keep MCP for design token extraction and get_design_context."
---

# Figma CLI (silships)

## Prerequisite
Verify: `command -v figma`
If absent: `npm i -g @silships/figma-cli`
Requires `FIGMA_ACCESS_TOKEN` environment variable.

## File Operations
```bash
figma file get <file-key>                              # Get file metadata
figma file export <file-key> --node-id <id> --format png  # Export node as PNG
figma file export <file-key> --node-id <id> --format svg  # Export node as SVG
figma file styles <file-key>                           # List styles
figma file components <file-key>                       # List components
```

## Limitations
This CLI does NOT replace the Figma MCP for:
- `get_design_context` — complex design token extraction
- Deep node tree traversal with computed styles
- Design system rule generation

Use the CLI for asset export and metadata reading.
Keep the Figma MCP configured for design token workflows.

## When to use what
| Task | Tool |
|------|------|
| Export PNG/SVG assets | `figma` CLI |
| List styles/components | `figma` CLI |
| Extract design tokens | Figma MCP |
| Read design context | Figma MCP |
