package laws_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/quodlex/lexlegis-go"
	"github.com/quodlex/lexlegis-go/gen"
)

// note adds a line to the file that the outer test names.
func note(s string) {
	f, err := os.OpenFile(os.Getenv("HOOK_LOG"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	fmt.Fprintln(f, s)
}

type base struct{ name, field string }

func (b *base) Given() error { note(b.name + " given " + b.field); return nil }
func (b *base) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("step", nil, func() { note(b.name + " action " + b.field) })}
}
func (b *base) Check(c *lexlegis.C) { note(b.name + " check " + b.field); c.Verify(true, "") }
func (*base) Runs() int             { return 2 }
func (*base) MaxActions() int       { return 1 }

type HooksLaw struct{ base }

func (l *HooksLaw) BeforeRun() error { l.field = "set"; note("hooks before"); return nil }
func (l HooksLaw) AfterRun() error   { note("hooks after " + l.field); return nil }

type BeforeOnlyLaw struct{ base }

func (*BeforeOnlyLaw) BeforeRun() error { note("before_only before"); return nil }

type AfterOnlyLaw struct{ base }

func (*AfterOnlyLaw) AfterRun() error { note("after_only after"); return nil }

type NeitherLaw struct{ base }

type counted struct{ before, after *int }

func (c counted) BeforeRun() error { *c.before++; return nil }
func (c counted) AfterRun() error  { *c.after++; return nil }

// CountedLaw is the "Hooks" behavior case.
type CountedLaw struct{ counted }

func (*CountedLaw) Given() error { return nil }
func (*CountedLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("step", nil, func() {})}
}
func (*CountedLaw) Check(c *lexlegis.C) { c.Verify(true, "") }

type early struct{ base }

func (*early) BeforeRun() error { note("early hook"); return nil }
func (*early) AfterRun() error  { note("early hook"); return nil }

type (
	ZeroRunsLaw struct{ early }
	BadSeedLaw  struct{ early }
	BadFormLaw  struct{ early }
	// BadInputLaw has an error that the library finds during the first run.
	BadInputLaw struct{ base }
)

func (*ZeroRunsLaw) Runs() int      { return 0 }
func (*BadFormLaw) MaxActions() int { return 1 }
func (*BadFormLaw) Rejections()     {}
func (*BadInputLaw) BeforeRun() error {
	note("bad_input before")
	return nil
}
func (*BadInputLaw) AfterRun() error { note("bad_input after"); return nil }
func (*BadInputLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("x", lexlegis.Inputs{lexlegis.In("n", gen.Int(1, 0))}, func(int) {})}
}

func TestHooksLaw(t *testing.T) {
	lexlegis.Run(t, func() *HooksLaw { return &HooksLaw{base{name: "hooks"}} })
}
func TestBeforeOnlyLaw(t *testing.T) {
	lexlegis.Run(t, func() *BeforeOnlyLaw { return &BeforeOnlyLaw{base{name: "before_only"}} })
}
func TestAfterOnlyLaw(t *testing.T) {
	lexlegis.Run(t, func() *AfterOnlyLaw { return &AfterOnlyLaw{base{name: "after_only"}} })
}
func TestNeitherLaw(t *testing.T) {
	lexlegis.Run(t, func() *NeitherLaw { return &NeitherLaw{base{name: "neither"}} })
}
func TestCountedLaw(t *testing.T) {
	before, after := 0, 0
	lexlegis.Run(t, func() *CountedLaw { return &CountedLaw{counted{&before, &after}} })
	note(fmt.Sprintf("counted %d %d", before, after))
}
func TestZeroRunsLaw(t *testing.T) {
	lexlegis.Run(t, func() *ZeroRunsLaw { return &ZeroRunsLaw{} })
}
func TestBadSeedLaw(t *testing.T) {
	t.Setenv("LEXLEGIS_SEED", "x")
	lexlegis.Run(t, func() *BadSeedLaw { return &BadSeedLaw{} })
}
func TestBadFormLaw(t *testing.T) {
	lexlegis.Run(t, func() *BadFormLaw { return &BadFormLaw{} })
}
func TestBadInputLaw(t *testing.T) {
	lexlegis.Run(t, func() *BadInputLaw { return &BadInputLaw{base{name: "bad_input"}} })
}
