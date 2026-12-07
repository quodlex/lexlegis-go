package laws_test

import (
	"os"
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type ELaterLaw struct{}

func (ELaterLaw) Given() error     { return nil }
func (ELaterLaw) BeforeRun() error { return os.WriteFile(os.Getenv("CALLS")+".later", nil, 0o600) }
func (ELaterLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("x", nil, func() {})}
}
func (ELaterLaw) Check(c *lexlegis.C) { c.Verify(true, "") }

func TestELaterLaw(t *testing.T) {
	lexlegis.Run(t, func() *ELaterLaw {
		if err := os.WriteFile(os.Getenv("CALLS")+".factory", nil, 0o600); err != nil {
			t.Error(err)
		}
		return &ELaterLaw{}
	})
}
