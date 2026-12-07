package lexlegis_test

import (
	"fmt"
	"strings"
	"testing"
)

// RS-1.
func TestSeed(t *testing.T) {
	seeds := map[int64]bool{}
	var last fixtureRun
	for range 3 {
		last = runSeeded(t, "seed", nil)
		for _, law := range []string{"passing", "failing"} {
			got := last.record(t, law)
			if got.Seed == nil {
				t.Fatalf("law %s: no seed", law)
			}
			seeds[*got.Seed] = true
		}
	}
	if len(seeds) < 2 {
		t.Error("all seeds are equal:", seeds)
	}
	// A reported seed is accepted unchanged.
	reported := *last.record(t, "failing").Seed
	again := runSeeded(t, "seed", []string{fmt.Sprintf("LEXLEGIS_SEED=%d", reported)})
	if got := again.record(t, "failing"); got.Seed == nil || *got.Seed != reported || got.Reason != "check" {
		t.Errorf("%+v", got)
	}
}

// RS-2. The exit code and JSON assertions of the case "Invalid seed" join in
// plan 06.
func TestInvalidSeed(t *testing.T) {
	for value, want := range map[string]int64{"0": 0, "9223372036854775807": 1<<63 - 1} {
		r := runSeeded(t, "seed", []string{"LEXLEGIS_SEED=" + value})
		r.passed(t, "passing")
		if got := r.record(t, "passing").Seed; got == nil || *got != want {
			t.Errorf("seed %s: %v", value, got)
		}
	}
	for _, value := range []string{"", "-1", "+5", "-0", "1.5", "0x10", "1_000", " 1", "9223372036854775808"} {
		r := runSeeded(t, "seed", []string{"LEXLEGIS_SEED=" + value})
		r.exit(t, 1)
		for _, law := range []string{"passing", "failing"} {
			r.configError(t, law, "LEXLEGIS_SEED", "a whole number from 0 to 9223372036854775807")
			if got := r.record(t, law); got.Seed != nil || got.Runs != 0 {
				t.Errorf("seed %q, law %s: %+v", value, law, got)
			}
		}
		if strings.Contains(r.output, "event: ") || strings.Contains(r.output, "passed") {
			t.Errorf("seed %q: a law ran", value)
		}
	}
}
