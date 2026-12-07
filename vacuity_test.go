package lexlegis

import "testing"

func TestVacuity(t *testing.T) {
	ok := &tally{verified: true, actions: []actionCount{{name: "a", available: 2, selected: 2, accepted: 1}}}
	if f := ok.vacuity(); f != nil {
		t.Error(f)
	}
	bad := &tally{actions: []actionCount{{name: "a", available: 1}}}
	want := "action \"a\": never selected. Raise Runs or MaxActions.\nno check verified anything. Use c.Verify in Check."
	if f := bad.vacuity(); f == nil || f.message != want {
		t.Error(f)
	}
}
