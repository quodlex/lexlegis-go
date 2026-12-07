// MARKER names a file that a factory call creates. SLEEP is a duration that
// each action waits.
package laws_test

import (
	"os"
	"testing"
	"time"

	"github.com/quodlex/lexlegis-go"
)

type law struct{}

func (law) Given() error { return nil }
func (law) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("x", nil, func() {
		d, _ := time.ParseDuration(os.Getenv("SLEEP"))
		time.Sleep(d)
	})}
}
func (law) Check(c *lexlegis.C) { c.Verify(true, "") }
func (law) Runs() int           { return 1 }
func (law) MaxActions() int     { return 1 }

type APassesLaw struct{ law }

type BFailsLaw struct{ law }

func (*BFailsLaw) Check(c *lexlegis.C) { c.Verify(false, "broken") }

func TestAPassesLaw(t *testing.T) {
	lexlegis.Run(t, func() *APassesLaw { return &APassesLaw{} })
}

func TestBFailsLaw(t *testing.T) {
	lexlegis.Run(t, func() *BFailsLaw {
		if name := os.Getenv("MARKER"); name != "" {
			if err := os.WriteFile(name, nil, 0o600); err != nil {
				t.Error(err)
			}
		}
		return &BFailsLaw{}
	})
}
