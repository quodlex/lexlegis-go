package laws_test

import (
	"fmt"
	"testing"

	"github.com/quodlex/lexlegis-go"
	"github.com/quodlex/lexlegis-go/gen"
)

type ValuesLaw struct {
	t           *testing.T
	given, made []string
	none        []int
	used        map[string]bool
}

func (l *ValuesLaw) Given() error { l.given = []string{"given"}; return nil }
func (l *ValuesLaw) Actions() []lexlegis.ActionDef {
	made := gen.Choice(func() []string { return l.made })
	return []lexlegis.ActionDef{
		lexlegis.Action("make", nil, func() { l.made = append(l.made, fmt.Sprint("made", len(l.made))) }),
		lexlegis.Action("use made", lexlegis.Inputs{lexlegis.In("id", made)}, func(id string) {
			for _, m := range l.made {
				if m == id {
					l.used["made"] = true
					return
				}
			}
			l.t.Error("not a stored value:", id)
		}),
		lexlegis.Action("use given", lexlegis.Inputs{lexlegis.In("id", gen.Choice(func() []string {
			return l.given
		}))}, func(id string) {
			l.used[id] = true
			l.given = nil // an empty list makes the action unavailable
		}),
		// One of the two lists is always empty.
		lexlegis.Action("never", lexlegis.Inputs{
			lexlegis.In("id", gen.Choice([]int{1})),
			lexlegis.In("other", gen.Choice(func() []int { return l.none })),
		}, func(int, int) {}),
	}
}
func (l *ValuesLaw) Check(c *lexlegis.C) { c.Verify(true, "") }

func TestValuesLaw(t *testing.T) {
	used := map[string]bool{}
	lexlegis.Run(t, func() *ValuesLaw { return &ValuesLaw{t: t, used: used} })
	if !used["made"] || !used["given"] || len(used) != 2 {
		t.Log("used:", used)
		t.Log("values missing")
	}
}
