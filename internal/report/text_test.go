package report

import (
	"encoding/json"
	"math"
	"testing"
)

func TestEscape(t *testing.T) {
	for in, want := range map[string]string{
		"plain é 中 <a&b>":  "plain é 中 <a&b>", //nolint:gosmopolitan // the test needs a rune that is not Latin.
		"a\x1bb\x00\t\r":   `a\x1bb\x00\t\r`,
		"\x7f\xe2\x80\x8b": "\\x7f\\" + "u200b",
		"bad \xff byte":    `bad \xff byte`,
		"two\nlines":       "two\nlines",
	} {
		if got := Escape(in); got != want {
			t.Errorf("Escape(%q) = %q, want %q", in, got, want)
		}
	}
	if got := EscapeName("a\nb"); got != `a\nb` {
		t.Errorf("EscapeName: %q", got)
	}
}

type panics struct{}

func (panics) MarshalJSON() ([]byte, error) { panic("no") }

func TestEncode(t *testing.T) {
	type node struct{ Next *node }
	cycle := &node{}
	cycle.Next = cycle
	for _, c := range []struct {
		value any
		want  string
	}{
		{"<a&b>", `"<a&b>"`},
		{math.MaxInt64, "9223372036854775807"},
		{nil, "null"},
		{make(chan int), `"chan int"`},
		{func() {}, `"func()"`},
		{math.NaN(), `"float64"`},
		{cycle, `"*report.node"`},
		{panics{}, `"report.panics"`},
	} {
		if got := string(Encode(c.value)); got != c.want {
			t.Errorf("Encode(%T) = %s, want %s", c.value, got, c.want)
		}
	}
}

func TestBlocks(t *testing.T) {
	seed := int64(48213)
	r := Record{Law: "balance", Seed: &seed, Reason: "check", Message: "balance is -1\nFAILED forged", Runs: 17,
		Steps: []Step{
			{Action: "deposit", Rejected: true},
			{Action: "withdraw", Inputs: []Input{{"b", json.RawMessage("101")}, {"a", json.RawMessage(`"x"`)}}},
		}}
	want := "FAILED balance (check), seed 48213, 17 runs\n  balance is -1\n  FAILED forged\n" +
		"  1. deposit() (rejected)\n  2. withdraw(b: 101, a: \"x\")\n" +
		"  replay: LEXLEGIS_SEED=48213 go tool lexlegis --law=balance"
	if got := FailureBlock(r); got != want {
		t.Errorf("%q", got)
	}
	r.Cause, r.Message, r.Steps = "one\x1b\ntwo", "m", nil
	want = "DID NOT RUN balance, seed 48213\n  one\\x1b\n  two\n  failure before the stop (check), 17 runs\n" +
		"    m\n    no step ran\n    replay: LEXLEGIS_SEED=48213 go tool lexlegis --law=balance"
	if got := DidNotRunBlock(r); got != want {
		t.Errorf("%q", got)
	}
}
