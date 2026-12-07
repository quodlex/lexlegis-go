// The behavior case Check after rejection, alone, for the command.
package laws_test

import (
	"errors"
	"testing"

	"github.com/quodlex/lexlegis-go"
)

var errNo = errors.New("no")

type CheckAfterRejectionLaw struct{ broke bool }

func (*CheckAfterRejectionLaw) Given() error { return nil }
func (l *CheckAfterRejectionLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("break", nil, func() error { l.broke = true; return errNo })}
}
func (l *CheckAfterRejectionLaw) Check(c *lexlegis.C) { c.Verify(!l.broke, "broken") }
func (*CheckAfterRejectionLaw) Rejections() []error   { return []error{errNo} }

func TestCheckAfterRejectionLaw(t *testing.T) {
	lexlegis.Run(t, func() *CheckAfterRejectionLaw { return &CheckAfterRejectionLaw{} })
}
