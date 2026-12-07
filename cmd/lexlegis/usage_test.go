package main

import (
	"os"
	"path/filepath"
	"testing"
)

// RP-10.
func TestUsage(t *testing.T) {
	old := jsonFile(t)
	const report = `{"spec":"0.1","laws":[]}`
	if err := os.WriteFile(old, []byte(report), 0o600); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(t.TempDir(), "marker")
	env := []string{"MARKER=" + marker}
	json := "--json=" + old
	for _, args := range [][]string{
		{"--help"}, {"-h"}, {json, "--nope"}, {json, json}, {json, "--law=a", "--law=b"}, {json, "--law="},
		{json, "--law"}, {"--json", "--law=a"}, {json, "extra"}, {json, "--"}, {json, "--timeout=soon"},
		{json, "--timeout=1s", "--timeout=1s"},
	} {
		r := lexlegis(t, "marker", env, args...)
		r.exit(t, 2)
		holds(t, "stderr", r.stderr, "usage: go tool lexlegis")
		if r.stdout != "" {
			t.Errorf("%q: a report: %q", args, r.stdout)
		}
		if data := readFile(t, old); string(data) != report {
			t.Fatalf("%q changed the old report: %q", args, data)
		}
		noFile(t, marker)
	}
	// Forms that flag accepts work too.
	lexlegis(t, "marker", env, "-law", "a_passes").exit(t, 0)
}

// RP-10.
func TestTimeout(t *testing.T) {
	r := lexlegis(t, "marker", []string{"SLEEP=1m"}, "--timeout=2s")
	r.exit(t, 2)
	holds(t, "stderr", r.stderr, "test timed out after 2s")
}
