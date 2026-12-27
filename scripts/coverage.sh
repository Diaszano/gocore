#!/usr/bin/env bash
# Usage: coverage.sh [--badge]
# Fails below COVERAGE_MIN percent; --badge also writes the total into the README.md badge.
set -euo pipefail

min="${COVERAGE_MIN:-80}"

go test -race -count=1 -coverpkg=./... -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
report="$(go tool cover -func=coverage.out)"
echo "$report"
total="$(awk '/^total:/ { sub(/%/, "", $NF); print $NF }' <<<"$report")"

if ! awk -v total="$total" -v min="$min" 'BEGIN { exit !(total + 0 >= min + 0) }'; then
  echo "ERROR: coverage ${total}% is below the minimum of ${min}%" >&2
  exit 1
fi

if [[ "${1:-}" == "--badge" ]]; then
  sed -i.bak "s|badge/coverage-[0-9.]*%25-|badge/coverage-${total}%25-|" README.md
  rm README.md.bak
  # sed succeeds without a match, which would publish a stale badge
  grep -qF "badge/coverage-${total}%25-" README.md
fi
