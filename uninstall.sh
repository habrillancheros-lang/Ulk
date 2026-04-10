#!/bin/bash
# ulk — Uninstall (wrapper)
# Usage: ./uninstall.sh [--dry-run]
exec "$(dirname "$0")/install.sh" --uninstall "$@"
