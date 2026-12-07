package lexlegis_test

import (
	"strings"
	"testing"
)

// LA-9. A law that rejects passes only if the library uses its Rejections. The
// fixture counts the calls of promoted and law level hooks.
func TestLawOptionalMethods(t *testing.T) {
	r := runFixture(t, "law_optional_method")
	r.exit(t, 1)
	for law, runs := range map[string]int{"pointer_and_value": 40, "promoted": 5, "resolved": 40, "self_embed": 500, "field": 500, "promoted_hooks": 3, "level_hooks": 3} {
		r.passed(t, law)
		if got := r.records[law].Runs; got != runs {
			t.Errorf("law %s: %d runs, want %d", law, got, runs)
		}
	}
	for law, part := range map[string]string{
		"wrong_rejections": "Rejections() []error",
		"wrong_runs":       "Runs() int",
		"wrong_max":        "MaxActions() int",
		"wrong_before":     "BeforeRun() error",
		"wrong_after":      "AfterRun() error",
		"ambiguous":        "declare BeforeRun() error on the law type",
		"deeper":           "declare BeforeRun() error on the law type",
		"hidden":           "rename the field Runs",
	} {
		r.configError(t, law, "law "+law, part)
		if r.records[law].Runs != 0 {
			t.Errorf("law %s started a run", law)
		}
	}
	if strings.Contains(r.output, "factory was used") {
		t.Error("a factory ran for a law with a wrong method")
	}
}
