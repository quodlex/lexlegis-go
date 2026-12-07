package lexlegis_test

import "testing"

// LA-4. The condition law passes only if "close", which is true only after a
// step, is also selected.
func TestLawCondition(t *testing.T) {
	r := runFixture(t, "law_condition")
	r.exit(t, 1)
	r.passed(t, "condition")
	commandGives(t, "law_condition", "condition", 0, "passed", "")
	r.failed(t, "never_true", "vacuous", []string{`action "never": never available`})
	r.configError(t, "twice", "action x", "When at most once")
	r.configError(t, "nil_when", "action x", "When")
}
