# ckpt 2026-06-08

## git
- agents.go +120L (--dead, --since, parseSinceDuration, buildSeenSet, print*)
- agents_test.go +60L (TestParseSinceDuration ×10, TestBuildSeenSet_MemoryDirs)
- agents.go registry pkg: NamesSet() map[string]bool
- CARD agent-usage-stats: todo→done, critères ✓
- agents-authoring.md: section archivage (3 signaux, procédure git mv)
- .ulk-reports/agents-snapshot-20260608.json: baseline 98 agents

## tests
go test ./cmd/ 20 pass ✓

## backlog delta
CONSOLIDATION-1 done · CONSOLIDATION-2 done · 6×MA cancelled

## commit 39ff534 — 20 files, +532/-34

## next
CONSOLIDATION-3 token-benchmark-harness
