package lexlegis_test

import (
	"strings"
	"testing"
)

const noRepeat = "\nthe failure did not repeat, so these are the original steps"

// RS-4, the parts of RS-7 about one repeat, and the EX-8 rule that a repeat and
// a candidate do not read t.Failed() for the run body.
func TestRepeat(t *testing.T) {
	r := runFixture(t, "repeat")
	r.exit(t, 1)
	check := func(law, reason, message string, runs int, steps ...string) {
		t.Helper()
		r.failed(t, law, reason, nil, steps...)
		if got := r.record(t, law); got.Message != message || got.Runs != runs {
			t.Errorf("law %s: %q, %d runs, want %q, %d runs", law, got.Message, got.Runs, message, runs)
		}
	}
	// No match: the result of the search run, with the added text.
	check("once", "check", "once"+noRepeat, 2, "x", "x")
	check("zero_once", "check", "first"+noRepeat, 2)
	check("other_reason", "check", "run 1"+noRepeat, 2, "x")
	// A match without an accepted candidate: the result of the repeat run.
	check("zero_step", "check", "run 2", 2)
	check("no_candidate", "check", "run 2", 3, "x")

	// Conditions and choice lists that panic.
	for law, source := range map[string]string{"arm": `condition "probe"`, "arm_choice": `choice "probe"`} {
		check(law, "error", source+": panic: armed", 3, "arm")
	}
	check("condition", "error", `condition "x": panic: condition`, 2)
	check("choice", "error", `choice "x": panic: choice`, 2)

	// A repeat does not call or report a step that is not available, and holds
	// only the steps that ran.
	r.failed(t, "skipped_step", "check", nil, "break")
	r.holds(t, "first calls: 1\n")
	r.failed(t, "fewer_steps", "check", nil, "x")

	// A configuration error and a skip stop the work and keep the search failure.
	r.configError(t, "changed", "returned 2 actions")
	r.configError(t, "factory", "factory panic: late")
	r.didNotRun(t, "skip_repeat", "skipped")
	r.didNotRun(t, "skip_candidate", "skipped")
	for law, runs := range map[string]int{"changed": 2, "factory": 1, "skip_repeat": 2, "skip_candidate": 3} {
		got := r.record(t, law)
		if got.Reason != "check" || got.Seed == nil || got.Runs != runs || strings.Join(stepNames(got), " ") != "x" ||
			strings.Contains(got.Message, "did not repeat") {
			t.Errorf("law %s: %+v, want the search failure and %d runs", law, got, runs)
		}
		r.holds(t, "DID NOT RUN "+law+", seed 1")
	}
	r.holds(t, "--- SKIP: TestSkipRepeatLaw", "--- SKIP: TestSkipCandidateLaw")

	// A mark in a repeat or a candidate changes nothing.
	check("mark_repeat", "check", "broken", 3, "x")
	check("mark_candidate", "check", "broken", 3, "x")
}
