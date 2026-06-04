#!/usr/bin/env bash
# infomaniak.sh — Wrapper CLI Infomaniak REST API
#
# Usage : ./framework/tools/infomaniak.sh <command> [options]
# Auth  : export INFOMANIAK_TOKEN="<personal-access-token>"
#         Générer sur https://manager.infomaniak.com → Compte → Développeurs → API
#
# Commandes :
#   whoami                          Infos compte courant
#   list-products                   Lister tous les produits liés au compte
#   hosting [--account-id ID]       Hébergements web mutualisés
#   vps [--account-id ID]           VPS listés sur le compte
#   api GET|POST|PUT|DELETE <path> [--data <json>]
#                                   Appel API générique (path relatif ex: /1/profile)
#   ai chat <prompt> [--model M]    Chat completion via AI Tools (OpenAI-compat)
#   ai models                       Lister les modèles AI disponibles
#
# Exemples :
#   ./framework/tools/infomaniak.sh whoami
#   ./framework/tools/infomaniak.sh list-products
#   ./framework/tools/infomaniak.sh api GET /1/profile
#   ./framework/tools/infomaniak.sh ai chat "Résume ce texte : ..."
#
# Références :
#   https://developer.infomaniak.com/docs/api
#   https://www.infomaniak.com/fr/hebergement/ai-tools

set -euo pipefail

BASE_URL="https://api.infomaniak.com" # nocheck
AI_BASE_URL="https://api.infomaniak.com/1/ai/openai" # nocheck
SCRIPT_NAME="$(basename "$0")"

# ─── Guards ───────────────────────────────────────────────────────────────────

if [ -z "${INFOMANIAK_TOKEN:-}" ]; then
  echo "❌ INFOMANIAK_TOKEN non défini" >&2
  echo "   export INFOMANIAK_TOKEN=\"<token>\"" >&2
  echo "   Générer sur https://manager.infomaniak.com → Compte → API" >&2 # nocheck
  exit 1
fi

if ! command -v jq >/dev/null 2>&1; then
  echo "❌ jq requis — brew install jq" >&2
  exit 1
fi

if ! command -v curl >/dev/null 2>&1; then
  echo "❌ curl requis" >&2
  exit 1
fi

# ─── REST helper ──────────────────────────────────────────────────────────────

_api() {
  local method="${1:-GET}"
  local path="${2:?path required}"
  local data="${3:-}"
  local url="${BASE_URL}${path}"

  local resp
  if [ -n "$data" ]; then
    resp=$(curl -sf -X "$method" "$url" \
      -H "Authorization: Bearer $INFOMANIAK_TOKEN" \
      -H "Content-Type: application/json" \
      --data "$data")
  else
    resp=$(curl -sf -X "$method" "$url" \
      -H "Authorization: Bearer $INFOMANIAK_TOKEN" \
      -H "Content-Type: application/json")
  fi

  if jq -e '.result == "error"' <<< "$resp" >/dev/null 2>&1; then
    jq -r '.error.description // .error // "API error"' <<< "$resp" >&2
    exit 1
  fi
  echo "$resp"
}

_ai_api() {
  local method="${1:-GET}"
  local path="${2:?path required}"
  local data="${3:-}"
  local url="${AI_BASE_URL}${path}"

  local resp
  if [ -n "$data" ]; then
    resp=$(curl -sf -X "$method" "$url" \
      -H "Authorization: Bearer $INFOMANIAK_TOKEN" \
      -H "Content-Type: application/json" \
      --data "$data")
  else
    resp=$(curl -sf -X "$method" "$url" \
      -H "Authorization: Bearer $INFOMANIAK_TOKEN" \
      -H "Content-Type: application/json")
  fi

  echo "$resp"
}

# ─── Commands ─────────────────────────────────────────────────────────────────

cmd_whoami() {
  _api GET /1/profile | jq -r '.data | "\(.firstname) \(.lastname) <\(.email)>\nCompte ID: \(.account_id // "N/A")"'
}

cmd_list_products() {
  local json=false
  while [[ $# -gt 0 ]]; do
    case "$1" in --json) json=true; shift ;; *) shift ;; esac
  done
  local resp
  resp=$(_api GET /1/product)
  if $json; then
    echo "$resp" | jq '.data'
  else
    echo "$resp" | jq -r '.data[] | [.service_name // .name, .status // "", .id // ""] | @tsv' 2>/dev/null \
      | column -t -s $'\t' || echo "$resp" | jq '.data'
  fi
}

