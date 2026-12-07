package lexlegis_test

import (
	"strings"
	"testing"
)

// EX-10 and the behavior case Rejected action.
func TestVacuousActions(t *testing.T) {
	r := runFixture(t, "vacuous_actions")
	r.exit(t, 1)
	r.failed(t, "rejected_action", "vacuous", []string{`action "close": always rejected`})
	commandGives(t, "vacuous_actions", "rejected_action", 1, "failed", "vacuous")

	const (
		hidden  = `action "hidden": never available. Check the condition and the choice lists.`
		refused = `action "refused": always rejected, for example with *errors.errorString: no. Check the inputs, the condition and Rejections.`
	)
	if got := r.record(t, "causes"); got.Message != hidden+"\n"+refused || got.Runs != 500 {
		t.Errorf("causes: %d runs, %q", got.Runs, got.Message)
	}
	r.failed(t, "not_selected", "vacuous", []string{"never selected. Raise Runs or MaxActions."})
	if m := r.records["not_selected"].Message; strings.Count(m, "action ") != 1 {
		t.Error(m)
	}
	r.failed(t, "none_available", "vacuous", []string{`action "a": never available`, `action "b": never available`})
	r.passed(t, "accepted_once")
	r.failed(t, "panic_text", "vacuous", []string{"laws_test.loud: Error method panicked: no text"})
	r.failed(t, "other_failure", "check", []string{"late failure"})
}
