---
title: "Spike: Headroom — couche d'optimisation de contexte LLM"
type: spike
status: todo
assigned: ""
created: 2026-07-04
links:
  - https://github.com/izo/Ulk/issues/279
---

## Contexte
Headroom (https://headroom-docs.vercel.app/docs) est une couche d'optimisation de contexte pour apps LLM : compression (87% tokens), cache, mémoire persistante, failure learning, multi-agent.

## À évaluer pour Ulk
- Compression des transcripts / tool outputs agents
- Optimisation KV cache
- Persistent memory (SQLite + HNSW)
- Failure learning (auto-écriture CLAUDE.md)
- Multi-agent context sharing

## Source
Veille Camille Roux — Mathieu, 04/07/2026

## Issue GitHub
#279 — https://github.com/izo/Ulk/issues/279