cmd_hosting() {
  local account_id="" json=false
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --account-id) account_id="$2"; shift 2 ;;
      --json) json=true; shift ;;
      *) shift ;;
    esac
  done

  local path="/1/hosting"
  [ -n "$account_id" ] && path="${path}?account_id=${account_id}"

  local resp
  resp=$(_api GET "$path")
  if $json; then
    echo "$resp" | jq '.data'
  else
    echo "$resp" | jq -r '.data[] | [.hostname // .domain, .status // "", .id] | @tsv' 2>/dev/null \
      | column -t -s $'\t' || echo "$resp" | jq '.data'
  fi
}

cmd_vps() {
  local account_id="" json=false
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --account-id) account_id="$2"; shift 2 ;;
      --json) json=true; shift ;;
      *) shift ;;
    esac
  done

  local path="/1/vps"
  [ -n "$account_id" ] && path="${path}?account_id=${account_id}"

  local resp
  resp=$(_api GET "$path")
  if $json; then
    echo "$resp" | jq '.data'
  else
    echo "$resp" | jq -r '.data[] | [.name // .hostname, .status // "", .ip // "", .id] | @tsv' 2>/dev/null \
      | column -t -s $'\t' || echo "$resp" | jq '.data'
  fi
}

cmd_api() {
  local method="${1:-GET}"
  local path="${2:-}"
  local data=""
  shift 2 2>/dev/null || true
  while [[ $# -gt 0 ]]; do
    case "$1" in --data) data="$2"; shift 2 ;; *) shift ;; esac
  done
  [ -z "$path" ] && { echo "Usage: $SCRIPT_NAME api <GET|POST|PUT|DELETE> <path> [--data <json>]" >&2; exit 1; }
  _api "$method" "$path" "$data" | jq '.'
}

cmd_ai() {
  local subcmd="${1:-}"
  shift || true

  case "$subcmd" in
    models)
      _ai_api GET /v1/models | jq -r '.data[] | [.id, .owned_by // ""] | @tsv' | column -t -s $'\t'
      ;;
    chat)
      local prompt="${1:-}"
      local model="mixtral"
      shift || true
      while [[ $# -gt 0 ]]; do
        case "$1" in --model) model="$2"; shift 2 ;; *) shift ;; esac
      done
      [ -z "$prompt" ] && { echo "Usage: $SCRIPT_NAME ai chat <prompt> [--model <id>]" >&2; exit 1; }
      local data
      data=$(jq -cn --arg m "$model" --arg p "$prompt" '{
        model: $m,
        messages: [{role: "user", content: $p}]
      }')
      _ai_api POST /v1/chat/completions "$data" \
        | jq -r '.choices[0].message.content // .error.message // "Erreur inconnue"'
      ;;
    *)
      echo "Sous-commandes ai : models · chat <prompt> [--model M]" >&2
      exit 1
      ;;
  esac
}

# ─── Dispatch ─────────────────────────────────────────────────────────────────

CMD="${1:-}"
shift || true

case "$CMD" in
  whoami)         cmd_whoami "$@" ;;
  list-products)  cmd_list_products "$@" ;;
  hosting)        cmd_hosting "$@" ;;
  vps)            cmd_vps "$@" ;;
  api)            cmd_api "$@" ;;
  ai)             cmd_ai "$@" ;;
  ""|--help|-h)
    cat >&2 <<HELP
Usage: $SCRIPT_NAME <command> [options]

Auth: export INFOMANIAK_TOKEN="<token>"

Commands:
  whoami                          Infos compte
  list-products [--json]          Liste tous les produits
  hosting [--account-id ID]       Hébergements web mutualisés
  vps [--account-id ID]           VPS du compte
  api <METHOD> <path> [--data {}] Appel REST générique
  ai models                       Modèles AI disponibles
  ai chat <prompt> [--model M]    Chat completion (défaut: mixtral)

Exemples:
  $SCRIPT_NAME whoami
  $SCRIPT_NAME list-products --json
  $SCRIPT_NAME api GET /1/profile
  $SCRIPT_NAME ai chat "Traduis en anglais : Bonjour"
HELP
    exit 1
    ;;
  *)
    echo "❌ Commande inconnue : $CMD" >&2
    echo "   Lancer '$SCRIPT_NAME --help' pour la liste des commandes" >&2
    exit 1
    ;;
esac
