package lexlegis_test

import (
	"strings"
	"testing"
)

// LA-10. The other LA tests check the message of each error. One run and one
// Given show that there is no repeat and no candidate.
func TestLawConfigurationError(t *testing.T) {
	r := runFixture(t, "law_config_error")
	r.exit(t, 1)
	// No hook runs for an error from before the first run.
	r.configError(t, "early", "method Runs")
	if strings.Contains(r.output, "event: hook") {
		t.Error("a hook ran before the first run")
	}
	r.configError(t, "balance_never_negative",
		"law balance_never_negative, action withdraw: input amount: gen.Int(1, 0)", "want min <= max")
	r.holds(t, "lexlegis: configuration error: law balance_never_negative")
	if got := r.records["balance_never_negative"]; got.Runs != 1 || got.Reason != "" {
		t.Errorf("runs %d, reason %q", got.Runs, got.Reason)
	}
	if strings.Count(r.output, "event: given") != 1 || strings.Contains(r.output, "event: action") ||
		strings.Contains(r.output, "event: check") || strings.Contains(r.output, "passed") {
		t.Error("want one Given, no action, no check and no passed line")
	}
}
