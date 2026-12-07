package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// calls returns the number of lines of the file by line.
func calls(t *testing.T, file string) map[string]int {
	t.Helper()
	n := map[string]int{}
	for line := range strings.Lines(string(readFile(t, file))) {
		n[strings.TrimSuffix(line, "\n")]++
	}
	return n
}

// HK-1 and the behavior case Hooks, and the --law criterion.
func TestResetHooks(t *testing.T) {
	file, path := filepath.Join(t.TempDir(), "calls"), jsonFile(t)
	lexlegis(t, "reset", []string{"CALLS=" + file}, "--law=a_passes", "--json="+path).exit(t, 0)
	report := readJSON(t, path)
	n := calls(t, file)
	if len(report.Laws) != 1 || n["a_passes before"] != n["a_passes after"] || n["a_passes before"] < report.Laws[0].Runs || report.Laws[0].Runs != 3 {
		t.Errorf("calls %v, report %+v", n, report)
	}
	// A law that is not selected has no factory call and no hook call.
	for line := range n {
		if !strings.HasPrefix(line, "a_passes ") {
			t.Error("call of a law that is not selected:", line)
		}
	}
}

// HK-5 and the behavior case Failed hook.
func TestResetFailedHook(t *testing.T) {
	notCalled := func(t *testing.T, file string) {
		t.Helper()
		noFile(t, file+".factory")
		noFile(t, file+".later")
	}
	t.Run("stops later laws", func(t *testing.T) {
		file, path := filepath.Join(t.TempDir(), "calls"), jsonFile(t)
		r := lexlegis(t, "reset", []string{"CALLS=" + file}, "--json="+path)
		r.exit(t, 2)
		noFile(t, path)
		// b_fails failed before the stop and stays failed.
		holds(t, "stdout", r.stdout, "PASSED a_passes", "FAILED b_fails (check)",
			"DID NOT RUN c_hook", "hook failure: law c_hook, BeforeRun, run 1",
			"DID NOT RUN d_next\n  lexlegis: law d_next did not run: law c_hook had a hook failure",
			"DID NOT RUN e_later\n  lexlegis: law e_later did not run: law c_hook had a hook failure")
		n := calls(t, file)
		if n["c_hook after"] != 1 || n["d_next factory"]+n["d_next before"]+n["d_next after"] != 0 {
			t.Error(n)
		}
		notCalled(t, file)
	})
	t.Run("--law", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "calls")
		r := lexlegis(t, "reset", []string{"CALLS=" + file}, "--law=c_hook")
		r.exit(t, 2)
		// The laws after the stop are filtered: not listed and not failed.
		holds(t, "stdout", r.stdout, "1 law: 0 passed, 0 failed, 1 did not run.")
		lacks(t, "stderr", r.stderr, "FAIL: TestDNextLaw", "FAIL: TestELaterLaw", "d_next", "e_later")
		notCalled(t, file)
	})
	t.Run("no hook failure", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "calls")
		lexlegis(t, "reset", []string{"CALLS=" + file, "FIXED=1"}).exit(t, 1)
	})
}
