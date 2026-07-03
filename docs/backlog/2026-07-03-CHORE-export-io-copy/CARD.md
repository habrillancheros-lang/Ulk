---
title: exportCopyFile — remplacer la boucle Read/Write manuelle par io.Copy
type: chore
status: done
assigned: Mathieu Drouet
created: 2026-07-03
edited: 2026-07-03
description: Simplifier exportCopyFile (framework/cli/cmd/export.go) en déléguant la copie à io.Copy, ce qui supprime entièrement le point de fragilité EOF
---

# exportCopyFile — remplacer la boucle Read/Write manuelle par io.Copy

## Contexte

Le fix #222 (commit `515c53bc`) a corrigé la fragilité de la comparaison
d'EOF dans `exportCopyFile` en passant de `rerr.Error() == "EOF"` à
`errors.Is(rerr, io.EOF)`. C'est le correctif ciblé et suffisant pour l'issue.

En revanche, la boucle sous-jacente (`framework/cli/cmd/export.go`, ~lignes
320-335) réimplémente manuellement `io.Copy` :

```go
buf := make([]byte, 32*1024)
for {
    n, rerr := in.Read(buf)
    if n > 0 {
        if _, werr := out.Write(buf[:n]); werr != nil {
            return werr
        }
    }
    if rerr != nil {
        if errors.Is(rerr, io.EOF) {
            break
        }
        return rerr
    }
}
return nil
```

`io.Copy(out, in)` fait exactement cela, mais **absorbe l'EOF en interne** et
ne le remonte jamais comme erreur — le point de fragilité EOF disparaît alors
complètement, plutôt que d'être seulement rendu robuste.

## Proposition

Remplacer la boucle (buffer + Read/Write + gestion EOF) par :

```go
if _, err := io.Copy(out, in); err != nil {
    return err
}
return nil
```

~13 lignes → 2. Comportement identique (copie streamée, mêmes erreurs
de lecture/écriture propagées), sans buffer manuel ni sentinelle EOF à gérer.

## Point de vigilance

- Après le refactor, vérifier que l'import `errors` (ajouté par #222) est
  toujours utilisé ailleurs dans `export.go` ; sinon le retirer (sinon
  `go build` échoue sur import inutilisé). `io` reste requis (io.Copy).
- Conserver la garde anti-self-copy (issue #187, lignes ~300-306) et le
  `os.MkdirAll` du répertoire de destination — hors périmètre de ce chore.

## Critères d'acceptation

- [x] Boucle Read/Write remplacée par `io.Copy` dans `exportCopyFile`
- [x] Import `errors` retiré (devenu orphelin après le refactor)
- [x] `go build ./...` ✅ · `go vet ./cmd/` ✅ · `go test ./cmd/` ✅ (189 tests)
- [x] Garde anti-self-copy (#187) préservée et toujours testée (`TestExportCopyFile_SelfCopyPreservesContent` PASS)

## Priorité

P3 (souhaitable) — nettoyage sans urgence. Le comportement actuel est correct
et testé depuis #222 ; c'est une simplification de lisibilité, pas un bugfix.
