package lexlegis_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/quodlex/lexlegis-go/internal/report"
)

// HK-5. The command criteria are in cmd/lexlegis/reset_test.go.
func TestResetFailure(t *testing.T) {
	r := runFixture(t, "reset_failure")
	r.exit(t, 1)
	// The calls of BeforeRun, Given and AfterRun.
	for test, calls := range map[string]string{
		"ErrorBefore": "1 0 1", // also the "Failed hook" case: AfterRun ran
		"ErrorAfter":  "1 1 1", "RunThree": "3 3 3",
		"RejectedBefore": "1 0 1", "RejectedAfter": "1 1 1",
		"PanicBefore": "1 0 1", "PanicAfter": "1 1 1",
		"GoexitBefore": "1 0 1", "GoexitAfter": "1 1 1",
		"ErrorMarkBefore": "1 0 1", "ErrorfMarkAfter": "1 1 1", "FailMarkAfter": "1 1 1",
		"FatalBefore": "1 0 1", "FailNowAfter": "1 1 1",
		"SkipBefore": "1 0 1", "SkipAfter": "1 1 1",
		"Both": "1 0 1", "KeptFailure": "2 2 2", "Next": "5 5 5",
	} {
		r.holds(t, "calls Test"+test+"Law: "+calls+"\n")
		if test != "Next" {
			r.holds(t, "--- FAIL: Test"+test+"Law ")
		}
	}
	r.passed(t, "next")
	for law, got := range r.records {
		if law == "next" {
			continue
		}
		r.didNotRun(t, law, "lexlegis: hook failure: law "+law+", ", "Run, run ")
		r.holds(t, "DID NOT RUN "+law+", seed 1")
		if law != "kept_failure" && (got.Reason != "" || len(got.Steps) != 0) {
			t.Errorf("law %s keeps a failure: %+v", law, got)
		}
	}

	checkKeptFailure(t, r)
}

// checkKeptFailure checks the record of a law whose failure came before the
// hook failure.
func checkKeptFailure(t *testing.T, r fixtureRun) {
	t.Helper()
	kept := r.record(t, "kept_failure")
	if kept.State != report.DidNotRun || kept.Reason != "check" || kept.Message != "broken" ||
		kept.Seed == nil || kept.Runs != 2 || strings.Join(stepNames(kept), " ") != "x" {
		t.Errorf("%+v", kept)
	}
	// The hook failure comes first.
	_, block, _ := strings.Cut(r.output, "DID NOT RUN kept_failure, seed 1")
	hook := strings.Index(block, "lexlegis: hook failure: law kept_failure, AfterRun, run 2")
	run := strings.Index(block, "failure before the stop (check), 2 runs")
	step := strings.Index(block, "1. x()")
	if hook < 0 || run < hook || step < run {
		t.Error("order", hook, run, step)
	}
}

// HK-5 in a repeat and in shrinking. No further run starts, and the record keeps
// the best failure before the hook failure.
func TestResetFailureInShrinking(t *testing.T) {
	r := runFixture(t, "reset_shrink")
	r.exit(t, 1)
	// The seed gives a failure in the first search run.
	original := r.record(t, "repeat")
	for _, tt := range []struct {
		law, test string
		runs, run int // all runs, and the run of the kept failure
		smaller   bool
	}{
		{"repeat", "Repeat", 2, 1, false},
		{"repeat_mark", "RepeatMark", 2, 1, false},
		{"no_accepted", "NoAccepted", 3, 2, false},
		{"shrink_mark", "ShrinkMark", 3, 2, false},
		// The run with the hook failure is not accepted.
		{"never_accepts", "NeverAccepts", 5, 2, false},
		{"accepted", "Accepted", 6, 5, true},
	} {
		got := r.record(t, tt.law)
		r.didNotRun(t, tt.law, "lexlegis: hook failure: law "+tt.law+", AfterRun, run ")
		n := inputs(got)
		if got.Runs != tt.runs || got.Reason != "check" || got.Seed == nil ||
			got.Message != fmt.Sprintf("set %s in run %d", n, tt.run) || (n != inputs(original)) != tt.smaller {
			t.Errorf("law %s: %d runs, %q, input %s (original %s)", tt.law, got.Runs, got.Message, n, inputs(original))
		}
		r.holds(t, fmt.Sprintf("calls Test%sLaw: %d %d %d\n", tt.test, tt.runs, tt.runs, tt.runs))
	}
	// A configuration error in a candidate stops the work too.
	r.configError(t, "changed", "Actions() returned no action")
	if got := r.record(t, "changed"); got.Runs != 4 || got.Reason != "check" {
		t.Errorf("%+v", got)
	}
	r.holds(t, "calls TestChangedLaw: 4 4 4\n")
}

// HK-5, the stop file.
func TestResetStopFile(t *testing.T) {
	r := runFixture(t, "reset_stop", "-parallel=2")
	r.exit(t, 1)
	r.didNotRun(t, "first", "hook failure")
	r.didNotRun(t, "second", "hook failure")
	// The later law reads one complete name.
	cause := r.record(t, "later").Cause
	const start = "lexlegis: law later did not run: law "
	if cause != start+"first had a hook failure" && cause != start+"second had a hook failure" {
		t.Errorf("cause %q", cause)
	}
	if strings.Contains(r.output, "record error") {
		t.Error("a lost race for the stop file is not a record error")
	}

	t.Setenv("LOCKED", "1")
	locked := runFixture(t, "reset_stop")
	locked.exit(t, 1)
	locked.holds(t, "lexlegis: law locked: record error: cannot write the stop file: ", "ATTR  TestLockedLaw lexlegis-error record")
}
