#!/usr/bin/env bash
# Re-sync filters and ported engine tests from a local snip checkout, then test.
# Usage: ./sync-filters.sh [path-to-snip]   (default: ../snip)
set -euo pipefail
SNIP="${1:-../snip}"
# NOTE: registry.go has a local patch (sorted Inject.Defaults iteration for
# deterministic argv). After syncing, re-apply by hand or keep this script updated.

cp "$SNIP"/filters/*.yaml filters/
cp "$SNIP"/tests/fixtures/*.txt tests/fixtures/

for f in types actions parser registry; do
  cp "$SNIP/internal/filter/$f.go" "internal/filter/$f.go"
done
for t in actions_test actions_integration_test parser_test registry_test types_test; do
  cp "$SNIP/internal/filter/$t.go" "internal/filter/$t.go"
done
cp "$SNIP"/internal/utils/{utils,regex,utils_test,regex_test}.go internal/utils/

# Rewrite the upstream import path to this module.
grep -rl "github.com/edouard-claude/snip/internal/" internal/ \
  | xargs sed -i '' 's#github.com/edouard-claude/snip/internal/#github.com/jrimmer/snip-go/internal/#g' 2>/dev/null \
  || grep -rl "github.com/edouard-claude/snip/internal/" internal/ \
  | xargs sed -i 's#github.com/edouard-claude/snip/internal/#github.com/jrimmer/snip-go/internal/#g'

echo "Synced filters: $(ls filters/*.yaml | wc -l | tr -d ' ')"
go test ./...
