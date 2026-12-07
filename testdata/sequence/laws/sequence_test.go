package laws_test

import (
	"strings"
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type SequenceLaw struct {
	t     *testing.T
	pairs map[string]bool
	last  string
	open  bool
}

func (*SequenceLaw) Given() error { return nil }
func (l *SequenceLaw) Actions() []lexlegis.ActionDef {
	call := func(name string) func() {
		return func() {
			l.pairs[l.last+name] = true
			l.last = name
			l.open = name == "a"
		}
	}
	return []lexlegis.ActionDef{
		lexlegis.Action("a", nil, call("a")),
		lexlegis.Action("b", nil, call("b")),
		lexlegis.Action("after a", nil, func() {
			if !l.open {
				l.t.Error("an unavailable action ran")
			}
			l.open = false
		}).When(func() bool { return l.open }),
	}
}
func (*SequenceLaw) Check(c *lexlegis.C) { c.Verify(true, "") }

// StuckLaw has no available action after one step.
type StuckLaw struct {
	steps  int
	totals *[]int
}

func (l *StuckLaw) Given() error { *l.totals = append(*l.totals, 0); return nil }
func (l *StuckLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("once", nil, func() {
		l.steps++
		(*l.totals)[len(*l.totals)-1]++
	}).When(func() bool { return l.steps == 0 })}
}
func (*StuckLaw) Check(c *lexlegis.C) { c.Verify(true, "") }

func TestSequenceLaw(t *testing.T) {
	pairs := map[string]bool{}
	lexlegis.Run(t, func() *SequenceLaw { return &SequenceLaw{t: t, pairs: pairs} })
	for _, p := range strings.Fields("ab ba aa") {
		if !pairs[p] {
			t.Error("never ran", p)
		}
	}
}

func TestStuckLaw(t *testing.T) {
	var totals []int
	lexlegis.Run(t, func() *StuckLaw { return &StuckLaw{totals: &totals} })
	if len(totals) != 500 {
		t.Error("runs:", len(totals))
	}
	for _, n := range totals {
		if n != 1 {
			t.Fatal("steps in a run:", n)
		}
	}
}
