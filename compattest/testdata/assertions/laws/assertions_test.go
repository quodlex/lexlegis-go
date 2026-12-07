package laws_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gotest "gotest.tools/v3/assert"
)

type law struct{ check func(c *lexlegis.C) }

func (law) Given() error { return nil }
func (law) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("noop", nil, func() {})}
}
func (l law) Check(c *lexlegis.C) { l.check(c) }
func (law) Runs() int             { return 2 }

type (
	PassingAssertLaw  struct{ law }
	PassingRequireLaw struct{ law }
	PassingGotestLaw  struct{ law }
	WrappedLaw        struct{ law }
	AfterRequireLaw   struct{ law }
	FailingAssertLaw  struct{ law }
	FailingRequireLaw struct{ law }
	FailingGotestLaw  struct{ law }
)

func run[L lexlegis.Law](t *testing.T, newLaw func() L) { lexlegis.Run(t, newLaw) }

func TestPassingAssertLaw(t *testing.T) {
	run(t, func() *PassingAssertLaw {
		return &PassingAssertLaw{law{func(c *lexlegis.C) { assert.Equal(c, 1, 1) }}}
	})
}
func TestPassingRequireLaw(t *testing.T) {
	run(t, func() *PassingRequireLaw {
		return &PassingRequireLaw{law{func(c *lexlegis.C) { require.Equal(c, 1, 1) }}}
	})
}
func TestPassingGotestLaw(t *testing.T) {
	run(t, func() *PassingGotestLaw {
		return &PassingGotestLaw{law{func(c *lexlegis.C) { gotest.Equal(c, 1, 1) }}}
	})
}
func TestWrappedLaw(t *testing.T) {
	run(t, func() *WrappedLaw {
		return &WrappedLaw{law{func(c *lexlegis.C) { c.Verify(assert.Equal(c, 1, 1), "total") }}}
	})
}
func TestAfterRequireLaw(t *testing.T) {
	run(t, func() *AfterRequireLaw {
		return &AfterRequireLaw{law{func(c *lexlegis.C) {
			require.Equal(c, 1, 1)
			gotest.Check(c, true)
			c.Verify(true, "")
		}}}
	})
}
func TestFailingAssertLaw(t *testing.T) {
	run(t, func() *FailingAssertLaw {
		return &FailingAssertLaw{law{func(c *lexlegis.C) { assert.Equal(c, 1, 2, "assert total") }}}
	})
}
func TestFailingRequireLaw(t *testing.T) {
	run(t, func() *FailingRequireLaw {
		return &FailingRequireLaw{law{func(c *lexlegis.C) { require.Equal(c, 1, 2, "require total") }}}
	})
}
func TestFailingGotestLaw(t *testing.T) {
	run(t, func() *FailingGotestLaw {
		return &FailingGotestLaw{law{func(c *lexlegis.C) { gotest.Equal(c, 1, 2, "gotest total") }}}
	})
}
