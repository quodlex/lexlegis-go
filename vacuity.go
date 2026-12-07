package lexlegis

import (
	"fmt"
	"strings"
)

// tally counts what the search runs tested. Only search runs add to it.
type tally struct {
	actions  []actionCount // in declared order
	verified bool
}

type actionCount struct {
	name      string
	rejection string // one rejection, as errorText gives it
	available int
	selected  int
	accepted  int
}

// declare sets the names of the actions. All runs declare the same actions.
func (t *tally) declare(actions []action) {
	if t.actions != nil {
		return
	}
	t.actions = make([]actionCount, len(actions))
	for i, a := range actions {
		t.actions[i].name = a.name
	}
}

// vacuity returns the failure of a search that tested nothing for an action or
// verified no rule, or nil.
func (t *tally) vacuity() *failure {
	var lines []string
	for _, a := range t.actions {
		var cause string
		switch {
		case a.accepted > 0:
			continue
		case a.available == 0:
			cause = "never available. Check the condition and the choice lists."
		case a.selected == 0:
			cause = "never selected. Raise Runs or MaxActions."
		default:
			cause = fmt.Sprintf("always rejected, for example with %s. "+
				"Check the inputs, the condition and Rejections.", a.rejection)
		}
		lines = append(lines, fmt.Sprintf("action %q: %s", a.name, cause))
	}
	if !t.verified {
		lines = append(lines, "no check verified anything. Use c.Verify in Check.")
	}
	if lines == nil {
		return nil
	}
	return &failure{reason: reasonVacuous, message: strings.Join(lines, "\n")}
}
