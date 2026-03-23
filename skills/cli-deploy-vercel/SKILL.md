---
name: ulk-deploy-vercel
description: "Deploy to Vercel using the Vercel CLI. Use when deploying, checking deployments, managing env vars, or viewing logs on Vercel. Replaces the Vercel MCP."
---

# Vercel Deployment via CLI

## Prerequisite
Verify Vercel CLI is available: `command -v vercel`
If absent, inform the user: `npm i -g vercel && vercel login`

## Commands

### Deploy
```bash
vercel deploy              # Preview deployment
vercel deploy --prod       # Production deployment
```

### Environment
```bash
vercel env pull .env.local # Pull env vars locally
vercel env add SECRET_KEY  # Add a new env var
vercel env ls              # List env vars
```

### Logs & Status
```bash
vercel ls                  # List recent deployments
vercel logs <url> --follow # Stream logs
vercel inspect <url>       # Deployment details
```

### Domains
```bash
vercel domains ls          # List domains
vercel domains add <domain> # Add domain
```

## Composition
```bash
# Deploy and get URL in one line
DEPLOY_URL=$(vercel deploy --prod 2>&1 | grep "https://")
echo "Deployed: $DEPLOY_URL"

# Check latest deployment status
vercel ls --json | jq '.[0] | {url, state, createdAt}'
```
