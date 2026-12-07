#!/bin/sh
# Usage: scripts/coverage.sh <go version>
# Writes coverage.out at the repository root: one Go cover profile of every real
# test path, for SonarQube.
#   1. the tests of the root module, with -coverpkg, so that integration tests count for each package;
#   2. the tests of dbtest on real databases (needs Docker Compose), which count sqlreset;
#   3. the lexlegis command and the fixture laws, which the tests run as separate
#      processes. They write their counters to COVERAGE_DIR, because the tests see it.
# COVERAGE_DIR is the output directory that the tests see. It is not GOCOVERDIR, because go test replaces that one.
# GO_CPUS, if set, limits the CPUs of the root container.
set -eu

if [ "$#" -ne 1 ]; then
	echo "usage: $0 <go version>" >&2
	exit 2
fi
version=$1
root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"

# The path inside the containers, which mount the repository at /src.
dir=/src/.covdata
rm -rf .covdata
mkdir .covdata

export COVERAGE_DIR=$dir
pkgs=github.com/quodlex/lexlegis-go/...

UID_GID="$(id -u):$(id -g)"
export GO_VERSION=$version UID_GID
trap 'docker compose -f dbtest/compose.yaml down -v' EXIT

scripts/go.sh "$version" . test -count=1 -covermode=set -coverpkg="$pkgs" ./... -args -test.gocoverdir="$dir"
docker compose -f dbtest/compose.yaml run --rm -e COVERAGE_DIR go \
	go test -count=1 -covermode=set -coverpkg="$pkgs" ./... -args -test.gocoverdir="$dir"
scripts/go.sh "$version" . tool covdata textfmt -i="$dir" -o=/src/coverage.out
rm -rf .covdata
