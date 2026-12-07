package laws_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go"
)

// store is a hand-written fake of stored state.
type store struct{ rows int }

type MemoryLaw struct {
	store *store
}

func (l *MemoryLaw) BeforeRun() error { l.store.rows = 0; return nil }
func (l *MemoryLaw) AfterRun() error  { l.store.rows = -1; return nil }
func (*MemoryLaw) Given() error       { return nil }
func (l *MemoryLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("insert", nil, func() { l.store.rows++ })}
}
func (l *MemoryLaw) Check(c *lexlegis.C) {
	c.Verify(l.store.rows >= 0 && l.store.rows <= 20, "%d rows", l.store.rows)
}

func TestMemoryLaw(t *testing.T) {
	shared := &store{}
	lexlegis.Run(t, func() *MemoryLaw { return &MemoryLaw{shared} })
	if shared.rows != -1 {
		t.Error("AfterRun did not run last")
	}
}
