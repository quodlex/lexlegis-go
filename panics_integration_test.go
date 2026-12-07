package lexlegis_test

import (
	"strings"
	"testing"
)

// EX-8.
func TestPanics(t *testing.T) {
	r := runFixture(t, "panics")
	r.exit(t, 1)
	for law, source := range map[string]string{
		"setup": "setup", "actions": "actions", "rejections": "actions", "condition": `condition "x"`,
		"choice": `choice "x"`, "action": `action "x"`, "check": "check",
	} {
		var steps []string
		if law == "action" {
			steps = []string{"x"}
		}
		if law == "check" {
			steps = nil // the check after the setup panics
		}
		r.failed(t, "panic_"+law, "error", []string{source + ": panic: boom"}, steps...)
		r.failed(t, "exit_"+law, "error", []string{source + ": ", "runtime.Goexit"}, steps...)
	}
	r.failed(t, "fail_now", "check", []string{"stop here"})
	r.failed(t, "fail_then_panic", "error", []string{"check: panic: boom"})
	r.failed(t, "panic_nil", "error", []string{`action "x": panic: `, "panic called with nil argument"}, "x")
	r.didNotRun(t, "outer_skip", "skipped")
	r.failed(t, "outer_fatal", "error", []string{`action "x": `, "runtime.Goexit"}, "x")

	// All steps of the run are in the report, and the search stops.
	steps := strings.Fields(strings.Repeat("x ", 20))
	r.failed(t, "outer_error", "error", []string{"outer test marked as failed", "*lexlegis.C", "data race"}, steps...)
	r.failed(t, "factory_mark", "error", []string{"outer test marked as failed"}, steps...)
	// A mark never matches its repeat: search and repeat only, nothing shrunk.
	for _, law := range []string{"outer_error", "factory_mark"} {
		got := r.records[law]
		if got.Runs != 2 || !strings.HasSuffix(got.Message, "the failure did not repeat, so these are the original steps") {
			t.Errorf("law %s: %d runs, %q", law, got.Runs, got.Message)
		}
	}
	r.passed(t, "already_failed", "next")
	r.holds(t, "--- FAIL: TestAlreadyFailedLaw")
	// Under the command, a mark that the library cannot see gives 2 with a passed
	// record and 1 with a failed record.
	if code, law := runCommand(t, "panics", "already_failed"); code != 2 || law != nil {
		t.Errorf("already failed, passed record: exit %d, %+v", code, law)
	}
	commandGives(t, "already_failed", "already_failed", 1, "failed", "check")

	guideStates(t, "doc/guide/execution.md", "must not use the outer `*testing.T`",
		"already failed before `Run`", "data race", "`os.Exit`", "`log.Fatal`", "timeout")
}

// EX-8.
func TestDataRace(t *testing.T) {
	r := runFixture(t, "panics_race", "-race")
	r.exit(t, 1)
	got := r.record(t, "data_race")
	if got.Reason != "error" || !strings.HasPrefix(got.Message, "outer test marked as failed") || len(got.Steps) == 0 {
		t.Errorf("%+v", got)
	}
}
