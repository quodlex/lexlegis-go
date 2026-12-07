package laws_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type law struct{ check func(c *lexlegis.C) }

func (law) Given() error { return nil }
func (law) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("noop", nil, func() {})}
}
func (l law) Check(c *lexlegis.C) { l.check(c) }
func (law) Runs() int             { return 2 }

type (
	VerifyTrueLaw  struct{ law }
	VerifyFalseLaw struct{ law }
	SeveralLaw     struct{ law }
	NoTextLaw      struct{ law }
	ErrorfLaw      struct{ law }
	FailLaw        struct{ law }
	FailNowLaw     struct{ law }
	LogOnlyLaw     struct{ law }
)

func run[L lexlegis.Law](t *testing.T, newLaw func() L) { lexlegis.Run(t, newLaw) }

func TestVerifyTrueLaw(t *testing.T) {
	run(t, func() *VerifyTrueLaw { return &VerifyTrueLaw{law{func(c *lexlegis.C) { c.Verify(true, "") }}} })
}
func TestVerifyFalseLaw(t *testing.T) {
	run(t, func() *VerifyFalseLaw {
		return &VerifyFalseLaw{law{func(c *lexlegis.C) {
			c.Verify(false, "balance is %d", -1)
			t.Log("the check went on")
		}}}
	})
}
func TestSeveralLaw(t *testing.T) {
	run(t, func() *SeveralLaw {
		return &SeveralLaw{law{func(c *lexlegis.C) {
			c.Log("a", "log", 1)
			c.Verify(false, "one")
			c.Errorf("two %s", "here")
		}}}
	})
}
func TestNoTextLaw(t *testing.T) {
	run(t, func() *NoTextLaw { return &NoTextLaw{law{func(c *lexlegis.C) { c.Verify(false, "") }}} })
}
func TestErrorfLaw(t *testing.T) {
	run(t, func() *ErrorfLaw {
		return &ErrorfLaw{law{func(c *lexlegis.C) { c.Errorf("bad"); t.Log("after Errorf") }}}
	})
}
func TestFailLaw(t *testing.T) {
	run(t, func() *FailLaw {
		return &FailLaw{law{func(c *lexlegis.C) { c.Fail(); t.Log("after Fail") }}}
	})
}
func TestFailNowLaw(t *testing.T) {
	run(t, func() *FailNowLaw {
		return &FailNowLaw{law{func(c *lexlegis.C) { c.FailNow(); t.Log("after FailNow") }}}
	})
}
func TestLogOnlyLaw(t *testing.T) {
	run(t, func() *LogOnlyLaw {
		return &LogOnlyLaw{law{func(c *lexlegis.C) { c.Helper(); c.Log("looked") }}}
	})
}
