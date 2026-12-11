#!/usr/bin/env bash
# The local check. It runs every check of the repository and prints one
# verdict on its last line. Run it in the repository root:
#
#   bash scripts/precommit.sh
#
# go test runs each example of examples/ and compares its output with its
# expected.txt.

set -uo pipefail
cd "$(dirname "$0")/.."

failed=()

step() {
  local name=$1
  shift
  echo "== $name"
  if ! "$@"; then
    failed+=("$name")
  fi
}

gofmt_clean() {
  local files
  files=$(gofmt -l cmd internal examples highlight)
  if [ -n "$files" ]; then
    echo "gofmt would change:"
    echo "$files"
    return 1
  fi
}

# go.mod sits next to node_modules, which can hold Go files, so the packages
# are named and never ./...
step gofmt gofmt_clean
step "go vet" go vet ./cmd/... ./internal/... ./examples/...
step "go test" go test ./cmd/... ./internal/... ./examples/...
# highlight/ is a module of its own, so that the module of the examples
# requires only ivy (D11).
step "go vet highlight" go -C highlight vet ./...
step "go test highlight" go -C highlight test ./...
# The tests of src/lib/ and astro check read the files that
# scripts/prepare.mjs makes, so it runs first, as in a clean checkout.
step prepare node scripts/prepare.mjs
step "node test" node --test "src/lib/*.test.mjs"
step prettier pnpm exec prettier --check .
step "astro check" pnpm exec astro check
step build pnpm --silent run build
step "third-party loads" node scripts/check-dist.mjs

echo
if [ ${#failed[@]} -eq 0 ]; then
  echo "PASS"
else
  echo "FAIL: ${failed[*]}"
  exit 1
fi
