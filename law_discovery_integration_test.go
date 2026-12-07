package lexlegis_test

import (
	"maps"
	"slices"
	"testing"
)

// LA-8. Only the laws that go test finds run. Each silent case leaves the
// exit code at 0.
func TestLawDiscovery(t *testing.T) {
	r := runFixture(t, "law_discovery")
	r.exit(t, 0)
	r.passed(t, "in_vendor", "sub", "top")
	if got := slices.Sorted(maps.Keys(r.records)); !slices.Equal(got, []string{"in_vendor", "sub", "top"}) {
		t.Errorf("laws that ran: %q", got)
	}
	r.holds(t, "laws/testmain")
	guideStates(t, "doc/guide/laws.md",
		"no `Test` function", "build tag", "`_windows_test.go`", "starts with `_` or `.`",
		"inside a directory named `vendor`", "symbolic link", "own `go.mod`", "`TestMain`", "exit code can be 0")
}
