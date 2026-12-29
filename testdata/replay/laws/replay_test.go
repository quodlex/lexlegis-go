package laws_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/quodlex/lexlegis-go"
	"github.com/quodlex/lexlegis-go/gen"
)

// ShrinkLaw fails when the sum reaches 1000. Its IDs are random in each run.
type ShrinkLaw struct {
	sum int
	ids []int
}

func (*ShrinkLaw) Given() error { return nil }
func (l *ShrinkLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{
		lexlegis.Action("create", nil, func() { l.ids = append(l.ids, rand.Int()) }),
		lexlegis.Action("add",
			lexlegis.Inputs{
				lexlegis.In("id", gen.Choice(func() []int { return l.ids })),
				lexlegis.In("n", gen.Int(0, 500)),
			},
			func(id, n int) {
				if !slices.Contains(l.ids, id) {
					panic("the ID is not of this run")
				}
				l.sum += n
			}),
	}
}
func (l *ShrinkLaw) Check(c *lexlegis.C) { c.Verify(l.sum < 1000, "sum is %d", l.sum) }

type VacuousLaw struct{}

func (*VacuousLaw) Given() error { return nil }
func (*VacuousLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("x", nil, func() {})}
}
func (*VacuousLaw) Check(*lexlegis.C) {}

// recording passes and prints the calls of its one run.
type recording struct {
	t     *testing.T
	calls *[]string
}

func (recording) Given() error { return nil }
func (r recording) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{
		lexlegis.Action("a", lexlegis.Inputs{lexlegis.In("n", gen.Int(0, 99))},
			func(n int) { *r.calls = append(*r.calls, fmt.Sprint("a", n)) }),
		lexlegis.Action("b", lexlegis.Inputs{lexlegis.In("v", gen.Choice([]string{"x", "y", "z"})), lexlegis.In("ok", gen.Bool())},
			func(v string, ok bool) { *r.calls = append(*r.calls, fmt.Sprint("b", v, ok)) }),
	}
}
func (recording) Check(c *lexlegis.C) { c.Verify(true, "") }
func (recording) Runs() int           { return 1 }
func (recording) MaxActions() int     { return 6 }

type (
	FirstLaw  struct{ recording }
	SecondLaw struct{ recording }
)

func run[L lexlegis.Law](t *testing.T, wrap func(recording) L) {
	if os.Getenv("PARALLEL") != "" {
		t.Parallel()
	}
	var calls []string
	lexlegis.Run(t, func() L { return wrap(recording{t, &calls}) })
	fmt.Printf("sequence %s: %s.\n", t.Name(), strings.Join(calls, " "))
	// A law that --law filters out runs no action. It must not overwrite the file of the selected law: with PARALLEL the two tests race.
	if name := os.Getenv("SEQUENCE_FILE"); name != "" && len(calls) > 0 {
		if err := os.WriteFile(name, []byte(strings.Join(calls, " ")), 0o600); err != nil {
			t.Error(err)
		}
	}
}

// FixedLaw has a fault that the variable FIXED removes.
type FixedLaw struct{ n int }

func (*FixedLaw) Given() error { return nil }
func (l *FixedLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("add", nil, func() { l.n++ })}
}
func (l *FixedLaw) Check(c *lexlegis.C) {
	c.Verify(l.n < 3 || os.Getenv("FIXED") != "", "n is %d", l.n)
}

func TestShrinkLaw(t *testing.T) { lexlegis.Run(t, func() *ShrinkLaw { return &ShrinkLaw{} }) }
func TestVacuousLaw(t *testing.T) {
	lexlegis.Run(t, func() *VacuousLaw { return &VacuousLaw{} })
}
func TestFirstLaw(t *testing.T)  { run(t, func(r recording) *FirstLaw { return &FirstLaw{r} }) }
func TestSecondLaw(t *testing.T) { run(t, func(r recording) *SecondLaw { return &SecondLaw{r} }) }
func TestFixedLaw(t *testing.T)  { lexlegis.Run(t, func() *FixedLaw { return &FixedLaw{} }) }
