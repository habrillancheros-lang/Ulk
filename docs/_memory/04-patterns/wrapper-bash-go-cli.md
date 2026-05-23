---
title: Wrapper Bash → Go CLI (pattern minimal)
category: pattern
entry_type: Pattern
confidence_initial: 70
confidence: 70
date: 2026-05-04
captured_date: 2026-05-23
project: ulk
captured_from: MEMORY.md
status: active
tags: [cli-go, bash, migration]
---

Pattern de wrapper Bash minimal pour une CLI Go locale (7 lignes) :

```bash
#!/usr/bin/env bash
set -euo pipefail
DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
if [ ! -x "$DIR/bin/ulk" ]; then
  (cd "$DIR/framework/cli" && go build -o "$DIR/bin/ulk" .)
fi
exec "$DIR/bin/ulk" "$@"
```

Avantages : construit localement si absent, n'exige pas `ulk` dans le PATH système, idempotent.
