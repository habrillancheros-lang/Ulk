#!/bin/bash
# ulk — Verify installation (wrapper)
# Usage: ./diagnostic-skills.sh
exec "$(dirname "$0")/install.sh" --verify "$@"
