#!/usr/bin/env bash
# Require real signed-list inclusion, receipt binding and two-pair finality.
# Absence of an old error log does not test omission: VALID/false is legitimate.
set -euo pipefail
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
ENCLAVE="${1:-eth2030-il-satisfaction}"
ARGS=("$ENCLAVE" --timeout "${HEGOTA_IL_TIMEOUT:-600}")
if [[ -n "${HEGOTA_E_FIXTURE_TOOL:-}" ]]; then
  ARGS+=(--fixture-tool "$HEGOTA_E_FIXTURE_TOOL")
fi
echo "Requires the pinned two-pair Heze profile and public prefunded fixture chain."
echo "Scope: positive signed-IL inclusion/finality; use the complete campaign for negative controls."
exec python3 "$SCRIPT_DIR/../verify-heze-focil.py" "${ARGS[@]}"
