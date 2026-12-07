package main

import (
	"strings"
	"testing"
)

// RP-5.
func TestText(t *testing.T) {
	r := lexlegis(t, "reports", nil)
	r.exit(t, 1)
	want := `PASSED a_passes, seed 1, 3 runs

FAILED big (check), seed 1, 3 runs
  <a&b>
  1. big(z: 9223372036854775807, a: "<a&b>")
  replay: LEXLEGIS_SEED=1 go tool lexlegis --law=big

FAILED rejected (check), seed 1, 3 runs
  broken
  1. break() (rejected)
  replay: LEXLEGIS_SEED=1 go tool lexlegis --law=rejected

FAILED vacuous (vacuous), seed 1, 3 runs
  no check verified anything. Use c.Verify in Check.
  no step ran
  replay: LEXLEGIS_SEED=1 go tool lexlegis --law=vacuous

4 laws: 1 passed, 3 failed. Exit 1.
`
	if r.stdout != want {
		t.Errorf("stdout:\n%s", r.stdout)
	}
	if r.stderr != "" {
		t.Errorf("stderr: %q", r.stderr)
	}

	pass := lexlegis(t, "pass", nil)
	pass.exit(t, 0)
	if want := "PASSED a_passes, seed 1, 3 runs\n\n1 law: 1 passed, 0 failed. No failure was found. Exit 0.\n"; pass.stdout != want {
		t.Errorf("stdout: %q", pass.stdout)
	}
}

// RP-5, exit code 2: did not run, started and a kept failure.
func TestTextIncomplete(t *testing.T) {
	r := lexlegis(t, "hookfail", nil)
	r.exit(t, 2)
	holds(t, "stdout", r.stdout,
		"PASSED a_passes, seed 1, 3 runs\n\nDID NOT RUN dies, seed 1\n  the test process ended before the law finished\n\nDID NOT RUN hostile, seed 1\n",
		"  failure before the stop (check), ",
		"\n    replay: LEXLEGIS_SEED=1 go tool lexlegis --law=hostile\n",
		"3 laws: 1 passed, 0 failed, 2 did not run. Incomplete: other laws can be missing. Exit 2.\n")
	// A filtered law is not listed, and a green list is still incomplete.
	green := lexlegis(t, "skipped", nil)
	green.exit(t, 2)
	holds(t, "stdout", green.stdout, "1 law: 1 passed, 0 failed, 0 did not run. Incomplete")
	for _, out := range []string{r.stdout, green.stdout} {
		lacks(t, "stdout", out, "No failure was found", "\x1b")
	}
	if strings.Contains(r.stdout, "a log line") {
		t.Error(r.stdout)
	}
}
