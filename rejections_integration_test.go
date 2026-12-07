package lexlegis_test

import "testing"

// EX-6 and the behavior case Check after rejection.
func TestRejections(t *testing.T) {
	r := runFixture(t, "rejections")
	r.exit(t, 1)
	// "call" is always rejected, so a rejection shows as a vacuous action.
	for _, law := range []string{"is", "wrapped", "as", "join", "join_as", "net_error"} {
		r.failed(t, law, "vacuous", []string{`action "call": always rejected`})
	}
	r.passed(t, "count")
	got := r.record(t, "no_entries")
	call := got.Steps[len(got.Steps)-1]
	if got.Reason != "error" || call.Action != "call" || call.Rejected {
		t.Errorf("no_entries: %+v", got)
	}
	r.configError(t, "nil_entry", "method Rejections", "entry 2 is nil")
	for _, law := range []string{"all_error", "all_face", "all_method"} {
		r.configError(t, law, "method Rejections", "every error satisfies")
	}
	for law, message := range map[string]string{"panic_is": `action "call": panic: in Is`, "panic_as": `action "call": panic: in As`} {
		got := r.record(t, law)
		if got.Reason != "error" || got.Message != message || got.Steps[len(got.Steps)-1].Rejected {
			t.Errorf("%s: %+v", law, got)
		}
	}
	r.failed(t, "given", "error", []string{"setup: *errors.errorString: no"})
	r.failed(t, "panic_value", "error", []string{`action "call": panic: no`}, "call")
	r.failed(t, "check_after_rejection", "check", []string{"broken"}, "break rejected")
	commandGives(t, "check_after_rejection", "check_after_rejection", 1, "failed", "check", "break rejected")
	guideStates(t, "doc/guide/execution.md", "`errors.Join`", "if any part matches")
}
