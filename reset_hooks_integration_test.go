package lexlegis_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// HK-1. The --law and exit code criteria join with the command, and the
// database criterion in dbtest.
func TestResetHooks(t *testing.T) {
	log := filepath.Join(t.TempDir(), "log")
	t.Setenv("HOOK_LOG", log)
	r := runFixture(t, "reset_hooks")
	r.passed(t, "hooks", "before_only", "after_only", "neither", "counted")
	for _, law := range []string{"zero_runs", "bad_seed", "bad_form", "bad_input"} {
		r.configError(t, law)
	}

	lines := map[string][]string{}
	for line := range strings.Lines(readFile(t, log)) {
		law, event, _ := strings.Cut(strings.TrimSuffix(line, "\n"), " ")
		lines[law] = append(lines[law], strings.TrimSpace(event))
	}
	run := []string{"before", "given set", "check set", "action set", "check set", "after set"}
	if want := slices.Repeat(run, 2); !slices.Equal(lines["hooks"], want) {
		t.Errorf("hooks: %q", lines["hooks"])
	}
	one := []string{"given", "check", "action", "check"}
	for law, want := range map[string][]string{
		"before_only": slices.Repeat(append([]string{"before"}, one...), 2),
		"after_only":  slices.Repeat(append(slices.Clone(one), "after"), 2),
		"neither":     slices.Repeat(one, 2),
		"counted":     {"500 500"},
		"early":       nil, // no hook before the first run
		"bad_input":   {"before", "given", "after"},
	} {
		if !slices.Equal(lines[law], want) {
			t.Errorf("%s: %q, want %q", law, lines[law], want)
		}
	}
	if runs := r.record(t, "counted").Runs; runs != 500 {
		t.Error("runs", runs)
	}
}
