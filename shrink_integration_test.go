package lexlegis_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/quodlex/lexlegis-go/internal/report"
)

// inputs lists the input values of each step.
func inputs(r report.Record) string {
	steps := make([]string, 0, len(r.Steps))
	for _, s := range r.Steps {
		values := make([]string, 0, len(s.Inputs))
		for _, in := range s.Inputs {
			values = append(values, string(in.Value))
		}
		steps = append(steps, strings.Join(values, ","))
	}
	return strings.Join(steps, " ")
}

// RS-5, RS-6, RS-7 and RS-8.
func TestShrink(t *testing.T) {
	r := runFixture(t, "shrink")
	r.exit(t, 1)
	r.failed(t, "one_break", "check", []string{"broken"}, "break")
	r.failed(t, "open_break", "check", []string{"broken"}, "open", "break")
	r.failed(t, "creator", "check", []string{"used"}, "create", "use")
	if strings.Contains(r.output, "an ID of another run") {
		t.Error("a call got an ID of another run")
	}

	// A candidate with another error type, or a panic, is rejected.
	for _, law := range []string{"other_error", "panic"} {
		r.failed(t, law, "error", []string{`action "x": laws_test.high: high`}, "x")
		if got := inputs(r.record(t, law)); got != "50" {
			t.Errorf("law %s: inputs %s, want 50", law, got)
		}
	}
	// The message and the input come from the same run.
	for law, want := range map[string]string{"positive": "10", "negative": "-10"} {
		r.failed(t, law, "check", []string{"added " + want}, "add")
		if got := inputs(r.record(t, law)); got != want {
			t.Errorf("law %s: inputs %s, want %s", law, got, want)
		}
	}
	for law, want := range map[string]string{"simplest": `false,"","first"`, "pair": "5,0"} {
		if got := inputs(r.record(t, law)); got != want {
			t.Errorf("law %s: inputs %s, want %s", law, got, want)
		}
	}
	if got := inputs(r.record(t, "wide")); got != "1001" && got != "-1001" {
		t.Error("wide range:", got)
	}

	// RS-8: the limit stops the block pass before a value changes.
	limit := r.record(t, "limit")
	if limit.Runs != 1002 || len(limit.Steps) != 1500 || limit.Reason != "check" {
		t.Errorf("limit: %d runs, %d steps, %s", limit.Runs, len(limit.Steps), limit.Reason)
	}
	r.holds(t, "original: "+inputs(limit)+".\n")
}

// RS-6: a value keeps its sign.
func TestShrinkKeepsSign(t *testing.T) {
	signs := map[bool]bool{}
	for seed := 1; seed <= 20 && len(signs) < 2; seed++ {
		r := runSeeded(t, "shrink", []string{fmt.Sprintf("LEXLEGIS_SEED=%d", seed)}, "-run=^TestSignLaw$")
		negative := strings.Contains(r.output, "original sign: true.")
		want := "5"
		if negative {
			want = "-5"
		}
		if got := inputs(r.record(t, "sign")); got != want {
			t.Errorf("seed %d: input %s, want %s", seed, got, want)
		}
		signs[negative] = true
	}
	if len(signs) != 2 {
		t.Error("the seeds gave one sign only")
	}
}
