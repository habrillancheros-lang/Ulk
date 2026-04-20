---
title: CI rouge chronique = signal mort
category: lesson
severity: high
tags: [ci, quality, github-actions]
project: ulk
date: 2026-04-20
captured_from: MEMORY.md
status: active
---

# CI rouge chronique = signal mort

Un CI rouge en permanence ne coûte presque rien financièrement (minutes dans le quota inclus) mais masque toutes les vraies régressions. L'impact réel est qualitatif : le signal est inexploitable. Traiter un CI cassé comme une urgence P0, même si ça "tourne" en prod.
