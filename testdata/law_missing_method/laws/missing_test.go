package laws_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go"
)

// NoCheckLaw has no Check, so this file does not build.
type NoCheckLaw struct{}

func (*NoCheckLaw) Given() error                  { return nil }
func (*NoCheckLaw) Actions() []lexlegis.ActionDef { return nil }

func TestNoCheckLaw(t *testing.T) {
	lexlegis.Run(t, func() *NoCheckLaw { return &NoCheckLaw{} })
}
