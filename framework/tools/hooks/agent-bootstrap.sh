#!/bin/sh
# agent-bootstrap.sh — ulk agent auto-discovery forcing-function (SessionStart).
# Importé de l'auto-injection `using-superpowers` (obra/superpowers, MIT), adapté ulk.
# Injecte une mini-carte BORNÉE (pivots seulement) + la règle de vérification + Red Flags.
# 0 Claude tokens (pur shell — la sortie stdout devient additionalContext).
# OPT-IN strict (--with-agent-bootstrap). Léger par design : renvoie au registry pour le reste.

# Ne rien injecter hors d'un repo (évite d'alourdir les sessions non-projet).
[ -d .git ] || exit 0

cat <<'EOF'
🧭 ULK — avant de répondre, considère l'agent pertinent (même 1 % de chance qu'il s'applique).
   Pivots : bruce (orchestrateur) · godspeed (diag) · shuri (docs) · task-runner (build)
            · robocop (fix) · 2b3 (checkpoint) · tony (archi) · sargeras/ed209 (audit)
   Catalogue complet : framework/agents/registry.md — ne pas l'inliner ici.

   Red Flags (rationalisations qui sautent l'agent) :
   · « c'est juste une question » → un agent peut quand même cadrer la réponse
   · « j'explore d'abord, je verrai après » → godspeed/strange existent pour ça
   · « je connais déjà la réponse » → vérifier qu'un agent ne fait pas mieux/plus sûr
EOF
exit 0
