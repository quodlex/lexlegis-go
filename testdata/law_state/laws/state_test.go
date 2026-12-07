package laws_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type counting struct {
	given, added int
	checked      *int
	before       int
	hooks        *int
}

// The hooks see the same value as the run.
func (b *counting) BeforeRun() error { b.before = 1; return nil }
func (b *counting) AfterRun() error {
	if b.before == 1 && b.given == 7 {
		*b.hooks++
	}
	return nil
}

func (b *counting) Given() error { b.given = 7; return nil }
func (b *counting) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("add", nil, func() { b.added++ })}
}
func (b *counting) Check(c *lexlegis.C) {
	// Check k of a run comes after k steps.
	c.Verify(b.given == 7 && b.added == *b.checked%4, "given %d, added %d", b.given, b.added)
	*b.checked++
}
func (*counting) Runs() int       { return 3 }
func (*counting) MaxActions() int { return 3 }

// SharedStateLaw is in the external test package laws_test and uses only
// promoted methods.
type SharedStateLaw struct{ counting }

func TestSharedStateLaw(t *testing.T) {
	checked, hooks := 0, 0
	lexlegis.Run(t, func() *SharedStateLaw { return &SharedStateLaw{counting{checked: &checked, hooks: &hooks}} })
	if hooks != 3 {
		t.Errorf("%d runs with both hooks, want 3", hooks)
	}
	if checked != 12 {
		t.Errorf("checked %d times, want 12", checked)
	}
}
