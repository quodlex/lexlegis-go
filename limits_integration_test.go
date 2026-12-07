package lexlegis_test

import (
	"strings"
	"testing"
)

// EX-5, and the factory panic or exit in a run of LA-1. The run counts show that
// no repeat and no candidate follows a factory panic or exit.
func TestLimits(t *testing.T) {
	r := runFixture(t, "limits")
	r.exit(t, 1)
	r.passed(t, "override", "embedded", "field")
	for law, runs := range map[string]int{"override": 3, "embedded": 7, "field": 2} {
		if got := r.record(t, law).Runs; got != runs {
			t.Errorf("law %s: %d runs, want %d", law, got, runs)
		}
	}
	r.configError(t, "zero_runs", "law zero_runs, method Runs", "returned 0", "1 or more")
	r.configError(t, "negative_max", "method MaxActions", "returned -1")
	r.configError(t, "panic_runs", "method Runs", "panic: no runs")
	r.configError(t, "exit_max", "method MaxActions", "runtime.Goexit")
	r.didNotRun(t, "skip_runs", "skipped")
	r.configError(t, "panic_in_run", "factory panic: late")
	r.configError(t, "exit_in_run", "factory called runtime.Goexit")
	r.didNotRun(t, "skip_in_run", "skipped")
	// The first run called its hooks. The failed factory call got none.
	for _, law := range []string{"panic_in_run", "exit_in_run", "skip_in_run"} {
		for _, hook := range []string{"BeforeRun", "AfterRun"} {
			if n := strings.Count(r.output, "hook "+law+" "+hook+"\n"); n != 1 {
				t.Errorf("law %s: %d calls of %s, want 1", law, n, hook)
			}
		}
	}
	for law, runs := range map[string]int{"zero_runs": 0, "panic_runs": 0, "panic_in_run": 1, "exit_in_run": 1} {
		if got := r.record(t, law).Runs; got != runs {
			t.Errorf("law %s: %d runs, want %d", law, got, runs)
		}
	}
}
