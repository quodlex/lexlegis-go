package main

import "testing"

// RP-4.
func TestDuplicate(t *testing.T) {
	for fixture, name := range map[string]string{"duplicate": "same", "twice": "twice"} {
		for _, args := range [][]string{nil, {"--law=other"}, {"--law=" + name}} {
			path := jsonFile(t)
			r := lexlegis(t, fixture, nil, append(args, "--json="+path)...)
			r.exit(t, 2)
			holds(t, "stderr", r.stderr, "have the name "+name)
			noFile(t, path)
		}
	}
}
