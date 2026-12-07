package lexlegis_test

import "testing"

// EX-7 and the behavior case Unexpected error. panics_integration_test.go covers
// the other sources.
func TestErrors(t *testing.T) {
	r := runFixture(t, "errors")
	r.exit(t, 1)
	for law, message := range map[string]string{
		"nil_pointer":      `action "x": *laws_test.pointer: <nil>`,
		"safe_nil_pointer": `action "x": *laws_test.safe: safe nil`,
		"panic_error":      `action "x": laws_test.loud: Error method panicked: no text`,
		"setup":            "setup: *errors.errorString: bad setup",
		"no_check_after":   `action "x": *errors.errorString: e`,
		"unexpected_error": `action "explode": *errors.errorString: boom`,
	} {
		got := r.record(t, law)
		runs := 3 // search, repeat and the empty candidate, which passes
		if law == "setup" {
			runs = 2 // no step, so no candidate
		}
		if got.Reason != "error" || got.Message != message || got.Runs != runs {
			t.Errorf("%s: %s %q, %d runs, want error %q and %d runs", law, got.Reason, got.Message, got.Runs, message, runs)
		}
	}
	r.failed(t, "setup", "error", nil)
	r.failed(t, "nil_pointer", "error", nil, "x")
	r.failed(t, "unexpected_error", "error", nil, "explode")
	commandGives(t, "errors", "unexpected_error", 1, "failed", "error", "explode")
}
