# Spike : Apple Frameworks — Opportunité d'intégration ulk

**Date** : 2026-04-26  
**Tâches** : APPLE-001 (Vision) · APPLE-002 (FoundationModels)  
**Contexte** : Évaluation pré-Wails (ULK-177→180) + Steve (27) mobile agent

---

## APPLE-001 — Apple Vision framework

**Verdict : MAYBE — déférer à Phase 2 Wails**

### Ce que Vision fait

Framework on-device de computer vision (iOS 11+, macOS 10.13+, meilleures perf OCR sur macOS 13+) :

- OCR (`VNRecognizeTextRequest`) — texte imprimé et manuscrit
- Détection de barcodes/QR — multiples symbologies dans une même image
- Détection de visages, landmarks, rectangles
- Détection d'objets, estimation de pose, scan de documents
- Zéro API externe — tout on-device, aucune fuite de données

### Cas d'usage ulk identifiés

1. **OCR screenshots Figma** — Steve (27) analyse des exports Figma (annotations, labels de composants) pour la génération de code sans passer par l'API Figma
2. **Scan a11y dans le dashboard Wails** — analyse screenshots de l'app pour détecter des problèmes de contraste ou layout
3. **Détection QR dans les assets** — scan documentaires (peu prioritaire)

### Intégration depuis Go

Faisable mais non-idiomatique. Requiert CGo + wrapper Objective-C exposé en C :

```
Go → CGo → C interface → Objective-C → Vision framework
```

Exemples réels existent (OCR CLI macOS, `lens-daemon`), mais `objc_msgSend` variadique nécessite de l'assembleur.  
**Effort Go : M (jours)**

**Alternative recommandée** : wrapper Swift natif côté frontend Wails — ~100 LOC, naturel, aucun overhead CGo.

### Décision

- Ne pas intégrer dans le CLI Go maintenant
- **Intégrer lors du spike Wails ULK-177** : noter dans la spec que le layer Swift peut appeler Vision directement pour l'analyse visuelle dans l'app macOS

---

## APPLE-002 — Apple FoundationModels framework

**Verdict : MAYBE (déjà partiellement couvert) — opportunité réelle dans l'app Wails**

### Ce que FoundationModels fait

Framework Swift natif (iOS 26+, macOS 26+ Tahoe, Apple Silicon uniquement) exposant le modèle on-device 3B paramètres d'Apple Intelligence :

- Génération de texte, classification, résumé
- Guided generation (structured output)
- Tool calling, streaming
- Zéro token, zéro API key, zéro coût cloud

### Relation avec apfel

**`apfel` = CLI wrapper direct de FoundationModels.**  
`brew install Arthur-Ficial/tap/apfel` installe un exécutable qui expose le modèle FoundationModels comme outil UNIX et serveur HTTP compatible OpenAI.

ulk utilise **déjà** FoundationModels — via apfel — dans 10 agents :
`godspeed (00)`, `2b3 (08)`, `vision (05)`, `robocop (11)`, `shuri (01)`, `friday (09)`, `strange (16)`, `lovecraft (47)`, `sargeras (45)`, `ed209 (52)`

Cas d'usage couverts : génération de commit messages, scan TODO/secrets, classification de fichiers, résumés courts.

### Limites actuelles

| Contrainte | Impact |
|-----------|--------|
| Contexte max ~4K tokens | Exclut les audits de fichiers longs — ollama gemma3:1b (128K) reste indispensable |
| macOS 26 + Apple Intelligence activé | Pas universel (certains M4 iPad non éligibles) |
| Accès depuis Go | Impossible directement — uniquement Swift, Obj-C, ou subprocess CLI |

### Opportunité Wails (ULK-177)

L'app macOS (Swift frontend) peut appeler FoundationModels **nativement**, sans subprocess :

```swift
import FoundationModels

let session = LanguageModelSession()
let result = try await session.respond(to: "résume ce diff en une ligne")
```

Avantage vs apfel subprocess : latence réduite (~200ms vs ~800ms), pas de fork, pas de dépendance installable.

### Décision

- **CLI Go** : garder `apfel` subprocess, c'est le bon niveau d'abstraction
- **Ne pas** tenter CGo ou serveur Swift embarqué — ingénierie inutile
- **App Wails (ULK-177)** : spec doit noter que le layer Swift appelle FoundationModels directement pour les micro-tâches in-app (résumé d'état, suggestion de module)

---

## Résumé décisions

| Framework | Verdict | Action |
|-----------|---------|--------|
| Apple Vision | MAYBE | Intégrer en Phase 2 Wails (ULK-178+) via wrapper Swift ~100 LOC |
| FoundationModels | MAYBE | CLI Go : rien à changer (apfel OK) ; App Wails : appel Swift natif à noter dans spec ULK-177 |

### Notes pour ULK-177 (Spike Wails)

Lors du scaffold Wails, prévoir dans la spec :
- Layer Swift avec import `Vision` (optionnel, for image analysis features)
- Layer Swift avec import `FoundationModels` (optionnel, for on-device AI micro-tasks)
- Ces imports sont conditionnels — l'app doit démarrer sans eux si macOS < 26

**Sources** : developer.apple.com/documentation/vision · developer.apple.com/documentation/FoundationModels · WWDC25 sessions 286 & 301 · github.com/Arthur-Ficial/apfel
