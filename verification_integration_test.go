package lexlegis_test

import (
	"strings"
	"testing"
)

// EX-9. compattest holds the assertion packages.
func TestVerification(t *testing.T) {
	r := runFixture(t, "verification")
	r.exit(t, 1)
	r.passed(t, "verify_true")
	for law, message := range map[string]string{
		"verify_false": "balance is -1",
		"several":      "a log 1\none\ntwo here",
		"no_text":      "check failed",
		"errorf":       "bad",
		"fail":         "check failed",
		"fail_now":     "check failed",
	} {
		got := r.record(t, law)
		if got.Reason != "check" || got.Message != message {
			t.Errorf("%s: %s %q, want check %q", law, got.Reason, got.Message, message)
		}
	}
	r.failed(t, "log_only", "vacuous", []string{"c.Verify"})
	r.holds(t, "the check went on", "after Errorf", "after Fail")
	if strings.Contains(r.output, "after FailNow") {
		t.Error("FailNow did not stop the check")
	}
	guideStates(t, "doc/guide/execution.md", "A verification is a call of `c.Verify`, `c.Errorf`, `c.Fail` or `c.FailNow`",
		"`assert`", "`require`", "`gotest.tools`", "`c.Verify(true, \"\")`")
}

// EX-9.
func TestConcurrentUseOfC(t *testing.T) {
	r := runFixture(t, "verification_race", "-race")
	r.exit(t, 0)
	r.passed(t, "concurrent")
}
