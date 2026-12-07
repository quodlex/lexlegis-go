package main

import (
	"strings"
	"testing"
)

// RP-6: the same encoding in the text report and the JSON file.
func TestInputEncoding(t *testing.T) {
	path := jsonFile(t)
	lexlegis(t, "reports", nil, "--law=big", "--json="+path).exit(t, 1)
	r := lexlegis(t, "reports", nil, "--law=big")
	for name, value := range readJSON(t, path).Laws[0].Steps[0].Input {
		holds(t, "stdout", r.stdout, name+": "+string(value))
	}
}

// RP-6: control runes, hostile marshalers and a changed input.
func TestHostileInput(t *testing.T) {
	r := lexlegis(t, "hookfail", nil, "--law=hostile")
	r.exit(t, 2)
	holds(t, "stdout", r.stdout,
		// Declared order, the value before the call, and Go types for the
		// marshalers that fail or panic.
		`1. act\x1b(z\x1b: [1], y: "<a&b>\u001b`+`\x7f", x: "laws_test.marshalError", w: "laws_test.marshalPanic")`,
		"\n    bad\\x1b\n    PASSED forged\n",
		`lost\x1b`, "\n  second line\n")
	holds(t, "stderr", r.stderr, `lost\x1b`)
	for stream, text := range map[string]string{"stdout": r.stdout, "stderr": r.stderr} {
		lacks(t, stream, text, "\x1b", "\x7f")
		if strings.Contains(text, "\nPASSED forged") {
			t.Errorf("%s: a message passes as a report line", stream)
		}
	}
}

// RP-6: a name from the command line is escaped on standard error.
func TestHostileName(t *testing.T) {
	for _, args := range [][]string{{"--law=a\x1b"}, {"--json=/no\x1b/r.json"}, {"--nope\x1b"}} {
		r := lexlegis(t, "pass", nil, args...)
		r.exit(t, 2)
		lacks(t, "stderr", r.stderr, "\x1b")
		holds(t, "stderr", r.stderr, `\x1b`)
	}
}
