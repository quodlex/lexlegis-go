package lexlegis_test

import (
	"strings"
	"testing"
)

// LA-5. Only the action with an empty list is never available.
func TestLawValues(t *testing.T) {
	r := runFixture(t, "law_values")
	r.exit(t, 1)
	r.failed(t, "values", "vacuous", []string{`action "never": never available`})
	if m := r.records["values"].Message; strings.Count(m, "action ") != 1 {
		t.Errorf("another action is vacuous: %s", m)
	}
	if strings.Contains(r.output, "values missing") || strings.Contains(r.output, "not a stored value") {
		t.Error("a stored value was not used")
	}
}
