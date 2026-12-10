#!/usr/bin/env bash
set -euo pipefail

cd -- "$(dirname -- "${BASH_SOURCE[0]}")"

go vet ./...
go test -race -timeout=15s ./...

hotel_ids=$(go run ./search)
sorted_ids=$(printf '%s\n' "$hotel_ids" | LC_ALL=C sort -n)
average=$(go run ./average)
ownership=$(go run ./ownership)
actual=$(printf '%s\n' '[search]' "$sorted_ids" '[average]' "$average" '[ownership]' "$ownership")

printf '%s\n' "$actual" | diff -u expected.txt -
printf '%s\n' "$actual"
