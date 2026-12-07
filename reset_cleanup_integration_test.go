package lexlegis_test

import (
	"os"
	"strings"
	"testing"
)

// HK-2. Each case is a subtest with the same law type, so the fixture runs
// without a report directory and prints its hook counts.
func TestResetCleanup(t *testing.T) {
	cmd := testCommand(t, "go", "test", "-count=1", "-v", "./laws/...")
	cmd.Dir = "testdata/reset_cleanup"
	cmd.Env = append(os.Environ(), "LEXLEGIS_SEED=1", "LEXLEGIS_REPORT_DIR=")
	data, err := cmd.CombinedOutput()
	out := string(data)
	if err == nil {
		t.Fatal("the fixture passed, want failing laws")
	}
	sources := []string{"setup", "actions", "condition", "choice", "action", "check", "rejections"}
	other := []string{"setup_error", "action_error", "failing_check", "generator", "mark",
		"Is", "As", "Unwrap", "factory_nil", "factory_panic", "factory_goexit", "factory_skip"}
	cases := make([]string, 0, 3*len(sources)+len(other))
	for _, source := range sources {
		cases = append(cases, source+"_panic", source+"_goexit", source+"_skip")
	}
	cases = append(cases, other...)
	for _, c := range cases {
		// Every run that starts has one call of each hook. A failure adds the
		// repeat, and a failure of the action adds the empty candidate.
		runs := "2 2"
		switch {
		case strings.HasSuffix(c, "_skip"), strings.HasPrefix(c, "factory_"), c == "generator":
			runs = "1 1"
		case strings.HasPrefix(c, "action_"), c == "Is", c == "As", c == "Unwrap":
			runs = "3 3"
		}
		if want := "hooks TestCases/" + c + ": " + runs + "\n"; !strings.Contains(out, want) {
			t.Errorf("output does not hold %q", want)
		}
	}
	// A failure is kept when AfterRun succeeds.
	for _, want := range []string{"FAILED case (check), seed 1, 2 runs", "  broken", "FAILED case (error)",
		"setup: *errors.errorString: stop", "1. x(n: 1)", "setup: panic: boom"} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not hold %q", want)
		}
	}
	if t.Failed() {
		t.Log(out)
	}
}
