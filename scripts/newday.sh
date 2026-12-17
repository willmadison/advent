#!/usr/bin/env bash
# Scaffold a new Advent of Code day: a solver stub and a test stub.
# Usage: scripts/newday.sh <year> <file-name> <FuncName>
# e.g.   scripts/newday.sh 2026 lobby CountThings
set -euo pipefail

if [ $# -ne 3 ]; then
  echo "usage: $0 <year> <file-name> <FuncName>" >&2
  exit 1
fi

year=$1 name=$2 fn=$3
root=$(cd "$(dirname "$0")/.." && pwd)
dir="$root/advent$year"
pkg="advent$year"

[ -d "$dir" ] || { echo "no such package dir: $dir" >&2; exit 1; }
[ ! -e "$dir/$name.go" ] || { echo "$dir/$name.go already exists" >&2; exit 1; }

cat > "$dir/$name.go" <<GO
package $pkg

import (
	"bufio"
	"io"
)

func $fn(r io.Reader) (int, error) {
	scanner := bufio.NewScanner(r)

	for scanner.Scan() {
		_ = scanner.Text()
	}

	return 0, scanner.Err()
}
GO

cat > "$dir/${name}_test.go" <<GO
package ${pkg}_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/willmadison/advent/$pkg"
)

func Test$fn(t *testing.T) {
	given := strings.NewReader(\`\`)

	expected := 0

	actual, err := $pkg.$fn(given)
	assert.Nil(t, err)

	assert.Equal(t, expected, actual)
}
GO

gofmt -l "$dir" || true
echo "created $dir/$name.go and $dir/${name}_test.go"
echo "next: register Day in cmd/advent/solvers.go"
