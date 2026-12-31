#!/usr/bin/env bash
# Teste chaque module. Runs the tests of every module.
set -u
cd "$(dirname "$0")" || exit 1
failed=0
for dir in p[0-9][0-9][0-9]-*/ en/p[0-9][0-9][0-9]-*/; do
  (cd "$dir" && go vet ./... && go test ./...) || { echo "KO $dir"; failed=1; }
done
exit $failed
