#!/bin/sh
# Usage: scripts/go.sh <go version> <module dir> <go arguments>
# A first argument of "gofmt" runs gofmt instead of go.
# GO_CPUS, if set, limits the CPUs of the container.
set -eu

if [ "$#" -lt 3 ]; then
	echo "usage: $0 <go version> <module dir> <go arguments>" >&2
	exit 2
fi
if [ "$(id -u)" -eq 0 ]; then
	echo "$0: run as a user that is not root" >&2
	exit 2
fi

version=$1
dir=$2
shift 2
[ "$1" = gofmt ] || set -- go "$@"
root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)

# Docker creates a missing -w directory in the mount, owned by root.
if [ ! -d "$root/$dir" ]; then
	echo "$0: no such module dir: $dir" >&2
	exit 2
fi

exec docker run --rm --init ${GO_CPUS:+--cpus="$GO_CPUS"} ${COVERAGE_DIR:+-e COVERAGE_DIR} \
	--user "$(id -u):$(id -g)" \
	-e GOTOOLCHAIN=local -e HOME=/tmp -e GOCACHE=/tmp/go-build \
	-v "$root:/src" -w "/src/$dir" \
	"golang:$version" "$@"
