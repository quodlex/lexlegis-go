package lexlegis_test

import "testing"

// EX-12.
func TestSearchBounds(t *testing.T) {
	r := runFixture(t, "search_bounds")
	r.exit(t, 1)
	r.passed(t, "beyond")
	r.failed(t, "within", "check", []string{"step three"}, "step", "step", "step")
	guideStates(t, "doc/guide/execution.md",
		"A pass is not proof", "500 runs of at most 20 actions", "`Runs`", "`MaxActions`",
		"A run ends early", "500 setups, 10000 action calls and 10500 checks", "10 minutes",
		"no timeout for each law", "disposable state", "`t.Parallel`", "no weights", "no custom generators",
		"A low limit can hide a fault or make an action vacuous",
		"A verification is a call of", "`errors.Join`", "outer `*testing.T`")
}
