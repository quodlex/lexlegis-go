package main

import (
	"path/filepath"
	"testing"
)

// RP-9 and the behavior case Selected law.
func TestSelect(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "marker")
	path := jsonFile(t)
	r := lexlegis(t, "marker", []string{"MARKER=" + marker}, "--law=a_passes", "--json="+path)
	r.exit(t, 0)
	noFile(t, marker) // no factory call of the other law
	if got := names(readJSON(t, path)); got != "a_passes passed" {
		t.Error(got)
	}
	holds(t, "stdout", r.stdout, "1 law: 1 passed, 0 failed. No failure was found. Exit 0.")
	lacks(t, "stdout", r.stdout, "b_fails")

	unknown := lexlegis(t, "marker", nil, "--law=nope")
	unknown.exit(t, 2)
	holds(t, "stderr", unknown.stderr, "Known names: a_passes, b_fails")
	lacks(t, "stderr", unknown.stderr, "skipped")
}

// A fault in laws/ still gives 2 with --law.
func TestSelectKeepsFaults(t *testing.T) {
	for fixture, law := range map[string]string{"buildfail": "a_passes", "skipped": "a_passes", "unexplained": "a_fails"} {
		lexlegis(t, fixture, nil, "--law="+law).exit(t, 2)
	}
}
