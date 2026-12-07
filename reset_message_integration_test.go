package lexlegis_test

import "testing"

// HK-6.
func TestResetMessage(t *testing.T) {
	r := runFixture(t, "reset_failure")
	message := func(law, hook, run, how string) string {
		return "lexlegis: hook failure: law " + law + ", " + hook + ", run " + run + ": " + how
	}
	for law, want := range map[string]string{
		"error_before":      message("error_before", "BeforeRun", "1", "*errors.errorString: connection is closed"),
		"error_after":       message("error_after", "AfterRun", "1", "*errors.errorString: connection is closed"),
		"run_three":         message("run_three", "AfterRun", "3", "*errors.errorString: late"),
		"rejected_after":    message("rejected_after", "AfterRun", "1", "*laws_test.typed: typed"),
		"panic_before":      message("panic_before", "BeforeRun", "1", "panic: boom"),
		"panic_after":       message("panic_after", "AfterRun", "1", "panic: boom"),
		"goexit_before":     message("goexit_before", "BeforeRun", "1", "called runtime.Goexit"),
		"goexit_after":      message("goexit_after", "AfterRun", "1", "called runtime.Goexit"),
		"error_mark_before": message("error_mark_before", "BeforeRun", "1", "marked the outer test as failed"),
		"errorf_mark_after": message("errorf_mark_after", "AfterRun", "1", "marked the outer test as failed"),
		"fail_mark_after":   message("fail_mark_after", "AfterRun", "1", "marked the outer test as failed"),
		"fatal_before":      message("fatal_before", "BeforeRun", "1", "marked the outer test as failed"),
		"fail_now_after":    message("fail_now_after", "AfterRun", "1", "marked the outer test as failed"),
		"skip_before":       message("skip_before", "BeforeRun", "1", "skipped the outer test"),
		"skip_after":        message("skip_after", "AfterRun", "1", "skipped the outer test"),
		"both": message("both", "BeforeRun", "1", "*errors.errorString: first") + "\n" +
			message("both", "AfterRun", "1", "*errors.errorString: second"),
		"nil_before":      message("nil_before", "BeforeRun", "1", "*laws_test.quiet: <nil>"),
		"nil_after":       message("nil_after", "AfterRun", "1", "*laws_test.quiet: <nil>"),
		"nil_text_before": message("nil_text_before", "BeforeRun", "1", "*laws_test.spoken: spoken text"),
		"nil_text_after":  message("nil_text_after", "AfterRun", "1", "*laws_test.spoken: spoken text"),
		"loud_before":     message("loud_before", "BeforeRun", "1", "laws_test.loud: Error method panicked: kaboom"),
		"loud_after":      message("loud_after", "AfterRun", "1", "laws_test.loud: Error method panicked: kaboom"),
	} {
		if got := r.record(t, law).Cause; got != want {
			t.Errorf("law %s: cause %q, want %q", law, got, want)
		}
	}
	// A failed BeforeRun with a panicking Error still gets AfterRun.
	r.holds(t, "calls TestLoudBeforeLaw: 1 0 1\n", "calls TestNilBeforeLaw: 1 0 1\n",
		message("both", "BeforeRun", "1", "*errors.errorString: first"))

	// The run number counts search, repeat and shrinking runs.
	shrinking := runFixture(t, "reset_shrink")
	for law, run := range map[string]string{"repeat": "2", "no_accepted": "3", "never_accepts": "5", "accepted": "6"} {
		want := message(law, "AfterRun", run, "*errors.errorString: closed")
		if got := shrinking.record(t, law).Cause; got != want {
			t.Errorf("law %s: cause %q, want %q", law, got, want)
		}
	}
}
