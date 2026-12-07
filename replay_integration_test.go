package lexlegis_test

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/quodlex/lexlegis-go/internal/report"
)

// RS-3, and HK-1 style replay.
func TestReplay(t *testing.T) {
	first := runFixture(t, "replay")
	second := runFixture(t, "replay")
	for _, law := range []string{"shrink", "vacuous", "fixed"} {
		a, b := first.record(t, law), second.record(t, law)
		// The application gives random IDs. All other values are equal.
		clearIDs(a)
		clearIDs(b)
		if !reflect.DeepEqual(a, b) {
			t.Errorf("law %s: two replays differ:\n%+v\n%+v", law, a, b)
		}
	}
	if got := first.record(t, "vacuous"); got.Reason != "vacuous" {
		t.Errorf("%+v", got)
	}
	if got := first.record(t, "shrink"); got.Reason != "check" || len(got.Steps) == 0 || got.Runs < 3 {
		t.Errorf("%+v", got)
	}

	// The fixed sequence of seed 1. A change of it needs a release note. Two
	// laws with the same actions each get it from their own stream.
	const sequence = "bzfalse a84 a77 a82 a7 bzfalse"
	replaySequence(t, first, sequence)
	replayCommand(t, first, sequence)

	// A fixed fault: the replay tests the corrected code.
	first.failed(t, "fixed", "check", []string{"n is 3"}, "add", "add", "add")
	t.Setenv("FIXED", "1")
	runFixture(t, "replay").passed(t, "fixed")
}

// clearIDs removes the values of the inputs that are named id.
func clearIDs(r report.Record) {
	for _, s := range r.Steps {
		for i, in := range s.Inputs {
			if in.Name == "id" {
				s.Inputs[i].Value = nil
			}
		}
	}
}

// replaySequence checks that each way to run the fixture gives the sequence.
func replaySequence(t *testing.T, first fixtureRun, sequence string) {
	t.Helper()
	both := func(r fixtureRun) {
		t.Helper()
		r.holds(t, "sequence TestFirstLaw: "+sequence+".\n", "sequence TestSecondLaw: "+sequence+".\n")
	}
	both(first)
	both(runFixture(t, "replay", "-shuffle=on"))
	runFixture(t, "replay", "-run=^TestSecondLaw$").holds(t, "sequence TestSecondLaw: "+sequence+".\n")
	t.Setenv("PARALLEL", "1")
	both(runFixture(t, "replay"))
}

// replayCommand checks that the command with --law gives the same sequence and the same result.
func replayCommand(t *testing.T, first fixtureRun, sequence string) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "sequence")
	t.Setenv("SEQUENCE_FILE", file)
	commandGives(t, "replay", "second", 0, "passed", "")
	if got := readFile(t, file); got != sequence {
		t.Errorf("--law: sequence %q", got)
	}
	t.Setenv("SEQUENCE_FILE", "")
	commandGives(t, "replay", "shrink", 1, "failed", "check", stepNames(first.record(t, "shrink"))...)
}

// RS-3.
func TestReplayGuide(t *testing.T) {
	guideStates(t, "doc/guide/replay.md",
		"`LEXLEGIS_SEED`", "`-count=1`", "must return a stable order", "sort the keys",
		"randomness, the clock and goroutine order", "tests the same sequences each time",
		"the seed, the law and application code, the lexlegis version, `Runs`, `MaxActions` and the starting state",
		"Remove blocks of steps", "Make each value smaller", "Lower two integers", "at most 1000",
		"the failure did not repeat", "not always the shortest", "cannot undo", "`go test` timeout")
}
